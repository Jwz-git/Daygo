import AppKit
import Foundation
import IOKit.pwr_mgt
import WebKit

private final class ObservedEvents: @unchecked Sendable {
  let lock = NSLock()
  var shutdowns = 0
  var windowCloses = 0
  func record(_ kind: UInt32) {
    lock.lock()
    defer { lock.unlock() }
    if kind == UInt32(DG_SYSTEM_SHUTDOWN) { shutdowns += 1 }
    if kind == UInt32(DG_SYSTEM_WINDOW_CLOSE_REQUESTED) { windowCloses += 1 }
  }
  func count() -> Int {
    lock.lock()
    defer { lock.unlock() }
    return shutdowns
  }
  func closeCount() -> Int {
    lock.lock()
    defer { lock.unlock() }
    return windowCloses
  }
}
private let observed = ObservedEvents()
private func onEvent(_ kind: UInt32, _ at: Int64, _ data: UnsafeMutableRawPointer?) {
  observed.record(kind)
}
private func onAction(_ action: UInt32, _ data: UnsafeMutableRawPointer?) {}

private final class ObservedPanel: @unchecked Sendable {
  let lock = NSLock()
  var session: UInt64 = 0
  var closed: UInt64 = 0
  var toggle: (UInt64, String, Int64, String)?
  var showPlans: UInt64 = 0
}
private let observedPanel = ObservedPanel()
private func onPanelVisibility(_ id: UInt64, _ visible: UInt32, _ data: UnsafeMutableRawPointer?) {
  observedPanel.lock.lock()
  defer { observedPanel.lock.unlock() }
  if visible == 1 { observedPanel.session = id } else { observedPanel.closed = id }
}
private func onPanelToggle(
  _ session: UInt64, _ day: UnsafePointer<CChar>?, _ id: Int64,
  _ previous: UnsafePointer<CChar>?, _ data: UnsafeMutableRawPointer?
) {
  guard let day, let previous else { return }
  observedPanel.lock.lock()
  defer { observedPanel.lock.unlock() }
  observedPanel.toggle = (session, String(cString: day), id, String(cString: previous))
}
private func onPanelShowPlans(_ session: UInt64, _ data: UnsafeMutableRawPointer?) {
  observedPanel.lock.lock()
  defer { observedPanel.lock.unlock() }
  observedPanel.showPlans = session
}

@MainActor
private final class StatusMenuProbe: NSObject, NSMenuDelegate {
  private weak var menu: NSMenu?
  private(set) var opens = 0
  func menuWillOpen(_ menu: NSMenu) {
    opens += 1
    self.menu = menu
    RunLoop.main.perform(inModes: [.eventTracking]) { [weak self] in
      MainActor.assumeIsolated { self?.menu?.cancelTracking() }
    }
  }
}

private final class WorkerCompletion: @unchecked Sendable {
  let lock = NSLock()
  private var done = false
  func finish() {
    lock.lock()
    done = true
    lock.unlock()
  }
  func finished() -> Bool {
    lock.lock()
    defer { lock.unlock() }
    return done
  }
}

// Holds an anonymous assertion of `type` while reading the display flag.
private func displayHeldAwake(during type: String) -> UInt32 {
  var assertion = IOPMAssertionID(0)
  precondition(IOPMAssertionCreateWithName(type as CFString, IOPMAssertionLevel(kIOPMAssertionLevelOn),
    "Anonymous idle fixture" as CFString, &assertion) == kIOReturnSuccess)
  defer { IOPMAssertionRelease(assertion) }
  var idle = -1.0
  var held: UInt32 = 99
  precondition(dg_input_idle_query(&idle, &held) == 0 && idle >= 0 && idle.isFinite)
  return held
}

