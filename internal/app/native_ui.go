package app

import (
	"context"
	"log"
	"sync"

	"github.com/Jwz-git/Daygo/internal/platform"
)

// NativeUiLabelsDTO is the localized copy for native surfaces that render
// outside the webview and are not the status item: the platform application
// picker, application menu, the journal reminder notification, the update window
// and the copy it shows when an install is refused.
// vue-i18n cannot reach them, so the frontend pushes the translated bundle
// (docs/05 §5.5.1) and this layer routes each field to its surface — no
// adapter ever holds a locale.
type NativeUiLabelsDTO struct {
	// ApplicationPickerTitle titles the native application picker. Used where
	// the platform panel renders an app-supplied title.
	ApplicationPickerTitle string `json:"applicationPickerTitle"`
	// ApplicationPickerFilter names the executable filter in the application
	// picker. It is an affordance, not a security boundary.
	ApplicationPickerFilter string `json:"applicationPickerFilter"`
	// UpdateOwnerRequired is what the platform updater reports when an install
	// is refused because this instance is not the capture owner.
	UpdateOwnerRequired string `json:"updateOwnerRequired"`
	// UpdateWindow is the copy of the update window on platforms where Daygo
	// draws it (platform.UpdateWindowSink).
	UpdateWindow    platform.UpdateWindowLabels    `json:"updateWindow"`
	ApplicationMenu platform.ApplicationMenuLabels `json:"applicationMenu"`
	// JournalReminderTitle / JournalReminderBody are the copy of the daily
	// journal reminder notification. Its recurrence is owned by
	// journal_reminder.go; the adapter only delivers what it is handed, so the
	// localized wording travels this same push path
	// (docs/decisions/notifications-journal-reminder.md).
	JournalReminderTitle string `json:"journalReminderTitle"`
	JournalReminderBody  string `json:"journalReminderBody"`
	// Plan notification copy (plan_reminder.go). The frontend pushes them with
	// literal placeholders that Go fills in: {title}, {start}, {end} for a
	// block starting; {title}, {minutes} for distraction inside a block;
	// {minutes}, {limit} for the day's distraction passing the goal's limit.
	PlanStartTitle       string `json:"planStartTitle"`
	PlanStartBody        string `json:"planStartBody"`
	PlanDistractionTitle string `json:"planDistractionTitle"`
	PlanDistractionBody  string `json:"planDistractionBody"`
	DayDistractionTitle  string `json:"dayDistractionTitle"`
	DayDistractionBody   string `json:"dayDistractionBody"`
}

