import Foundation
// AppKit's types (NSStatusItem, NSMenu, NSPopover) are main-actor isolated.
// This file states which code runs on the main actor, because the C entry
// points below are called from Go, which promises no thread.
@preconcurrency import AppKit
import SwiftUI

/// The C struct flattened into Swift values.
///
/// Every field is copied out of the pointer while still on the caller's thread,
/// which keeps the non-Sendable pointer from crossing an isolation boundary.
struct StatusSnapshot: Sendable, Equatable {
    var visible: Bool
    var icon: UInt32
    var pauseDurationsEnabled: Bool
    var primaryActionEnabled: Bool
    var title: String
    var tooltip: String
    var openLabel: String
    var recordingsLabel: String
    var quitLabel: String
    var pauseMenuLabel: String
    var pause15Label: String
    var pause30Label: String
    var pause60Label: String
    var pauseIndefiniteLabel: String
    var primaryActionLabel: String
}

/// The callback and its user data, which exist only to be handed back to the
/// action methods later.
///
/// A raw pointer cannot be proven safe to share across threads, so this wrapper
/// takes responsibility for it explicitly. The lifetime is the caller's:
/// daygo_status_item.h requires the pointer to stay valid until dg_status_item_stop.
private struct StatusHandles: @unchecked Sendable {
    var callback: dg_status_item_action_callback_v1?
    var data: UnsafeMutableRawPointer?
}

private struct StatusPanelHandles: @unchecked Sendable {
    var onVisibility: dg_status_panel_visibility_callback_v1?
    var onTogglePlan: dg_status_panel_plan_callback_v1?
    var onShowPlans: dg_status_panel_show_plans_callback_v1?
    var data: UnsafeMutableRawPointer?
}

private func snapshot(from state: UnsafePointer<dg_status_item_state_v1>) -> StatusSnapshot {
    StatusSnapshot(
        visible: state.pointee.visible != 0,
        icon: state.pointee.icon,
        pauseDurationsEnabled: state.pointee.pause_durations_enabled != 0,
        primaryActionEnabled: state.pointee.primary_action_enabled != 0,
        title: String(cString: state.pointee.title),
        tooltip: String(cString: state.pointee.tooltip),
        openLabel: String(cString: state.pointee.open_label),
        recordingsLabel: String(cString: state.pointee.recordings_label),
        quitLabel: String(cString: state.pointee.quit_label),
        pauseMenuLabel: String(cString: state.pointee.pause_menu_label),
        pause15Label: String(cString: state.pointee.pause_15_label),
        pause30Label: String(cString: state.pointee.pause_30_label),
        pause60Label: String(cString: state.pointee.pause_60_label),
        pauseIndefiniteLabel: String(cString: state.pointee.pause_indefinite_label),
        primaryActionLabel: String(cString: state.pointee.primary_action_label)
    )
}

@MainActor
private final class StatusController: NSObject, NSPopoverDelegate {
    let item: NSStatusItem
    // Retained as the right-click / Ctrl+click fallback menu so recovery and
    // quit actions stay reachable even without opening the popover.
    let menu = NSMenu()
    let popover = NSPopover()
    let model: StatusPanelModel
    var handles: StatusHandles
    private var currentSnapshot: StatusSnapshot?
    private var outsideClickMonitor: Any?
    private static var nextPanelSession: UInt64 = 0
    private var panelSession: UInt64 = 0

    init(snapshot: StatusSnapshot, handles: StatusHandles) {
        item = NSStatusBar.system.statusItem(withLength: NSStatusItem.squareLength)
        self.handles = handles
        var actionBridge: ((UInt32, Bool) -> Void)?
        var planBridge: ((StatusPanelPlanPayload) -> Void)?
        var morePlansBridge: (() -> Void)?
        model = StatusPanelModel(
            status: snapshot,
            onAction: { action, close in actionBridge?(action, close) },
            onTogglePlan: { planBridge?($0) },
            onShowPlans: { morePlansBridge?() }
        )
        super.init()
        actionBridge = { [weak self] action, close in
            guard let self else { return }
            if close { self.closePopover() }
            self.handles.callback?(action, self.handles.data)
        }
        planBridge = { [weak self] item in
            guard let self, self.panelSession != 0, let details = self.model.details, details.canTogglePlans else { return }
            let callbacks = currentPanelHandles()
            details.logicalDay.withCString { day in
                item.status.withCString { previous in
                    callbacks.onTogglePlan?(self.panelSession, day, item.id, previous, callbacks.data)
                }
            }
        }
        morePlansBridge = { [weak self] in
            guard let self, self.panelSession != 0, self.model.details != nil else { return }
            let callbacks = currentPanelHandles()
            callbacks.onShowPlans?(self.panelSession, callbacks.data)
            self.closePopover()
        }

        menu.autoenablesItems = false
        let hosting = NSHostingController(rootView: StatusPanelView(model: model))
        hosting.sizingOptions = [.preferredContentSize]
        popover.contentViewController = hosting
        popover.behavior = .transient
        popover.animates = true
        popover.delegate = self

        if let button = item.button {
            button.target = self
            button.action = #selector(statusButtonClicked(_:))
            button.sendAction(on: [.leftMouseUp, .rightMouseUp])
        }
        update(snapshot: snapshot)
    }

