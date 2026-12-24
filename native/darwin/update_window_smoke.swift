import AppKit
import Foundation
import SwiftUI

@MainActor private var actions: [UInt32] = []

private func onAction(_ action: UInt32, _ data: UnsafeMutableRawPointer?) {
  MainActor.assumeIsolated { actions.append(action) }
}

private func require(_ condition: Bool, _ message: String) {
  guard !condition else { return }
  FileHandle.standardError.write(Data("update window fixture failed: \(message)\n".utf8))
  exit(1)
}

private func labels() -> [String: String] {
  guard let path = ProcessInfo.processInfo.environment["DAYGO_UPDATE_WINDOW_LABELS"],
    let data = FileManager.default.contents(atPath: path),
    let bundle = try? JSONSerialization.jsonObject(with: data) as? [String: Any],
    let native = bundle["native"] as? [String: Any], let window = native["updateWindow"] as? [String: String]
  else { return [:] }
  return window
}

@main
struct UpdateWindowSmoke {
  @MainActor static func show(_ state: [String: Any], as presentation: Int = Int(DG_UPDATE_WINDOW_KEEP)) -> Int32 {
    var content: [String: Any] = [
      "windowTitle": "Fixture", "badge": "none", "title": "Fixture title", "fromVersion": "", "toVersion": "",
      "message": "", "detail": "", "link": "", "showsProgress": false, "progress": 0, "progressText": "",
      "option": "", "optionOn": false, "primary": "", "secondary": "", "tertiary": "", "closable": true,
    ]
    content.merge(state) { $1 }
    let data = try! JSONSerialization.data(withJSONObject: content)
    let status = String(decoding: data, as: UTF8.self).withCString {
      dg_update_window_show(UInt32(DG_UPDATE_WINDOW_ABI_MAJOR), $0, UInt32(presentation), onAction, nil)
    }
    settle()
    return status
  }

  @MainActor static func settle(_ seconds: TimeInterval = 0.15) {
    RunLoop.main.run(until: Date().addingTimeInterval(seconds))
  }

  /// The view draws itself here, without the window server: the corners that the
  /// system rounds on screen, and the shadow, are missing from these images.
  @MainActor static func snapshot(_ name: String) {
    guard let directory = ProcessInfo.processInfo.environment["DAYGO_UPDATE_WINDOW_SNAPSHOTS"],
      let view = updateWindowForSmoke()?.contentView?.superview,
      let image = view.bitmapImageRepForCachingDisplay(in: view.bounds)
    else { return }
    view.cacheDisplay(in: view.bounds, to: image)
    try? FileManager.default.createDirectory(atPath: directory, withIntermediateDirectories: true)
    let url = URL(fileURLWithPath: directory).appendingPathComponent("\(name).png")
    try! image.representation(using: .png, properties: [:])!.write(to: url)
  }

