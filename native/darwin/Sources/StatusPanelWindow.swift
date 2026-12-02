@preconcurrency import AppKit
import SwiftUI

func statusPanelFrame(size: NSSize, iconLeft: CGFloat, menuBottom: CGFloat, visibleFrame: NSRect) -> NSRect {
    let x = max(visibleFrame.minX, min(iconLeft, visibleFrame.maxX - size.width))
    let top = min(menuBottom, visibleFrame.maxY) - 4
    return NSRect(x: x, y: top - size.height, width: size.width, height: size.height)
}

@MainActor
final class StatusPanelWindow: NSPanel {
    let content: StatusPanelContent

    init(model: StatusPanelModel) {
        content = StatusPanelContent(model: model)
        super.init(contentRect: .zero, styleMask: [.borderless, .nonactivatingPanel], backing: .buffered, defer: true)
        isOpaque = false
        backgroundColor = .clear
        hasShadow = true
        hidesOnDeactivate = false
        canHide = false
        level = .popUpMenu
        collectionBehavior = [.moveToActiveSpace, .fullScreenAuxiliary]
        contentViewController = content
    }

    override var canBecomeKey: Bool { true }
    override var canBecomeMain: Bool { false }
}

@MainActor
final class StatusPanelContent: NSViewController {
    private let hosting: NSHostingController<StatusPanelView>
    var onResize: ((NSSize) -> Void)?

    init(model: StatusPanelModel) {
        hosting = NSHostingController(rootView: StatusPanelView(model: model))
        hosting.sizingOptions = [.preferredContentSize]
        super.init(nibName: nil, bundle: nil)
    }

    required init?(coder: NSCoder) { nil }

    override func loadView() {
        let surface = NSVisualEffectView()
        surface.material = .popover
        surface.blendingMode = .behindWindow
        surface.state = .active
        surface.wantsLayer = true
        surface.layer?.cornerRadius = StatusPanelView.cornerRadius
        surface.layer?.cornerCurve = .continuous
        surface.layer?.masksToBounds = true
        view = surface

        addChild(hosting)
        let content = hosting.view
        content.frame = surface.bounds
        content.autoresizingMask = [.width, .height]
        surface.addSubview(content)
    }

    func fittingSize() -> NSSize {
        hosting.sizeThatFits(in: NSSize(width: StatusPanelView.width, height: .greatestFiniteMagnitude))
    }

    override func preferredContentSizeDidChange(for viewController: NSViewController) {
        super.preferredContentSizeDidChange(for: viewController)
        onResize?(viewController.preferredContentSize)
    }
}