    func update(snapshot: StatusSnapshot) {
        // Successful captures often publish the same surface. Preserve the
        // fallback menu and avoid redundant view publishes when unchanged.
        guard currentSnapshot != snapshot else { return }
        currentSnapshot = snapshot
        model.status = snapshot
        let symbol: String
        switch snapshot.icon {
        case UInt32(DG_STATUS_ICON_ACTIVE): symbol = "record.circle.fill"
        case UInt32(DG_STATUS_ICON_BUSY): symbol = "hourglass"
        case UInt32(DG_STATUS_ICON_PAUSED): symbol = "pause.circle"
        case UInt32(DG_STATUS_ICON_WARNING): symbol = "exclamationmark.circle"
        default: symbol = "record.circle"
        }
        item.button?.image = NSImage(systemSymbolName: symbol, accessibilityDescription: snapshot.title.isEmpty ? snapshot.tooltip : snapshot.title)
        item.button?.image?.isTemplate = true
        // squareLength sizes the button for an icon alone; also setting a title
        // crams text into that square and renders as clipped, garbled glyphs.
        item.button?.title = ""
        item.button?.toolTip = snapshot.title.isEmpty ? snapshot.tooltip : "\(snapshot.tooltip) — \(snapshot.title)"
        rebuildMenu(snapshot: snapshot)
        item.isVisible = snapshot.visible
        if !snapshot.visible {
            closePopover()
        }
    }

    func updateDetails(_ details: StatusPanelPayload, session: UInt64) {
        guard panelSession == session, popover.isShown, model.details != details else { return }
        model.details = details
    }

    func teardown() {
        closePopover()
        NSStatusBar.system.removeStatusItem(item)
    }

    @objc private func statusButtonClicked(_ sender: Any?) {
        guard let button = item.button else { return }
        let event = NSApp.currentEvent
        let isRightClick = event?.type == .rightMouseUp
            || (event?.modifierFlags.contains(.control) ?? false)
        if isRightClick {
            closePopover()
            // Temporarily attach the fallback NSMenu for right-click, then
            // detach so subsequent left-clicks keep toggling the popover.
            item.menu = menu
            button.performClick(nil)
            item.menu = nil
            return
        }
        if popover.isShown {
            closePopover()
        } else {
            openPopover(relativeTo: button)
        }
    }

    func openPopover(relativeTo button: NSStatusBarButton) {
        model.details = nil
        popover.show(relativeTo: button.bounds, of: button, preferredEdge: .minY)
        guard popover.isShown else { return }
        Self.nextPanelSession += 1
        panelSession = Self.nextPanelSession
        let callbacks = currentPanelHandles()
        callbacks.onVisibility?(panelSession, 1, callbacks.data)
        popover.contentViewController?.view.window?.makeKey()
        installOutsideClickMonitor()
    }

    func closePopover() {
        endPanelSession()
        if popover.isShown {
            popover.performClose(nil)
        }
    }

    func popoverDidClose(_ notification: Notification) {
        if !popover.isShown {
            endPanelSession()
        }
    }

    private func endPanelSession() {
        removeOutsideClickMonitor()
        guard panelSession != 0 else { return }
        let session = panelSession
        panelSession = 0
        model.details = nil
        let callbacks = currentPanelHandles()
        callbacks.onVisibility?(session, 0, callbacks.data)
    }

    private func installOutsideClickMonitor() {
        removeOutsideClickMonitor()
        // When Daygo runs in .accessory mode (window hidden), NSPopover's
        // .transient behavior does not always dismiss on clicks into other
        // apps. A global monitor active only while shown closes it reliably.
        outsideClickMonitor = NSEvent.addGlobalMonitorForEvents(matching: [.leftMouseDown, .rightMouseDown]) { [weak self] _ in
            runOnMainActor { self?.closePopover() }
        }
    }