private func smokeInputIdle() {
  var idle = -1.0
  var held: UInt32 = 99
  precondition(dg_input_idle_query(nil, &held) < 0 && dg_input_idle_query(&idle, nil) < 0)
  precondition(idle == -1 && held == 99, "a rejected query must leave its outputs alone")
  precondition(dg_input_idle_query(&idle, &held) == 0 && idle >= 0 && idle.isFinite && held <= 1)
  // Video players use the current type, older ones the legacy type.
  precondition(displayHeldAwake(during: "PreventUserIdleDisplaySleep") == 1)
  precondition(displayHeldAwake(during: "NoDisplaySleepAssertion") == 1)
  // Keeping only the machine awake (downloads, audio) says nothing about the
  // screen. Compare with the current state: another app may hold the display.
  precondition(dg_input_idle_query(&idle, &held) == 0)
  precondition(displayHeldAwake(during: "PreventUserIdleSystemSleep") == held)
}

@main
struct SystemSmoke {
  @MainActor static func main() {
    let event = NSAppleEventDescriptor(eventClass: AEEventClass(kCoreEventClass),
      eventID: AEEventID(kAEOpenApplication), targetDescriptor: nil,
      returnID: AEReturnID(kAutoGenerateReturnID), transactionID: AETransactionID(kAnyTransactionID))
    precondition(!isLoginLaunch(nil) && !isLoginLaunch(event))
    event.setParam(NSAppleEventDescriptor(enumCode: OSType(keyAELaunchedAsLogInItem)), forKeyword: AEKeyword(keyAEPropData))
    precondition(isLoginLaunch(event))
    smokeInputIdle()
    let app = NSApplication.shared
    app.finishLaunching()
    precondition(dg_activation_policy_set(UInt32(DG_ACTIVATION_REGULAR)) == 0)
    let window = NSWindow(contentRect: NSRect(x: 0, y: 0, width: 400, height: 300),
      styleMask: [.titled, .closable], backing: .buffered, defer: false)
    window.title = "Anonymous Dock fixture"
    window.orderFront(nil)
    precondition(dg_activation_policy_set(99) < 0)
    precondition(dg_activation_policy_set(UInt32(DG_ACTIVATION_ACCESSORY)) == 0)
    precondition(window.isVisible, "hiding Dock must preserve a visible window")
    precondition(app.activationPolicy() == .accessory)
    // AppKit returns false when the requested policy is already in effect.
    // The ABI is an idempotent setter, including after a host changes policy.
    precondition(dg_activation_policy_set(UInt32(DG_ACTIVATION_ACCESSORY)) == 0)
    precondition(dg_status_item_is_available() == 0)
    let text = strdup("Fixture")!
    defer { free(text) }
    let p = UnsafePointer(text)
    var status = dg_status_item_state_v1()
    status.visible = 1
    status.title = p
    status.tooltip = p
    status.open_label = p
    status.recordings_label = p
    status.quit_label = p
    status.pause_menu_label = p
    status.pause_15_label = p
    status.pause_30_label = p
    status.pause_60_label = p
    status.pause_indefinite_label = p
    status.primary_action_label = p
    precondition(dg_status_item_set(DG_STATUS_ITEM_ABI_MAJOR, &status, onAction, nil) == 0)
    precondition(dg_status_item_is_available() == 1)
    let firstHeader = statusItemMenuForSmoke()!.items[0]
    precondition(firstHeader.title == "Fixture" && !firstHeader.isEnabled)
    precondition(dg_status_item_set(DG_STATUS_ITEM_ABI_MAJOR, &status, onAction, nil) == 0)
    precondition(statusItemMenuForSmoke()!.items[0] === firstHeader)
    precondition(dg_status_panel_set_callbacks(99, onPanelVisibility, onPanelToggle, onPanelShowPlans, nil) < 0)
    precondition(dg_status_panel_set_callbacks(DG_STATUS_PANEL_ABI_MAJOR, onPanelVisibility, onPanelToggle, onPanelShowPlans, nil) == 0)
    verifyStatusPanelPlacement()
    app.hide(nil)
    RunLoop.current.run(until: Date().addingTimeInterval(0.1))
    precondition(app.isHidden)
    clickStatusPanelForSmoke(.leftMouseUp)
    let firstSession = observedPanel.session
    precondition(firstSession != 0 && statusPanelDetailsForSmoke() == nil)
    let panel = statusPanelWindowForSmoke()!
    precondition(panel.isVisible && app.isHidden)
    precondition(panel.styleMask.contains(.nonactivatingPanel) && !panel.styleMask.contains(.titled))
    precondition(!panel.isOpaque && panel.hasShadow && panel.contentView?.layer?.cornerRadius == 18)
    let initialFrame = panel.frame
    precondition(abs(initialFrame.width - 264) < 1)
    let anchor = statusPanelAnchorForSmoke()!
    precondition(abs(initialFrame.minX - max(anchor.visibleFrame.minX, min(anchor.iconLeft, anchor.visibleFrame.maxX - initialFrame.width))) < 1)
    precondition(abs(initialFrame.maxY - (min(anchor.menuBottom, anchor.visibleFrame.maxY) - 4)) < 1)
    precondition("{}".withCString { dg_status_panel_set(DG_STATUS_PANEL_ABI_MAJOR, firstSession, $0) } < 0)
    precondition(String(repeating: "x", count: 65537).withCString { dg_status_panel_set(DG_STATUS_PANEL_ABI_MAJOR, firstSession, $0) } < 0)
    let panelJSON = ##"{"logicalDay":"2026-12-02","dayBadge":"Today 12/02","pause15Short":"15m","pause30Short":"30m","pause60Short":"1hr","pauseIndefiniteShort":"No limit","quitShort":"Quit","showSummary":true,"focusCaption":"Focus","focusValue":"3h 15m / 4h","focusProgress":0.81,"focusFulfilled":false,"showProgressBar":true,"showDistraction":true,"distractionCaption":"Distraction","distractionValue":"18m","distractionOver":false,"planSectionTitle":"Today's plan","planCountText":"1 / 2","plans":[{"id":42,"timeRange":"10:30–12:00","title":"Fixture block","status":"planned","active":true,"badge":"Now"}],"morePlansText":"1 more","canTogglePlans":true}"##
    precondition(panelJSON.withCString { dg_status_panel_set(99, firstSession, $0) } < 0)
    precondition(panelJSON.withCString { dg_status_panel_set(DG_STATUS_PANEL_ABI_MAJOR, firstSession, $0) } == 0)
    let resizeDeadline = Date().addingTimeInterval(2)
    while panel.frame.height <= initialFrame.height && Date() < resizeDeadline {
      RunLoop.current.run(until: Date().addingTimeInterval(0.01))
    }
    precondition(panel.frame.height > initialFrame.height, "panel must grow when plan and summary arrive")
    precondition(abs(panel.frame.width - initialFrame.width) < 1, "summary must stay within the panel width")
    precondition(abs(panel.frame.minX - initialFrame.minX) < 1 && abs(panel.frame.maxY - initialFrame.maxY) < 1)
    let panelDetails = statusPanelDetailsForSmoke()!
    precondition(panelDetails.dayBadge == "Today 12/02" && panelDetails.plans.count == 1 && panelDetails.plans[0].id == 42)
    statusPanelTriggerToggleForSmoke()
    let toggle = observedPanel.toggle!
    precondition(toggle.0 == firstSession && toggle.1 == "2026-12-02" && toggle.2 == 42 && toggle.3 == "planned")
    statusPanelTriggerShowPlansForSmoke()
    precondition(observedPanel.showPlans == firstSession && observedPanel.closed == firstSession)
    precondition(!panel.isVisible)
    precondition(statusPanelDetailsForSmoke() == nil)
    RunLoop.current.run(until: Date().addingTimeInterval(0.25))
    clickStatusPanelForSmoke(.leftMouseUp)
    let secondSession = observedPanel.session
    precondition(secondSession != firstSession)
    precondition(panelJSON.withCString { dg_status_panel_set(DG_STATUS_PANEL_ABI_MAJOR, firstSession, $0) } == 0)
    precondition(statusPanelDetailsForSmoke() == nil, "old session must not repaint a reopened popover")
    precondition(panelJSON.withCString { dg_status_panel_set(DG_STATUS_PANEL_ABI_MAJOR, secondSession, $0) } == 0)
    precondition(statusPanelDetailsForSmoke() != nil)
    let insideClick = NSEvent.mouseEvent(with: .leftMouseDown, location: NSPoint(x: 5, y: 35),
      modifierFlags: [], timestamp: 0, windowNumber: panel.windowNumber, context: nil,
      eventNumber: 0, clickCount: 1, pressure: 0)!
    app.sendEvent(insideClick)
    precondition(panel.isVisible && observedPanel.closed == firstSession)
    let escape = NSEvent.keyEvent(with: .keyDown, location: .zero, modifierFlags: [], timestamp: 0,
      windowNumber: panel.windowNumber, context: nil, characters: "\u{1b}",
      charactersIgnoringModifiers: "\u{1b}", isARepeat: false, keyCode: 53)!
    app.sendEvent(escape)
    precondition(observedPanel.closed == secondSession && statusPanelDetailsForSmoke() == nil && !panel.isVisible)

    app.unhide(nil)
    clickStatusPanelForSmoke(.leftMouseUp)
    precondition(panel.isVisible)
    let outsideClick = NSEvent.mouseEvent(with: .leftMouseDown, location: NSPoint(x: 100, y: 100),
      modifierFlags: [], timestamp: 0, windowNumber: window.windowNumber, context: nil,
      eventNumber: 0, clickCount: 1, pressure: 0)!
    app.sendEvent(outsideClick)
    precondition(!panel.isVisible && observedPanel.closed == observedPanel.session)
    clickStatusPanelForSmoke(.leftMouseUp)
    clickStatusPanelForSmoke(.leftMouseUp)
    precondition(!panel.isVisible && observedPanel.closed == observedPanel.session)

    let menuProbe = StatusMenuProbe()
    statusItemMenuForSmoke()!.delegate = menuProbe
    clickStatusPanelForSmoke(.rightMouseUp)
    clickStatusPanelForSmoke(.leftMouseUp, modifiers: [.control])
    precondition(menuProbe.opens == 2 && !panel.isVisible)
    status.icon = 99
    precondition(dg_status_item_set(DG_STATUS_ITEM_ABI_MAJOR, &status, onAction, nil) < 0)
    status.icon = UInt32(DG_STATUS_ICON_WARNING)
    precondition(dg_status_item_set(DG_STATUS_ITEM_ABI_MAJOR, &status, onAction, nil) == 0)
    status.visible = 0
    precondition(dg_status_item_set(DG_STATUS_ITEM_ABI_MAJOR, &status, onAction, nil) == 0)
    precondition(dg_status_item_is_available() == 0)
    dg_status_item_stop()
    dg_status_item_stop()
    precondition(dg_status_item_is_available() == 0)
    precondition(statusPanelDetailsForSmoke() == nil)
    precondition(dg_activation_policy_set(UInt32(DG_ACTIVATION_REGULAR)) == 0)
    precondition(window.isVisible, "restoring Dock must preserve a visible window")
    precondition(app.activationPolicy() == .regular)
    precondition(dg_activation_policy_set(UInt32(DG_ACTIVATION_REGULAR)) == 0)
    precondition(dg_activation_policy_set(UInt32(DG_ACTIVATION_ACCESSORY)) == 0)
    precondition(app.setActivationPolicy(.regular))
    precondition(dg_activation_policy_set(UInt32(DG_ACTIVATION_REGULAR)) == 0)
    verifyWorkerThread(app)
    verifyApplicationMenu(app)
    let body = "Dock 显示设置已保存，但暂时无法应用。请从菜单栏重新打开 Daygo 后重试。"
    let message = #"{"title":"Fixture title","message":"\#(body)","button":"Acknowledge"}"#
    precondition(message.withCString { dg_status_message_show(DG_SYSTEM_ABI_MAJOR, $0) } == 0)
    let alert = residentMessageForSmoke()!
    precondition(
      alert.messageText == "Fixture title" && alert.informativeText == body
        && alert.window.isVisible)
    verifyMessageLayout(alert)
    alert.buttons[0].performClick(nil)
    precondition(residentMessageForSmoke() == nil)
    precondition("{}".withCString { dg_status_message_show(DG_SYSTEM_ABI_MAJOR, $0) } < 0)
    precondition(dg_system_start(DG_SYSTEM_ABI_MAJOR, onEvent, nil) == 0)
    window.makeKeyAndOrderFront(nil)
    let closeButton = window.standardWindowButton(.closeButton)!
    let originalCloseAction = closeButton.action
    // Wails sets regular during launch. Reapply an already requested policy
    // after that lifecycle boundary, independently of frontend startup timing.
    precondition(dg_activation_policy_set(UInt32(DG_ACTIVATION_ACCESSORY)) == 0)
    precondition(app.setActivationPolicy(.regular))
    NotificationCenter.default.post(name: NSApplication.didFinishLaunchingNotification, object: app)
    let policyDeadline = Date().addingTimeInterval(2)
    while app.activationPolicy() != .accessory && Date() < policyDeadline {
      RunLoop.current.run(until: Date().addingTimeInterval(0.01))
    }
    precondition(app.activationPolicy() == .accessory)
    app.hide(nil)
    precondition(observed.closeCount() == 0)
    app.unhide(nil)
    closeButton.performClick(nil)
    precondition(app.isHidden && observed.closeCount() == 1)
    app.unhide(nil)
    precondition(window.isVisible)
    NSWorkspace.shared.notificationCenter.post(
      name: NSWorkspace.willPowerOffNotification, object: NSWorkspace.shared)
    precondition(observed.count() == 1)
    precondition(message.withCString { dg_status_message_show(DG_SYSTEM_ABI_MAJOR, $0) } == 0)
    verifyWindowReleaseTeardown()
    dg_system_stop()
    precondition(closeButton.action == originalCloseAction)
    precondition(residentMessageForSmoke() == nil)
    NSWorkspace.shared.notificationCenter.post(
      name: NSWorkspace.willPowerOffNotification, object: NSWorkspace.shared)
    precondition(observed.count() == 1)
    window.orderOut(nil)
    print(
      "native system smoke: main/worker policy, window close and reopen, status item and panel positioning, resizing and dismissal, feedback, main-menu localization, shutdown and teardown passed"
    )
  }