  @MainActor static func main() {
    let app = NSApplication.shared
    app.setActivationPolicy(.accessory)
    if let path = ProcessInfo.processInfo.environment["DAYGO_UPDATE_WINDOW_ICON"], let icon = NSImage(contentsOfFile: path) {
      app.applicationIconImage = icon
    }
    let copy = labels()
    func text(_ key: String) -> String { copy[key] ?? "Fixture \(key)" }

    require("{}".withCString { dg_update_window_show(1, $0, 0, onAction, nil) } != 0, "incomplete content must be refused")
    require(dg_update_window_set_theme(1, 3) != 0, "an unknown theme must be refused")
    require(updateWindowForSmoke() == nil, "refused content must not open a window")

    let states: [(String, [String: Any])] = [
      ("1-permission", ["title": text("permissionTitle"), "message": text("permissionBody"),
        "primary": text("permissionAllow"), "secondary": text("permissionDeny"), "closable": false]),
      ("2-checking", ["title": text("checkingTitle"), "showsProgress": true, "progress": -1, "secondary": text("cancel")]),
      ("3-found", ["title": text("availableTitle"), "fromVersion": "1.0.2", "toVersion": "1.1.0",
        "message": text("availableBody"), "link": text("releaseNotes"), "option": text("autoDownload"), "optionOn": true,
        "primary": text("download"), "secondary": text("later"), "tertiary": text("skip")]),
      ("4-downloading", ["title": text("downloadingTitle"), "showsProgress": true, "progress": 0.42,
        "progressText": "12.4 MB / 29.6 MB", "secondary": text("cancel"), "closable": false]),
      ("5-extracting", ["title": text("extractingTitle"), "showsProgress": true, "progress": 0.8, "closable": false]),
      ("6-ready", ["title": text("readyTitle"), "message": text("readyBody"), "badge": "success",
        "primary": text("installRelaunch"), "secondary": text("installOnQuit")]),
      ("7-waiting", ["title": text("readyTitle"), "fromVersion": "1.0.2", "toVersion": "1.1.0", "message": text("downloadedBody"),
        "link": text("releaseNotes"), "option": text("autoDownload"), "primary": text("installRelaunch"),
        "secondary": text("installOnQuit"), "tertiary": text("skip")]),
      ("8-current", ["title": text("upToDateTitle"), "message": "Daygo 1.1.0", "badge": "success", "primary": text("close")]),
      ("9-error", ["title": text("errorTitle"), "message": text("errorBody"), "detail": "Fixture cause of the failure.",
        "badge": "warning", "primary": text("close")]),
      ("10-save-failed", ["title": text("errorTitle"), "message": text("saveFailedBody"), "badge": "warning", "primary": text("close")]),
    ]
    for (theme, name) in [(DG_UPDATE_WINDOW_THEME_LIGHT, "light"), (DG_UPDATE_WINDOW_THEME_DARK, "dark")] {
      require(dg_update_window_set_theme(1, UInt32(theme)) == 0, "a known theme must be accepted")
      var top: CGFloat?
      for (state, content) in states {
        require(show(content) == 0, "\(state) must be accepted")
        guard let window = updateWindowForSmoke(), let view = window.contentView else { require(false, "\(state) needs a window"); return }
        require(window.effectiveAppearance.bestMatch(from: [.aqua, .darkAqua]) == (name == "dark" ? .darkAqua : .aqua), "\(state) must follow the theme")
        require(abs(view.frame.height - view.fittingSize.height) < 1, "\(state) must fit its content")
        require(window.contentLayoutRect.width == UpdateWindowView.width, "\(state) must keep its width")
        require(top == nil || abs(window.frame.maxY - top!) < 1, "\(state) must keep the top edge in place")
        require(window.standardWindowButton(.closeButton)?.isEnabled == (content["closable"] as? Bool ?? true), "\(state) close button")
        top = window.frame.maxY
        snapshot("\(name)-\(state)")
      }
      dg_update_window_close()
      require(updateWindowForSmoke() == nil, "closing must release the window")
    }

    // One press answers once; links and the option never do.
    require(show(states[2].1) == 0, "the update must be shown")
    actions = []
    let model = updateWindowModelForSmoke()!
    model.openLink()
    model.setOption(false)
    model.choose(UInt32(DG_UPDATE_WINDOW_PRIMARY))
    model.choose(UInt32(DG_UPDATE_WINDOW_SECONDARY))
    updateWindowForSmoke()!.performClose(nil)
    require(actions == [UInt32(DG_UPDATE_WINDOW_LINK), UInt32(DG_UPDATE_WINDOW_OPTION_OFF), UInt32(DG_UPDATE_WINDOW_PRIMARY)],
      "a second press must wait for the next state")
    require(updateWindowForSmoke()?.isVisible == true, "the driver, not the window, decides when it closes")
    require(show(states[7].1) == 0 && !model.pending, "the next state must accept a press")
    updateWindowForSmoke()!.performClose(nil)
    require(actions.last == UInt32(DG_UPDATE_WINDOW_CLOSE), "the close button must reach the driver")
    dg_update_window_close()
    print("Update window: anonymous states, actions and themes passed")
  }
}
