package app

import (
	"cmp"
	"runtime"
	"slices"
	"strings"
	"unicode"

	"golang.org/x/text/cases"
	"golang.org/x/text/unicode/norm"
)

// SettingsSearchItemDTO identifies a setting or group in the settings view.
// The Vue locale bundles supply all display and search text for these keys.
type SettingsSearchItemDTO struct {
	ID          string   `json:"id"`
	Section     string   `json:"section"`
	TitleKey    string   `json:"titleKey"`
	HintKey     string   `json:"hintKey,omitempty"`
	KeywordKeys []string `json:"keywordKeys,omitempty"`
}

// GetSettingsSearchCatalog describes which messages to resolve before searching.
func (b *Backend) GetSettingsSearchCatalog() []SettingsSearchItemDTO {
	items := []SettingsSearchItemDTO{
		searchItem("general", "general-settings", "settings.nav.general", ""),
		searchItem("general", "theme", "settings.appearance.theme", "settings.appearance.themeDescription",
			"settings.appearance.themeOption.light", "settings.appearance.themeOption.dark", "settings.appearance.themeOption.system"),
		searchItem("general", "interface-language", "settings.language.interface", "settings.language.interfaceDescription"),
		searchItem("general", "launch-at-login", "settings.general.launchAtLogin", "settings.general.launchAtLoginHint"),
		searchItem("general", "journal-reminder", "settings.general.journalReminder", "settings.general.journalReminderHint", "settings.general.journalReminderTime"),
	}
	if testBindingsEnabled {
		items = append(items, searchItem("general", "test-tools", "settings.general.testTools", "settings.general.testToolsHint"))
	}
	if b.updater != nil {
		items = append(items,
			searchItem("general", "automatic-updates", "settings.update.automatic", "settings.update.automaticHint"),
			searchItem("general", "check-updates", "settings.update.check", ""),
		)
	}
	items = append(items,
		searchItem("general", "support-daygo", "settings.support.title", "settings.support.hint"),
		searchItem("recording", "screen-privacy", "settings.privacy.blockedTitle", "settings.privacy.blockedHint", "settings.nav.recording"),
		searchItem("recording", "installed-apps", "settings.privacy.installedTitle", "", "settings.privacy.searchPlaceholder"),
		searchItem("recording", "blocked-apps", "settings.privacy.blockedApplicationsTitle", ""),
		searchItem("providers", "ai-services", "settings.providers.title", "settings.providers.description"),
		searchItem("providers", "add-ai-service", "settings.providers.add", "",
			"settings.providers.columnApi", "settings.providers.form.apiKey", "settings.providers.form.endpoint",
			"settings.providers.protocol.openai", "settings.providers.protocol.anthropic", "settings.providers.protocol.gemini"),
		searchItem("providers", "model-playground", "modelPlayground.title", ""),
		searchItem("providers", "model-order", "settings.providers.routing.title", "settings.providers.routing.description", "settings.providers.routing.fallbackBadge"),
		searchItem("providers", "chat-edits", "settings.providers.chatEditsTitle", "settings.providers.chatEditsHint"),
		searchItem("providers", "token-usage", "settings.providers.showTokenUsage", "settings.providers.showTokenUsageHint"),
		searchItem("storage", "recording-quality", "settings.storage.qualityTitle", "settings.storage.qualityHint"),
		searchItem("storage", "capture-interval", "settings.storage.interval", "settings.storage.intervalHint"),
		searchItem("storage", "capture-height", "settings.storage.height", "settings.storage.heightHint"),
		searchItem("storage", "recording-storage", "settings.nav.storage", ""),
		searchItem("storage", "storage-usage", "settings.storage.usage", ""),
		searchItem("storage", "storage-limit", "settings.storage.limit", "settings.storage.limitHint"),
		searchItem("storage", "recording-directory", "settings.storage.directoryPath", ""),
	)
	if runtime.GOOS == "windows" {
		items = append(items, searchItem("storage", "move-recording-directory", "settings.storage.moveTitle", "settings.storage.moveHint", "settings.storage.moveButton"))
	}
	return append(items,
		searchItem("storage", "diagnostics", "settings.storage.diagnostics.title", "settings.storage.diagnostics.hint", "settings.storage.diagnostics.refresh"),
		searchItem("storage", "database-status", "settings.storage.diagnostics.dbStatus", ""),
		searchItem("storage", "native-service", "settings.storage.diagnostics.nativeState", ""),
		searchItem("storage", "capture-owner", "settings.storage.diagnostics.captureOwner", ""),
		searchItem("storage", "last-capture", "settings.storage.diagnostics.lastCapture", ""),
		searchItem("storage", "skipped-cards", "settings.storage.diagnostics.skippedCardsToday", "settings.storage.diagnostics.skippedCardsHint"),
		searchItem("storage", "pending-batches", "settings.storage.diagnostics.pendingBatches", ""),
		searchItem("storage", "failed-batches", "settings.storage.diagnostics.failedBatches", ""),
		searchItem("storage", "database-size", "settings.storage.diagnostics.databaseSize", ""),
		searchItem("storage", "slow-queries", "settings.storage.diagnostics.slowQueries", "settings.storage.diagnostics.counterHint"),
		searchItem("storage", "query-errors", "settings.storage.diagnostics.queryErrors", ""),
		searchItem("storage", "busy-errors", "settings.storage.diagnostics.busyErrors", ""),
		searchItem("storage", "maintenance-errors", "settings.storage.diagnostics.maintenanceErrors", ""),
		searchItem("storage", "window-release", "settings.storage.diagnostics.windowRelease", "settings.storage.diagnostics.windowReleaseHint"),
		searchItem("agentAccess", "local-tools", "settings.agentAccess.connectTitle", "settings.agentAccess.connectHint",
			"settings.nav.agentAccess", "settings.agentAccess.tabs.mcp", "settings.agentAccess.tabs.cli",
			"settings.agentAccess.mcp.shared", "settings.agentAccess.mcp.sharedHint"),
		searchItem("agentAccess", "external-edits", "settings.agentAccess.editsTitle", "settings.agentAccess.editsHint"),
	)
}