  private static func verifyStatusPanelPlacement() {
    let screen = NSRect(x: -1280, y: 30, width: 1280, height: 700)
    let size = NSSize(width: 264, height: 220)
    let aligned = statusPanelFrame(size: size, iconLeft: -430, menuBottom: 736, visibleFrame: screen)
    precondition(aligned == NSRect(x: -430, y: 506, width: 264, height: 220))
    let nearRight = statusPanelFrame(size: size, iconLeft: -50, menuBottom: 726, visibleFrame: screen)
    precondition(nearRight.origin.x == -264 && nearRight.maxY == 722)
  }

  @MainActor private static func verifyMessageLayout(_ alert: NSAlert) {
    func visibleViews(_ view: NSView) -> [NSView] {
      if view.isHidden { return [] }
      return [view] + view.subviews.flatMap { visibleViews($0) }
    }
    let views = visibleViews(alert.window.contentView!)
    let buttons = views.compactMap { $0 as? NSButton }
    precondition(buttons.count == 1 && buttons[0] === alert.buttons[0],
      "feedback must render only the configured button, without template help/suppression/empty controls")
    let body = views.compactMap { $0 as? NSTextField }.first { $0.stringValue == alert.informativeText }!
    let fitting = body.cell!.cellSize(forBounds: NSRect(x: 0, y: 0, width: body.frame.width, height: 4096))
    precondition(body.frame.height >= fitting.height - 1, "feedback body is clipped")
  }

