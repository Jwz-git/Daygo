@preconcurrency import AppKit
import Foundation
import SwiftUI

/// The callback and its user data, only ever handed back on the main thread.
private struct UpdateWindowHandles: @unchecked Sendable {
    var callback: dg_update_window_action_callback_v1?
    var data: UnsafeMutableRawPointer?
}

@MainActor
final class UpdateWindow: NSWindow {
    override var canBecomeKey: Bool { true }
    // The resident lifecycle looks for the app's main window; this is never it.
    override var canBecomeMain: Bool { false }
}

@MainActor
private final class UpdateWindowController: NSObject, NSWindowDelegate {
    let window: UpdateWindow
    let model: UpdateWindowModel
    private let hosting: NSHostingController<UpdateWindowView>
    private var sizeObservation: NSKeyValueObservation?
    var handles: UpdateWindowHandles

    init(content: UpdateWindowContent, handles: UpdateWindowHandles) {
        self.handles = handles
        var bridge: ((UInt32) -> Void)?
        model = UpdateWindowModel(content: content) { bridge?($0) }
        hosting = NSHostingController(rootView: UpdateWindowView(model: model))
        hosting.sizingOptions = [.preferredContentSize]
        window = UpdateWindow(
            contentRect: NSRect(x: 0, y: 0, width: UpdateWindowView.width, height: 200),
            styleMask: [.titled, .closable, .miniaturizable, .fullSizeContentView], backing: .buffered, defer: true)
        super.init()
        bridge = { [weak self] action in
            guard let self else { return }
            self.handles.callback?(action, self.handles.data)
        }
        window.isReleasedWhenClosed = false
        window.titlebarAppearsTransparent = true
        window.titleVisibility = .hidden
        window.isMovableByWindowBackground = true
        window.collectionBehavior = [.moveToActiveSpace, .fullScreenAuxiliary]
        window.standardWindowButton(.zoomButton)?.isHidden = true
        window.delegate = self
        window.contentView = hosting.view
        apply(content)
        window.setContentSize(fittingSize())
        window.center()
        sizeObservation = hosting.observe(\.preferredContentSize) { [weak self] _, _ in
            MainActor.assumeIsolated { self?.resize() }
        }
    }

    func apply(_ content: UpdateWindowContent) {
        model.apply(content)
        // Hidden on screen, but still read by VoiceOver and shown in the Dock.
        window.title = content.windowTitle
        window.standardWindowButton(.closeButton)?.isEnabled = content.closable
    }

    func present(_ presentation: UInt32) {
        switch presentation {
        case UInt32(DG_UPDATE_WINDOW_FOCUS):
            if !NSApp.isActive { NSApp.activate(ignoringOtherApps: true) }
            if window.isMiniaturized { window.deminiaturize(nil) }
            window.makeKeyAndOrderFront(nil)
        case UInt32(DG_UPDATE_WINDOW_BACKGROUND):
            if NSApp.isActive, NSApp.keyWindow != nil { window.orderBack(nil) } else { window.orderFront(nil) }
        default:
            if !window.isVisible, !window.isMiniaturized { window.orderFront(nil) }
        }
    }

    private func fittingSize() -> NSSize {
        hosting.sizeThatFits(in: NSSize(width: UpdateWindowView.width, height: .greatestFiniteMagnitude))
    }

    /// Follows the content's height while the top edge stays where it is.
    private func resize() {
        let size = fittingSize()
        guard size.height > 0 else { return }
        var frame = window.frameRect(forContentRect: NSRect(origin: .zero, size: size))
        guard frame.size != window.frame.size else { return }
        frame.origin = NSPoint(x: window.frame.minX, y: window.frame.maxY - frame.height)
        window.setFrame(frame, display: true)
    }

    func windowShouldClose(_ sender: NSWindow) -> Bool {
        // The driver answers Sparkle first and then closes the window itself.
        if model.content.closable { model.choose(UInt32(DG_UPDATE_WINDOW_CLOSE)) }
        return false
    }

    func teardown() {
        sizeObservation = nil
        window.delegate = nil
        window.orderOut(nil)
    }
}

@MainActor private var updateWindow: UpdateWindowController?
@MainActor private var updateWindowAppearance: NSAppearance?

/// The update driver runs on the main thread; anything else is queued rather
/// than waited for, as in StatusItemABI.swift.
private func onMain(_ body: @escaping @Sendable @MainActor () -> Void) {
    if Thread.isMainThread {
        MainActor.assumeIsolated { body() }
    } else {
        DispatchQueue.main.async { MainActor.assumeIsolated { body() } }
    }
}

@_cdecl("dg_update_window_show")
func dg_update_window_show(
    _ requested: UInt32, _ raw: UnsafePointer<CChar>?, _ presentation: UInt32,
    _ callback: dg_update_window_action_callback_v1?, _ data: UnsafeMutableRawPointer?
) -> Int32 {
    guard requested == DG_UPDATE_WINDOW_ABI_MAJOR, presentation <= UInt32(DG_UPDATE_WINDOW_BACKGROUND), let raw else { return -1 }
    let maxBytes = 32768
    let length = strnlen(raw, maxBytes + 1)
    guard length > 0, length <= maxBytes,
        let content = try? JSONDecoder().decode(UpdateWindowContent.self, from: Data(bytes: raw, count: length)),
        !content.title.isEmpty, !content.windowTitle.isEmpty
    else { return -1 }
    let handles = UpdateWindowHandles(callback: callback, data: data)
    onMain {
        if let updateWindow {
            updateWindow.handles = handles
            updateWindow.apply(content)
        } else {
            updateWindow = UpdateWindowController(content: content, handles: handles)
            updateWindow?.window.appearance = updateWindowAppearance
        }
        updateWindow?.present(presentation)
    }
    return 0
}

@_cdecl("dg_update_window_set_theme")
func dg_update_window_set_theme(_ requested: UInt32, _ theme: UInt32) -> Int32 {
    guard requested == DG_UPDATE_WINDOW_ABI_MAJOR, theme <= UInt32(DG_UPDATE_WINDOW_THEME_DARK) else { return -1 }
    onMain {
        switch theme {
        case UInt32(DG_UPDATE_WINDOW_THEME_LIGHT): updateWindowAppearance = NSAppearance(named: .aqua)
        case UInt32(DG_UPDATE_WINDOW_THEME_DARK): updateWindowAppearance = NSAppearance(named: .darkAqua)
        default: updateWindowAppearance = nil
        }
        updateWindow?.window.appearance = updateWindowAppearance
    }
    return 0
}

@_cdecl("dg_update_window_close")
func dg_update_window_close() {
    onMain {
        updateWindow?.teardown()
        updateWindow = nil
    }
}

#if DAYGO_NATIVE_TESTS
@MainActor func updateWindowForSmoke() -> UpdateWindow? { updateWindow?.window }
@MainActor func updateWindowModelForSmoke() -> UpdateWindowModel? { updateWindow?.model }
#endif