    private func removeOutsideClickMonitor() {
        if let monitor = outsideClickMonitor {
            NSEvent.removeMonitor(monitor)
            outsideClickMonitor = nil
        }
    }

    private func rebuildMenu(snapshot: StatusSnapshot) {
        menu.removeAllItems()

        let state = NSMenuItem(title: snapshot.title, action: nil, keyEquivalent: "")
        state.isEnabled = false
        menu.addItem(state)
        menu.addItem(.separator())

        let open = NSMenuItem(title: snapshot.openLabel, action: #selector(openAction(_:)), keyEquivalent: "")
        open.target = self
        menu.addItem(open)

        if snapshot.pauseDurationsEnabled {
            let header = NSMenuItem(title: snapshot.pauseMenuLabel, action: nil, keyEquivalent: "")
            header.isEnabled = false
            menu.addItem(header)
            let durations: [(String, Int)] = [
                (snapshot.pause15Label, Int(DG_STATUS_ITEM_PAUSE_15)),
                (snapshot.pause30Label, Int(DG_STATUS_ITEM_PAUSE_30)),
                (snapshot.pause60Label, Int(DG_STATUS_ITEM_PAUSE_60)),
                (snapshot.pauseIndefiniteLabel, Int(DG_STATUS_ITEM_PAUSE_INDEFINITE)),
            ]
            for (label, action) in durations {
                let entry = NSMenuItem(title: label, action: #selector(durationAction(_:)), keyEquivalent: "")
                entry.target = self
                entry.tag = action
                entry.indentationLevel = 1
                menu.addItem(entry)
            }
        } else {
            let primary = NSMenuItem(title: snapshot.primaryActionLabel, action: #selector(pauseAction(_:)), keyEquivalent: "")
            primary.target = self
            primary.isEnabled = snapshot.primaryActionEnabled
            menu.addItem(primary)
        }

        let recordings = NSMenuItem(title: snapshot.recordingsLabel, action: #selector(recordingsAction(_:)), keyEquivalent: "")
        menu.addItem(.separator())
        recordings.target = self
        menu.addItem(recordings)

        menu.addItem(.separator())

        let quit = NSMenuItem(title: snapshot.quitLabel, action: #selector(quitAction(_:)), keyEquivalent: "")
        quit.target = self
        menu.addItem(quit)
    }

    @objc func openAction(_ sender: Any?) { handles.callback?(UInt32(DG_STATUS_ITEM_OPEN), handles.data) }
    @objc func pauseAction(_ sender: Any?) { handles.callback?(UInt32(DG_STATUS_ITEM_TOGGLE_PAUSE), handles.data) }
    @objc func durationAction(_ sender: Any?) {
        guard let item = sender as? NSMenuItem else { return }
        handles.callback?(UInt32(item.tag), handles.data)
    }
    @objc func recordingsAction(_ sender: Any?) { handles.callback?(UInt32(DG_STATUS_ITEM_OPEN_RECORDINGS), handles.data) }
    @objc func quitAction(_ sender: Any?) { handles.callback?(UInt32(DG_STATUS_ITEM_QUIT), handles.data) }
}

private let statusLock = NSLock()
private nonisolated(unsafe) var statusController: StatusController?
private nonisolated(unsafe) var panelHandles = StatusPanelHandles()

private func currentPanelHandles() -> StatusPanelHandles {
    statusLock.lock()
    defer { statusLock.unlock() }
    return panelHandles
}

@MainActor
private func applyStatus(_ snapshot: StatusSnapshot, _ handles: StatusHandles) {
    statusLock.lock()
    let existing = statusController
    statusLock.unlock()
    if let existing {
        existing.handles = handles
        existing.update(snapshot: snapshot)
    } else {
        let created = StatusController(snapshot: snapshot, handles: handles)
        statusLock.lock()
        statusController = created
        statusLock.unlock()
    }
}

@MainActor
private func applyPanelDetails(_ details: StatusPanelPayload, session: UInt64) {
    statusLock.lock()
    let existing = statusController
    statusLock.unlock()
    existing?.updateDetails(details, session: session)
}

@MainActor
private func clearStatus() {
    statusLock.lock()
    let existing = statusController
    statusController = nil
    statusLock.unlock()
    existing?.teardown()
}

/// Runs body on the main actor from any thread.
///
/// Off the main thread the hop is async, not sync, and that asymmetry is
/// load-bearing: a status repaint is fired from the recorder's event callback,
/// which runs on the goroutine draining Recorder.run. During shutdown the main
/// thread is inside Recorder.Stop blocked on <-done waiting for that same
/// goroutine to exit. A sync hop here would block the goroutine on the main
/// thread while the main thread blocks on the goroutine — a deadlock that hangs
/// the app on menu-bar Quit. Async lets the repaint queue and return, so the
/// goroutine finishes and Stop unblocks. Repaints carry no return value, so
/// nothing depends on the hop completing before this returns.
private func runOnMainActor(_ body: @escaping @Sendable @MainActor () -> Void) {
    if Thread.isMainThread {
        MainActor.assumeIsolated { body() }
    } else {
        DispatchQueue.main.async { MainActor.assumeIsolated { body() } }
    }
}

@_cdecl("dg_status_item_set")
func dg_status_item_set(_ requested: UInt32, _ state: UnsafePointer<dg_status_item_state_v1>?, _ callback: dg_status_item_action_callback_v1?, _ data: UnsafeMutableRawPointer?) -> Int32 {
    guard requested == DG_STATUS_ITEM_ABI_MAJOR, let state, state.pointee.icon <= UInt32(DG_STATUS_ICON_WARNING) else { return -1 }
    let snapshot = snapshot(from: state)
    let handles = StatusHandles(callback: callback, data: data)
    runOnMainActor { applyStatus(snapshot, handles) }
    return 0
}

@_cdecl("dg_status_item_stop")
func dg_status_item_stop() {
    statusLock.lock()
    panelHandles = StatusPanelHandles()
    statusLock.unlock()
    runOnMainActor { clearStatus() }
}

@_cdecl("dg_status_item_is_available")
func dg_status_item_is_available() -> Int32 {
    let query: @Sendable @MainActor () -> Int32 = {
        statusLock.lock()
        let controller = statusController
        statusLock.unlock()
        guard let controller, controller.item.isVisible, controller.item.button != nil else { return 0 }
        return 1
    }
    if Thread.isMainThread { return MainActor.assumeIsolated { query() } }
    return DispatchQueue.main.sync { MainActor.assumeIsolated { query() } }
}

@_cdecl("dg_status_panel_set_callbacks")
func dg_status_panel_set_callbacks(
    _ requested: UInt32,
    _ onVisibility: dg_status_panel_visibility_callback_v1?,
    _ onTogglePlan: dg_status_panel_plan_callback_v1?,
    _ onShowPlans: dg_status_panel_show_plans_callback_v1?,
    _ data: UnsafeMutableRawPointer?
) -> Int32 {
    guard requested == DG_STATUS_PANEL_ABI_MAJOR else { return -1 }
    statusLock.lock()
    panelHandles = StatusPanelHandles(onVisibility: onVisibility, onTogglePlan: onTogglePlan, onShowPlans: onShowPlans, data: data)
    statusLock.unlock()
    return 0
}

@_cdecl("dg_status_panel_set")
func dg_status_panel_set(_ requested: UInt32, _ session: UInt64, _ raw: UnsafePointer<CChar>?) -> Int32 {
    guard requested == DG_STATUS_PANEL_ABI_MAJOR, session != 0, let raw else { return -1 }
    let maxBytes = 65536
    let length = strnlen(raw, maxBytes + 1)
    guard length > 0, length <= maxBytes else { return -1 }
    let data = Data(bytes: raw, count: length)
    guard let payload = try? JSONDecoder().decode(StatusPanelPayload.self, from: data) else { return -1 }
    runOnMainActor { applyPanelDetails(payload, session: session) }
    return 0
}

#if DAYGO_NATIVE_TESTS
@MainActor func statusItemMenuForSmoke() -> NSMenu? { statusController?.menu }
@MainActor func statusPanelDetailsForSmoke() -> StatusPanelPayload? { statusController?.model.details }
@MainActor func openStatusPanelForSmoke() {
    guard let controller = statusController, let button = controller.item.button else { return }
    controller.openPopover(relativeTo: button)
}
@MainActor func closeStatusPanelForSmoke() { statusController?.closePopover() }
@MainActor func statusPanelTriggerToggleForSmoke() {
    guard let model = statusController?.model, let item = model.details?.plans.first else { return }
    model.onTogglePlan(item)
}
@MainActor func statusPanelTriggerShowPlansForSmoke() { statusController?.model.onShowPlans() }
#endif