  @MainActor private static func verifyApplicationMenu(_ app: NSApplication) {
    let menu = NSMenu()
    let appRoot = NSMenuItem(title: "Fixture", action: nil, keyEquivalent: "")
    let appMenu = NSMenu(title: "Fixture")
    let target = NSObject()
    let quit = NSMenuItem(title: "Quit", action: NSSelectorFromString("terminate:"), keyEquivalent: "q")
    quit.target = target
    appMenu.addItem(quit)
    appRoot.submenu = appMenu
    menu.addItem(appRoot)
    let editRoot = NSMenuItem(title: "Edit", action: nil, keyEquivalent: "")
    let edit = NSMenu(title: "Edit")
    let undo = NSMenuItem(title: "Undo", action: NSSelectorFromString("undo:"), keyEquivalent: "z")
    edit.addItem(undo)
    editRoot.submenu = edit
    menu.addItem(editRoot)
    app.mainMenu = menu
    let keys = [
      "hide", "hideOthers", "showAll", "quit", "edit", "undo", "redo", "cut", "copy", "paste",
      "pasteMatch", "delete", "selectAll", "speech", "startSpeaking", "stopSpeaking", "window",
      "minimize", "zoom", "fullScreen",
    ]
    for prefix in ["First", "Second"] {
      let copy = Dictionary(uniqueKeysWithValues: keys.map { ($0, "\(prefix)-\($0)") })
      let data = try! JSONSerialization.data(withJSONObject: copy)
      let json = String(data: data, encoding: .utf8)!
      precondition(
        json.withCString { dg_application_menu_labels_set(DG_SYSTEM_ABI_MAJOR, $0) } == 0)
      precondition(
        quit.title == "\(prefix)-quit" && editRoot.title == "\(prefix)-edit"
          && undo.title == "\(prefix)-undo")
      precondition(
        quit.action == NSSelectorFromString("terminate:") && quit.keyEquivalent == "q"
          && quit.target === target)
      precondition(undo.action == NSSelectorFromString("undo:") && undo.keyEquivalent == "z")
    }
    precondition("{}".withCString { dg_application_menu_labels_set(DG_SYSTEM_ABI_MAJOR, $0) } < 0)
    precondition(
      String(repeating: "x", count: 8193).withCString {
        dg_application_menu_labels_set(DG_SYSTEM_ABI_MAJOR, $0)
      } < 0)
  }