func searchItem(section, id, titleKey, hintKey string, keywordKeys ...string) SettingsSearchItemDTO {
	return SettingsSearchItemDTO{ID: id, Section: section, TitleKey: titleKey, HintKey: hintKey, KeywordKeys: keywordKeys}
}

// SearchSettings ranks the catalog using localized messages from the view.
// Titles determine eligibility; hints and keywords can also match the query.
func (b *Backend) SearchSettings(query string, messages map[string]string) []SettingsSearchItemDTO {
	query = normalizeSettingsSearchText(query)
	if query == "" {
		return []SettingsSearchItemDTO{}
	}
	terms := strings.Fields(query)
	type match struct {
		item SettingsSearchItemDTO
		rank int
	}
	catalog := b.GetSettingsSearchCatalog()
	matches := make([]match, 0, len(catalog))
	for _, item := range catalog {
		title := normalizeSettingsSearchText(messages[item.TitleKey])
		if title == "" {
			continue
		}
		var secondary []string
		if item.HintKey != "" {
			secondary = append(secondary, messages[item.HintKey])
		}
		for _, key := range item.KeywordKeys {
			secondary = append(secondary, messages[key])
		}
		rank := settingsSearchRank(query, terms, title, normalizeSettingsSearchText(strings.Join(secondary, " ")))
		if rank > 0 {
			matches = append(matches, match{item: item, rank: rank})
		}
	}
	slices.SortStableFunc(matches, func(a, b match) int { return cmp.Compare(b.rank, a.rank) })
	results := make([]SettingsSearchItemDTO, 0, len(matches))
	for _, match := range matches {
		results = append(results, match.item)
	}
	return results
}

func settingsSearchRank(query string, terms []string, title, secondary string) int {
	switch {
	case title == query:
		return 4
	case strings.HasPrefix(title, query):
		return 3
	case strings.Contains(title, query):
		return 2
	}
	titleOnly := true
	for _, term := range terms {
		if strings.Contains(title, term) {
			continue
		}
		if !strings.Contains(secondary, term) {
			return 0
		}
		titleOnly = false
	}
	if titleOnly {
		return 2
	}
	return 1
}

func normalizeSettingsSearchText(value string) string {
	// Strip Latin diacritics while preserving non-Latin marks such as Japanese
	// dakuten. Recompose before matching so a term cannot match half a syllable.
	var normalized strings.Builder
	latin := false
	for _, r := range cases.Fold().String(norm.NFKD.String(value)) {
		if !unicode.IsMark(r) {
			latin = unicode.In(r, unicode.Latin)
		} else if latin {
			continue
		}
		normalized.WriteRune(r)
	}
	words := strings.FieldsFunc(norm.NFC.String(normalized.String()), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r) && !unicode.IsMark(r)
	})
	return strings.Join(words, " ")
}
