package app

// Settings DTOs mirror docs/05 §5.5.2. Every field carries an explicit json tag
// in lowerCamelCase (docs/05 §5.3.1); the frontend reads these names directly,
// so a change here is a breaking wire change.

// SettingsDTO is the full effective settings state, with defaults applied and
// values normalized.
type SettingsDTO struct {
	Capture       CaptureSettingsDTO      `json:"capture"`
	Privacy       PrivacySettingsDTO      `json:"privacy"`
	Storage       StorageSettingsDTO      `json:"storage"`
	Notifications NotificationSettingsDTO `json:"notifications"`
	Appearance    AppearanceSettingsDTO   `json:"appearance"`
	LLM           LLMSettingsDTO          `json:"llm"`
	Chat          ChatSettingsDTO         `json:"chat"`
	System        SystemSettingsDTO       `json:"system"`
	Telemetry     TelemetrySettingsDTO    `json:"telemetry"`
}

type CaptureSettingsDTO struct {
	IntervalSeconds int `json:"intervalSeconds"`
	CaptureHeight   int `json:"captureHeight"`
}

type PrivacySettingsDTO struct {
	BlockedApplicationIDs []string `json:"blockedApplicationIds"`
}

type StorageSettingsDTO struct {
	RecordingsLimitBytes int64 `json:"recordingsLimitBytes"`
}

type NotificationSettingsDTO struct {
	JournalReminderEnabled bool   `json:"journalReminderEnabled"`
	JournalReminderTime    string `json:"journalReminderTime"`
}

type AppearanceSettingsDTO struct {
	Theme string `json:"theme"`
	// Language is the one documented sentinel (docs/05 §5.3.3): an empty string
	// means "follow the system", which is a real preference, not a missing
	// value. It is therefore a plain string, not a pointer.
	Language string `json:"language"`
}

// LLMSettingsDTO covers the model-facing settings. Card and summary language
// is not configurable: it follows AppearanceSettingsDTO.Language.
type LLMSettingsDTO struct {
	// ShowTokenUsage reveals the token-usage card of the daily and weekly
	// reports. Default off; presentation only, GetTokenUsage stays callable
	// either way.
	ShowTokenUsage bool `json:"showTokenUsage"`
}

type SystemSettingsDTO struct {
	LaunchAtLogin     bool `json:"launchAtLogin"`
	ShowDockIcon      bool `json:"showDockIcon"`
	AgentEditsEnabled bool `json:"agentEditsEnabled"`
	MCPHTTPEnabled    bool `json:"mcpHttpEnabled"`
	// TestToolsEnabled reveals the sidebar test page, which gathers the
	// test-only features (capture test, history reset). Default off.
	TestToolsEnabled bool `json:"testToolsEnabled"`
	// OnboardingCompleted is set once the first-run guide finishes or is
	// skipped. v25 marks it for databases that were already in use.
	OnboardingCompleted bool `json:"onboardingCompleted"`
}

// ChatSettingsDTO carries the global chat memory: user-authored free text
// (like a CLAUDE.md) injected into every conversation's system prompt
// (decisions/chat-session-model). EditMode is the chat agent sandbox gate
// (docs/05 §5.12): "readonly" (default) or "edits"; it is independent of
// SystemSettingsDTO.AgentEditsEnabled, which gates the agent.sock channel.
type ChatSettingsDTO struct {
	Memory   string `json:"memory"`
	EditMode string `json:"editMode"`
}

type TelemetrySettingsDTO struct {
	AnalyticsOptIn      bool `json:"analyticsOptIn"`
	CrashReportingOptIn bool `json:"crashReportingOptIn"`
}

// SettingsPatchDTO is a partial update. Every field is a pointer because nil is
// the only representation of "this call does not change this setting": a plain
// bool or string could not distinguish "leave it" from "set it to false/empty"
// (docs/05 §5.5.1).
type SettingsPatchDTO struct {
	IntervalSeconds        *int      `json:"intervalSeconds,omitempty"`
	CaptureHeight          *int      `json:"captureHeight,omitempty"`
	BlockedApplicationIDs  *[]string `json:"blockedApplicationIds,omitempty"`
	RecordingsLimitBytes   *int64    `json:"recordingsLimitBytes,omitempty"`
	JournalReminderEnabled *bool     `json:"journalReminderEnabled,omitempty"`
	JournalReminderTime    *string   `json:"journalReminderTime,omitempty"`
	Theme                  *string   `json:"theme,omitempty"`
	Language               *string   `json:"language,omitempty"`
	ShowTokenUsage         *bool     `json:"showTokenUsage,omitempty"`
	ChatMemory             *string   `json:"chatMemory,omitempty"`
	ChatEditMode           *string   `json:"chatEditMode,omitempty"`
	LaunchAtLogin          *bool     `json:"launchAtLogin,omitempty"`
	ShowDockIcon           *bool     `json:"showDockIcon,omitempty"`
	AgentEditsEnabled      *bool     `json:"agentEditsEnabled,omitempty"`
	MCPHTTPEnabled         *bool     `json:"mcpHttpEnabled,omitempty"`
	TestToolsEnabled       *bool     `json:"testToolsEnabled,omitempty"`
	OnboardingCompleted    *bool     `json:"onboardingCompleted,omitempty"`
	AnalyticsOptIn         *bool     `json:"analyticsOptIn,omitempty"`
	CrashReportingOptIn    *bool     `json:"crashReportingOptIn,omitempty"`
}