  @MainActor private static func verifyWorkerThread(_ app: NSApplication) {
    let completion = WorkerCompletion()
    DispatchQueue.global().async {
      precondition(dg_activation_policy_set(UInt32(DG_ACTIVATION_ACCESSORY)) == 0)
      precondition(dg_activation_policy_set(UInt32(DG_ACTIVATION_ACCESSORY)) == 0)
      let text = strdup("Worker fixture")!
      let p = UnsafePointer(text)
      var status = dg_status_item_state_v1()
      status.visible = 1
      status.icon = UInt32(DG_STATUS_ICON_ACTIVE)
      status.title = p
      status.tooltip = p
      status.open_label = p
      status.recordings_label = p
      status.quit_label = p
      status.pause_menu_label = p
      status.pause_15_label = p
      status.pause_30_label = p
      status.pause_60_label = p
      status.pause_indefinite_label = p
      status.primary_action_label = p
      precondition(dg_status_item_set(DG_STATUS_ITEM_ABI_MAJOR, &status, onAction, nil) == 0)
      free(text)
      precondition(dg_status_item_is_available() == 1)
      dg_status_item_stop()
      precondition(dg_status_item_is_available() == 0)
      precondition(dg_activation_policy_set(UInt32(DG_ACTIVATION_REGULAR)) == 0)
      precondition(dg_activation_policy_set(UInt32(DG_ACTIVATION_REGULAR)) == 0)
      completion.finish()
    }
    let deadline = Date().addingTimeInterval(5)
    while !completion.finished() && Date() < deadline {
      RunLoop.current.run(until: Date().addingTimeInterval(0.01))
    }
    precondition(completion.finished(), "worker main-thread bridge deadlocked")
    precondition(app.activationPolicy() == .regular)
  }