// defaultNativeUiLabels seeds the native surfaces before the frontend pushes a
// bundle. zh-CN is the default interface language (settings.DefaultLanguage),
// so the seed matches what most users would otherwise wait for.
//
// Every field must be non-empty: these surfaces have no other copy source, so
// an empty seed renders an untitled or unexplained native dialog.
func defaultNativeUiLabels() NativeUiLabelsDTO {
	return NativeUiLabelsDTO{
		ApplicationPickerTitle:  "选择应用",
		ApplicationPickerFilter: "Windows 应用 (*.exe)",
		UpdateOwnerRequired:     "只有持有捕获所有权的 Daygo 实例才能安装更新。",
		UpdateWindow: platform.UpdateWindowLabels{
			WindowTitle:      "软件更新",
			PermissionTitle:  "要自动检查更新吗？",
			PermissionBody:   "定期检查新版本，不会上传任何屏幕内容或使用数据。之后可以在设置里更改。",
			PermissionAllow:  "自动检查",
			PermissionDeny:   "暂不",
			CheckingTitle:    "正在检查更新…",
			AvailableTitle:   "有新版本可用",
			AvailableBody:    "下载时不影响录制，准备好后由你决定何时重启。",
			DownloadedBody:   "新版本已经下载好，安装时 Daygo 会重启。",
			ManualBody:       "这个版本需要到网页上手动下载。",
			ReleaseNotes:     "查看更新内容",
			AutoDownload:     "以后自动下载并安装更新",
			Download:         "下载更新",
			Install:          "安装更新",
			InstallRelaunch:  "安装并重启",
			Later:            "以后再说",
			InstallOnQuit:    "退出时安装",
			Skip:             "跳过此版本",
			DownloadingTitle: "正在下载更新…",
			ExtractingTitle:  "正在准备安装…",
			ReadyTitle:       "更新已准备好",
			ReadyBody:        "Daygo 会先保存正在进行的录制，再重启到新版本。",
			InstallingTitle:  "正在安装更新…",
			UpToDateTitle:    "已是最新版本",
			UnavailableTitle: "暂时没有可安装的更新",
			ErrorTitle:       "更新没有完成",
			ErrorBody:        "请稍后再试一次。",
			SaveFailedBody:   "录制没能保存，所以没有重启，录制也已停止。请检查磁盘空间，再重新开始录制。更新会在你退出 Daygo 时安装。",
			Cancel:           "取消",
			Close:            "好",
		},
		ApplicationMenu: platform.ApplicationMenuLabels{
			Hide: "隐藏 Daygo", HideOthers: "隐藏其他应用", ShowAll: "显示全部", Quit: "退出 Daygo", Edit: "编辑", Undo: "撤销", Redo: "重做", Cut: "剪切", Copy: "复制", Paste: "粘贴", PasteMatch: "粘贴并匹配样式", Delete: "删除", SelectAll: "全选", Speech: "语音", StartSpeaking: "开始朗读", StopSpeaking: "停止朗读", Window: "窗口", Minimize: "最小化", Zoom: "缩放", FullScreen: "全屏",
		},
		JournalReminderTitle: "记一下今天的日记",
		JournalReminderBody:  "花几分钟记录今天的进展和明天的计划。",
		PlanStartTitle:       "开始：{title}",
		PlanStartBody:        "计划时间 {start}–{end}",
		PlanDistractionTitle: "有点分心了",
		PlanDistractionBody:  "「{title}」进行中已分心 {minutes} 分钟。",
		DayDistractionTitle:  "今天的分心超过上限",
		DayDistractionBody:   "今天已分心 {minutes} 分钟，上限是 {limit} 分钟。",
	}
}

type nativeUiLabelStore struct {
	mu     sync.RWMutex
	labels NativeUiLabelsDTO
}

func (s *nativeUiLabelStore) get() NativeUiLabelsDTO {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.labels
}

func (s *nativeUiLabelStore) set(labels NativeUiLabelsDTO) {
	s.mu.Lock()
	s.labels = labels
	s.mu.Unlock()
}

// SetNativeUiLabels stores the localized copy for native surfaces outside the
// webview and forwards the update copy to the platform updater. It is safe to
// call on any instance: the picker reads the store at call time, and an adapter
// without a native update dialog simply never receives the copy.
func (b *Backend) SetNativeUiLabels(labels NativeUiLabelsDTO) error {
	b.nativeLabels.set(labels)
	b.nudgeJournalReminder()
	b.pushUpdateCopy()
	b.pushApplicationMenuCopy()
	return nil
}

func (b *Backend) pushApplicationMenuCopy() {
	sink, ok := b.system.(platform.ApplicationMenuCopySink)
	if !ok {
		return
	}
	labels := b.nativeLabels.get().ApplicationMenu
	if labels.Quit == "" {
		labels = defaultNativeUiLabels().ApplicationMenu
	}
	if err := sink.SetApplicationMenuLabels(context.Background(), labels); err != nil {
		log.Printf("application menu localization unavailable")
	}
}

// pushUpdateCopy hands the update copy to an adapter that shows it: the refusal
// message, and the whole window where Daygo draws it. Adapters whose update UI
// is entirely rendered by the system implement neither sink and are skipped.
func (b *Backend) pushUpdateCopy() {
	labels := b.nativeLabels.get()
	if sink, ok := b.updater.(platform.UpdateCopySink); ok {
		sink.SetInstallRefusedMessage(labels.UpdateOwnerRequired)
	}
	if sink, ok := b.updater.(platform.UpdateWindowSink); ok {
		window := labels.UpdateWindow
		if window.WindowTitle == "" {
			window = defaultNativeUiLabels().UpdateWindow
		}
		sink.SetUpdateWindowLabels(window)
	}
}

// pushUpdateTheme makes the update window follow the app's theme rather than
// only the system appearance.
func (b *Backend) pushUpdateTheme(theme string) {
	if sink, ok := b.updater.(platform.UpdateWindowSink); ok {
		sink.SetUpdateWindowTheme(theme)
	}
}
