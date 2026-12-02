package app

import (
	"encoding/json"
	"runtime"
	"slices"
	"testing"

	"github.com/Jwz-git/Daygo/internal/platform/fake"
)

func TestSettingsSearchCatalog(t *testing.T) {
	backend := &Backend{}
	catalog := backend.GetSettingsSearchCatalog()
	ids := make(map[string]bool, len(catalog))
	titles := make(map[string]bool, len(catalog))
	sections := map[string]bool{"general": false, "recording": false, "providers": false, "storage": false, "agentAccess": false}
	for _, item := range catalog {
		if _, ok := sections[item.Section]; !ok {
			t.Fatalf("invalid section in %+v", item)
		}
		if item.ID == "" || ids[item.ID] || item.TitleKey == "" || titles[item.TitleKey] {
			t.Fatalf("missing or duplicated catalog ID/title in %+v", item)
		}
		sections[item.Section], ids[item.ID], titles[item.TitleKey] = true, true, true
	}
	for section, seen := range sections {
		if !seen {
			t.Errorf("section %s missing from catalog", section)
		}
	}
	if ids["move-recording-directory"] != (runtime.GOOS == "windows") || ids["test-tools"] != testBindingsEnabled {
		t.Errorf("catalog does not respect platform or build: %v", ids)
	}
	if ids["software-update"] || ids["automatic-updates"] || ids["check-updates"] {
		t.Errorf("unwired updater should not expose updater items: %v", ids)
	}

	for _, item := range catalog {
		if item.ID == "theme" {
			item.KeywordKeys[0] = "mutated"
		}
	}
	catalog[0].ID = "mutated"
	for _, item := range backend.GetSettingsSearchCatalog() {
		if item.ID == "mutated" || slices.Contains(item.KeywordKeys, "mutated") {
			t.Fatalf("catalog changed across calls: %+v", item)
		}
	}
	backend.setUpdater(fake.NewUpdater())
	wiredIDs := make(map[string]bool)
	for _, item := range backend.GetSettingsSearchCatalog() {
		wiredIDs[item.ID] = true
	}
	if wiredIDs["software-update"] || !wiredIDs["automatic-updates"] || !wiredIDs["check-updates"] {
		t.Errorf("wired updater should expose only its controls: %v", wiredIDs)
	}
}

func TestSettingsSearchMatchesLocalizedText(t *testing.T) {
	backend := &Backend{}
	for _, tc := range []struct {
		name     string
		query    string
		messages map[string]string
		want     []string
	}{
		{"CJK substring", "間隔", map[string]string{"settings.storage.interval": "截圖間隔"}, []string{"capture-interval"}},
		{"Japanese voiced kana", "タンゴ", map[string]string{"settings.appearance.theme": "タンコ", "settings.storage.interval": "タンゴ"}, []string{"capture-interval"}},
		{"Korean syllables", "언어", map[string]string{"settings.language.interface": "인터페이스 언어"}, []string{"interface-language"}},
		{"Latin case and accents", "PARAMETRES réseau", map[string]string{"settings.providers.title": "Paramètres", "settings.providers.description": "Réseau"}, []string{"ai-services"}},
		{"Latin sharp s", "grosse", map[string]string{"settings.storage.diagnostics.databaseSize": "Größe der Datenbank"}, []string{"database-size"}},
		{"width and punctuation", "ＡＰＩ－ＫＥＹ", map[string]string{"settings.providers.add": "添加服务", "settings.providers.form.apiKey": "API Key"}, []string{"add-ai-service"}},
		{"missing translation", "API Key", map[string]string{"settings.providers.form.apiKey": "API Key"}, []string{}},
		{"matches only catalog keys", "unrelated", map[string]string{"settings.appearance.theme": "Theme", "theme": "unrelated"}, []string{}},
		{"all words required", "API Key xyz", map[string]string{"settings.providers.title": "API Key"}, []string{}},
		{"phrase ordering", "update", map[string]string{
			"settings.appearance.theme":            "Theme",
			"settings.appearance.themeDescription": "Update",
			"settings.language.interface":          "Update interface language",
			"settings.general.launchAtLogin":       "Startup update",
			"settings.general.journalReminder":     "Update",
			"settings.support.title":               "Support update",
		}, []string{"journal-reminder", "interface-language", "launch-at-login", "support-daygo", "theme"}},
		{"blank", "  \t　", nil, []string{}},
		{"punctuation only", "… / _", nil, []string{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			results := backend.SearchSettings(tc.query, tc.messages)
			got := make([]string, 0, len(results))
			for _, item := range results {
				got = append(got, item.ID)
			}
			if results == nil || !slices.Equal(got, tc.want) {
				t.Fatalf("SearchSettings(%q) IDs = %v, want %v", tc.query, got, tc.want)
			}
		})
	}
}

func TestSettingsSearchWireJSON(t *testing.T) {
	backend := &Backend{}
	for _, tc := range []struct {
		query    string
		messages map[string]string
		want     string
	}{
		{"missing", nil, `[]`},
		{"language", map[string]string{"settings.language.interface": "Interface language"},
			`[{"id":"interface-language","section":"general","titleKey":"settings.language.interface","hintKey":"settings.language.interfaceDescription"}]`},
		{"directory", map[string]string{"settings.storage.directoryPath": "Recording directory"},
			`[{"id":"recording-directory","section":"storage","titleKey":"settings.storage.directoryPath"}]`},
	} {
		encoded, err := json.Marshal(backend.SearchSettings(tc.query, tc.messages))
		if err != nil || string(encoded) != tc.want {
			t.Fatalf("SearchSettings(%q) JSON = %s, err = %v, want %s", tc.query, encoded, err, tc.want)
		}
	}
}