  @MainActor private final class SmokeWebWindow: NSWindow {
    @objc dynamic var webView: WKWebView?
  }

  @MainActor private final class SmokeWebView: WKWebView {
    override func removeFromSuperview() {
      // AppKit can reset firstResponder during removal, masking a late resignation.
      precondition(window?.firstResponder !== self, "release must resign the WebView before detaching it")
      super.removeFromSuperview()
    }
  }

  @MainActor private final class SmokeWindowDelegate: NSObject, NSWindowDelegate, WKScriptMessageHandler, WKNavigationDelegate, WKUIDelegate {
    var retainedCycleRef: AnyObject?
    @objc func handleLeftMouseUp(_ window: NSWindow) {
      retainedCycleRef = nil
    }
    func userContentController(_ userContentController: WKUserContentController, didReceive message: WKScriptMessage) {}
  }

  @MainActor private static func verifyWindowReleaseTeardown() {
    weak var weakWindow: SmokeWebWindow?
    weak var weakWebView: WKWebView?
    weak var weakDelegate: SmokeWindowDelegate?

    autoreleasepool {
      let window = SmokeWebWindow(contentRect: NSRect(x: 0, y: 0, width: 320, height: 240),
        styleMask: [.titled, .closable], backing: .buffered, defer: false)
      window.isReleasedWhenClosed = false
      let delegate = SmokeWindowDelegate()
      window.delegate = delegate

      let config = WKWebViewConfiguration()
      config.userContentController.add(delegate, name: "external")
      let webView = SmokeWebView(frame: NSRect(x: 0, y: 0, width: 320, height: 240), configuration: config)
      webView.navigationDelegate = delegate
      webView.uiDelegate = delegate
      window.contentView?.addSubview(webView)
      window.webView = webView

      weakWindow = window
      weakWebView = webView
      weakDelegate = delegate

      let rawWindow = Unmanaged.passUnretained(window).toOpaque()
      dg_main_window_attach(rawWindow)
      window.makeKeyAndOrderFront(nil)
      precondition(window.makeFirstResponder(webView) && window.firstResponder === webView)

      let closeButton = window.standardWindowButton(.closeButton)!
      delegate.retainedCycleRef = window
      closeButton.performClick(nil)
      precondition(delegate.retainedCycleRef == nil, "red-button hide must clear Wails mouse retain")
      precondition(!window.isVisible && window.firstResponder === webView,
        "hiding alone must preserve the retained page's responder")

      delegate.retainedCycleRef = window
      dg_main_window_prepare_release(rawWindow)
      precondition(delegate.retainedCycleRef == nil, "prepare_release must clear Wails mouse retain")
      precondition(window.webView == nil, "prepare_release must clear webView reference")
      precondition(webView.superview == nil, "prepare_release must detach WKWebView")
      window.close()
    }

    let releaseDeadline = Date().addingTimeInterval(2)
    while (weakWindow != nil || weakWebView != nil || weakDelegate != nil) && Date() < releaseDeadline {
      autoreleasepool { RunLoop.current.run(until: Date().addingTimeInterval(0.02)) }
    }
    precondition(weakWindow == nil && weakWebView == nil && weakDelegate == nil,
      "reclaimed window leaked delegate/WKWebView retain cycle")
    NSApp.unhide(nil)
  }
}
