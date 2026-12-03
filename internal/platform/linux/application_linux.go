// Package linux implements Linux desktop capabilities without a GUI dependency.
package linux

import (
	"bufio"
	"context"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/Jwz-git/Daygo/internal/platform"
)

// ApplicationInspector reads desktop entries; it never executes their commands.
// Desktop file IDs, not executable paths or display names, are persisted.
type ApplicationInspector struct{}

func NewApplicationInspector() *ApplicationInspector { return &ApplicationInspector{} }

var _ platform.ApplicationInspector = (*ApplicationInspector)(nil)
var _ platform.ApplicationLister = (*ApplicationInspector)(nil)

type desktopEntry struct {
	id, path string
	fields   map[string]string
}

func dataRoots() []string {
	home, _ := os.UserHomeDir()
	user := os.Getenv("XDG_DATA_HOME")
	if !filepath.IsAbs(user) {
		user = filepath.Join(home, ".local", "share")
	}
	dirs := os.Getenv("XDG_DATA_DIRS")
	if dirs == "" {
		dirs = "/usr/local/share:/usr/share"
	}
	roots := []string{user}
	for _, dir := range filepath.SplitList(dirs) {
		if filepath.IsAbs(dir) && !slices.Contains(roots, dir) {
			roots = append(roots, dir)
		}
	}
	return roots
}

func readEntry(path string) (map[string]string, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > 1<<20 {
		return nil, fs.ErrInvalid
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	fields := map[string]string{}
	scanner := bufio.NewScanner(io.LimitReader(file, 1<<20))
	scanner.Buffer(make([]byte, 4096), 1<<20)
	active := false
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "[") {
			active = line == "[Desktop Entry]"
			continue
		}
		if !active || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if ok {
			fields[strings.TrimSpace(key)] = strings.NewReplacer(`\s`, " ", `\n`, "\n", `\t`, "\t", `\r`, "\r", `\\`, `\`).Replace(strings.TrimSpace(value))
		}
	}
	return fields, scanner.Err()
}

func entries(ctx context.Context) ([]desktopEntry, error) {
	seen := map[string]bool{}
	result := []desktopEntry{}
	for _, root := range dataRoots() {
		dir := filepath.Join(root, "applications")
		err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, walkErr error) error {
			if err := ctx.Err(); err != nil {
				return err
			}
			// Missing/unreadable individual desktop files should not hide other apps.
			if walkErr != nil {
				return nil
			}
			if d.IsDir() || !strings.HasSuffix(d.Name(), ".desktop") {
				return nil
			}
			relative, err := filepath.Rel(dir, path)
			if err != nil {
				return nil
			}
			id := strings.ReplaceAll(relative, string(filepath.Separator), "-")
			if seen[id] {
				return nil
			}
			seen[id] = true
			fields, err := readEntry(path)
			if err != nil || fields["Hidden"] == "true" {
				return nil
			}
			if fields["Type"] != "Application" || fields["Name"] == "" {
				return nil
			}
			if fields["Exec"] == "" && fields["DBusActivatable"] != "true" {
				return nil
			}
			if command := fields["TryExec"]; command != "" {
				if _, err := exec.LookPath(command); err != nil {
					return nil
				}
			}
			result = append(result, desktopEntry{id: id, path: path, fields: fields})
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	return result, ctx.Err()
}

func visible(fields map[string]string) bool {
	if fields["NoDisplay"] == "true" {
		return false
	}
	only, excluded := strings.Split(fields["OnlyShowIn"], ";"), strings.Split(fields["NotShowIn"], ";")
	for _, desktop := range strings.Split(os.Getenv("XDG_CURRENT_DESKTOP"), ":") {
		if desktop == "" {
			continue
		}
		if slices.Contains(only, desktop) {
			return true
		}
		if slices.Contains(excluded, desktop) {
			return false
		}
	}
	return fields["OnlyShowIn"] == ""
}

func localizedName(fields map[string]string, language string) string {
	if language == "" {
		for _, key := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
			if language = os.Getenv(key); language != "" {
				break
			}
		}
	}
	// The UI supplies BCP-47, desktop entries use POSIX locales.
	switch language {
	case "zh-Hant":
		language = "zh_TW"
	case "zh-Hans":
		language = "zh_CN"
	}
	language = strings.ReplaceAll(language, "-", "_")
	locale, modifier, _ := strings.Cut(language, "@")
	locale, _, _ = strings.Cut(locale, ".")
	base, _, _ := strings.Cut(locale, "_")
	candidates := []string{}
	if modifier != "" {
		candidates = append(candidates, locale+"@"+modifier)
	}
	candidates = append(candidates, locale)
	if modifier != "" {
		candidates = append(candidates, base+"@"+modifier)
	}
	candidates = append(candidates, base)
	for _, candidate := range candidates {
		if value := fields["Name["+candidate+"]"]; value != "" {
			return value
		}
	}
	return fields["Name"]
}

func (*ApplicationInspector) InstalledApplications(ctx context.Context, language string) ([]platform.AppInfo, error) {
	all, err := entries(ctx)
	if err != nil {
		return nil, err
	}
	result := []platform.AppInfo{}
	for _, entry := range all {
		if visible(entry.fields) {
			result = append(result, platform.AppInfo{ID: entry.id, Name: localizedName(entry.fields, language)})
		}
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].Name == result[j].Name {
			return result[i].ID < result[j].ID
		}
		return result[i].Name < result[j].Name
	})
	return result, nil
}

func (*ApplicationInspector) DescribeApplications(ctx context.Context, ids []string) ([]platform.ApplicationIdentity, error) {
	all, err := entries(ctx)
	if err != nil {
		return nil, err
	}
	byID := map[string]desktopEntry{}
	for _, entry := range all {
		byID[entry.id] = entry
	}
	result := make([]platform.ApplicationIdentity, 0, len(ids))
	for _, id := range ids {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		identity := platform.ApplicationIdentity{ID: id}
		if entry, ok := byID[id]; ok {
			identity.Name = localizedName(entry.fields, "")
		}
		result = append(result, identity)
	}
	return result, nil
}

func (*ApplicationInspector) InspectApplication(ctx context.Context, path string) (platform.ApplicationIdentity, error) {
	if !filepath.IsAbs(path) || filepath.Ext(path) != ".desktop" {
		return platform.ApplicationIdentity{}, &platform.ApplicationError{Code: platform.ApplicationInvalidArgument}
	}
	all, err := entries(ctx)
	if err != nil {
		return platform.ApplicationIdentity{}, err
	}
	for _, entry := range all {
		if entry.path == filepath.Clean(path) {
			return platform.ApplicationIdentity{ID: entry.id, Name: localizedName(entry.fields, "")}, nil
		}
	}
	// Only registered desktop files have stable desktop IDs; arbitrary executable
	// paths or copied launchers must not become persisted pseudo-identities.
	return platform.ApplicationIdentity{}, &platform.ApplicationError{Code: platform.ApplicationNotFound}
}
