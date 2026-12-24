import AppKit
import SwiftUI

/// Everything the window draws. An empty string leaves its element out.
struct UpdateWindowContent: Codable, Sendable, Equatable {
    enum Badge: String, Codable, Sendable {
        case none, success, warning
    }

    var windowTitle: String
    var badge: Badge
    var title: String
    var fromVersion: String
    var toVersion: String
    var message: String
    var detail: String
    var link: String
    var showsProgress: Bool
    /// A negative value means the remaining work is unknown.
    var progress: Double
    var progressText: String
    var option: String
    var optionOn: Bool
    var primary: String
    var secondary: String
    var tertiary: String
    var closable: Bool
}

@MainActor
final class UpdateWindowModel: ObservableObject {
    @Published private(set) var content: UpdateWindowContent
    /// Set once a button is pressed and until the next content arrives, so a
    /// second click cannot land on whatever replaces that button.
    @Published private(set) var pending = false
    @Published var optionOn: Bool

    private let onAction: (UInt32) -> Void

    init(content: UpdateWindowContent, onAction: @escaping (UInt32) -> Void) {
        self.content = content
        optionOn = content.optionOn
        self.onAction = onAction
    }

    func apply(_ next: UpdateWindowContent) {
        content = next
        optionOn = next.optionOn
        pending = false
    }

    func choose(_ action: UInt32) {
        guard !pending else { return }
        pending = true
        onAction(action)
    }

    func openLink() { onAction(UInt32(DG_UPDATE_WINDOW_LINK)) }

    func setOption(_ on: Bool) {
        optionOn = on
        onAction(UInt32(on ? DG_UPDATE_WINDOW_OPTION_ON : DG_UPDATE_WINDOW_OPTION_OFF))
    }
}

/// The colours of the main window's light and dark palettes
/// (frontend/src/styles/tokens.light.css and tokens.dark.css).
private struct UpdatePalette {
    let dark: Bool

    var text: Color { dark ? rgb(0xf5f5f7) : rgb(0x2c2a2e) }
    var textSecondary: Color { dark ? rgb(0xd6d5de) : rgb(0x5c5961) }
    var textMuted: Color { dark ? rgb(0x9d9ca8) : rgb(0x726e77) }
    var accent: Color { rgb(0xf3854b) }
    var accentText: Color { dark ? rgb(0xff9466) : rgb(0xc85822) }
    var accentWash: Color { rgb(0xf3854b).opacity(dark ? 0.18 : 0.14) }
    var primaryFill: Color { rgb(0xd45f28) }
    var primaryHover: Color { rgb(0xc2501d) }
    var controlFill: Color { .white.opacity(dark ? 0.1 : 0.84) }
    var controlHover: Color { .white.opacity(dark ? 0.16 : 1) }
    var controlBorder: Color { dark ? .white.opacity(0.12) : rgb(0x413a46).opacity(0.16) }
    var track: Color { dark ? .white.opacity(0.1) : rgb(0x463024).opacity(0.1) }
    var success: Color { dark ? rgb(0x4cc38a) : rgb(0x2f7d57) }
    var warning: Color { rgb(0xd9432f) }
    var badgeRing: Color { dark ? rgb(0x31334a) : rgb(0xfdeee6) }

    @ViewBuilder var background: some View {
        if dark {
            LinearGradient(
                stops: [
                    .init(color: rgb(0x303c5b), location: 0.1),
                    .init(color: rgb(0x313348), location: 0.55),
                    .init(color: rgb(0x3b294b), location: 1),
                ],
                startPoint: .bottomLeading, endPoint: .topTrailing)
        } else {
            LinearGradient(
                stops: [
                    .init(color: rgb(0xffeedd), location: 0),
                    .init(color: rgb(0xffece7), location: 0.5),
                    .init(color: rgb(0xe6effb), location: 1),
                ],
                startPoint: .bottomLeading, endPoint: .topTrailing)
        }
    }
}

private func rgb(_ hex: UInt32) -> Color {
    Color(
        .sRGB, red: Double((hex >> 16) & 0xff) / 255, green: Double((hex >> 8) & 0xff) / 255,
        blue: Double(hex & 0xff) / 255)
}

struct UpdateWindowView: View {
    static let width: CGFloat = 420

    @ObservedObject var model: UpdateWindowModel
    @Environment(\.colorScheme) private var colorScheme

    private var palette: UpdatePalette { UpdatePalette(dark: colorScheme == .dark) }

    var body: some View {
        let content = model.content
        VStack(alignment: .leading, spacing: 0) {
            HStack(alignment: .top, spacing: 16) {
                icon(content.badge)
                VStack(alignment: .leading, spacing: 8) {
                    Text(content.title)
                        .font(.system(size: 16, weight: .semibold))
                        .foregroundStyle(palette.text)
                        .accessibilityAddTraits(.isHeader)
                    if !content.toVersion.isEmpty { versions(content) }
                    if !content.message.isEmpty {
                        Text(content.message)
                            .font(.system(size: 12.5))
                            .foregroundStyle(palette.textSecondary)
                    }
                    if !content.detail.isEmpty {
                        Text(content.detail)
                            .font(.system(size: 11.5))
                            .foregroundStyle(palette.textMuted)
                            .textSelection(.enabled)
                    }
                    if content.showsProgress { progress(content) }
                    if !content.link.isEmpty { link(content.link) }
                }
                .fixedSize(horizontal: false, vertical: true)
                .frame(maxWidth: .infinity, alignment: .leading)
            }

            if !content.option.isEmpty {
                Toggle(isOn: Binding(get: { model.optionOn }, set: { model.setOption($0) })) {
                    Text(content.option)
                        .font(.system(size: 12))
                        .foregroundStyle(palette.textSecondary)
                        .fixedSize(horizontal: false, vertical: true)
                }
                .toggleStyle(.checkbox)
                .tint(palette.accent)
                .disabled(model.pending)
                .padding(.top, 16)
                .padding(.leading, 72)
            }

            if !(content.primary.isEmpty && content.secondary.isEmpty && content.tertiary.isEmpty) {
                buttons(content).padding(.top, 20)
            }
        }
        .padding(.horizontal, 22)
        // On top of the title bar's safe area.
        .padding(.top, 10)
        .padding(.bottom, 20)
        .frame(width: Self.width, alignment: .leading)
        .fixedSize(horizontal: true, vertical: true)
        .background { palette.background.ignoresSafeArea() }
    }

    private func icon(_ badge: UpdateWindowContent.Badge) -> some View {
        Image(nsImage: NSApp.applicationIconImage)
            .resizable()
            .interpolation(.high)
            .frame(width: 56, height: 56)
            .overlay(alignment: .bottomTrailing) {
                if badge != .none {
                    Image(systemName: badge == .success ? "checkmark" : "exclamationmark")
                        .font(.system(size: 10, weight: .bold))
                        .foregroundStyle(.white)
                        .frame(width: 20, height: 20)
                        .background(badge == .success ? palette.success : palette.warning, in: Circle())
                        .overlay(Circle().strokeBorder(palette.badgeRing, lineWidth: 2))
                        .offset(x: 3, y: 3)
                }
            }
            .accessibilityHidden(true)
    }

    private func versions(_ content: UpdateWindowContent) -> some View {
        HStack(spacing: 7) {
            if !content.fromVersion.isEmpty {
                Text(content.fromVersion)
                    .foregroundStyle(palette.textMuted)
                Image(systemName: "arrow.right")
                    .font(.system(size: 9.5, weight: .semibold))
                    .foregroundStyle(palette.textMuted)
            }
            Text(content.toVersion)
                .fontWeight(.semibold)
                .foregroundStyle(palette.accentText)
                .padding(.horizontal, 8)
                .padding(.vertical, 2.5)
                .background(palette.accentWash, in: Capsule())
        }
        .font(.system(size: 12, weight: .medium))
        .monospacedDigit()
        .lineLimit(1)
        .accessibilityElement(children: .combine)
    }

    private func progress(_ content: UpdateWindowContent) -> some View {
        VStack(alignment: .leading, spacing: 6) {
            UpdateProgressBar(value: content.progress, fill: palette.accent, track: palette.track)
                .frame(height: 6)
                .accessibilityElement()
                .accessibilityLabel(content.title)
                .accessibilityValue(content.progress < 0 ? "" : content.progress.formatted(.percent.precision(.fractionLength(0))))
            if !content.progressText.isEmpty {
                Text(content.progressText)
                    .font(.system(size: 11.5))
                    .monospacedDigit()
                    .foregroundStyle(palette.textMuted)
            }
        }
        .padding(.top, 4)
    }

    private func link(_ label: String) -> some View {
        Button { model.openLink() } label: {
            HStack(spacing: 4) {
                Text(label)
                Image(systemName: "arrow.up.right").font(.system(size: 9, weight: .semibold))
            }
            .font(.system(size: 12, weight: .medium))
            .foregroundStyle(palette.accentText)
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
    }

    private func buttons(_ content: UpdateWindowContent) -> some View {
        // Three long labels (German, French) do not fit side by side. They stack
        // rather than truncate.
        ViewThatFits(in: .horizontal) {
            HStack(spacing: 8) {
                tertiary(content.tertiary, stacked: false)
                Spacer(minLength: 8)
                secondary(content.secondary, stacked: false)
                primary(content.primary, stacked: false)
            }
            VStack(spacing: 8) {
                primary(content.primary, stacked: true)
                secondary(content.secondary, stacked: true)
                tertiary(content.tertiary, stacked: true)
            }
        }
        .disabled(model.pending)
    }

    @ViewBuilder private func primary(_ label: String, stacked: Bool) -> some View {
        if !label.isEmpty {
            Button { model.choose(UInt32(DG_UPDATE_WINDOW_PRIMARY)) } label: { buttonLabel(label, stacked: stacked) }
                .buttonStyle(UpdateButtonStyle(palette: palette, prominent: true))
                .keyboardShortcut(.defaultAction)
        }
    }

    @ViewBuilder private func secondary(_ label: String, stacked: Bool) -> some View {
        if !label.isEmpty {
            Button { model.choose(UInt32(DG_UPDATE_WINDOW_SECONDARY)) } label: { buttonLabel(label, stacked: stacked) }
                .buttonStyle(UpdateButtonStyle(palette: palette, prominent: false))
                .keyboardShortcut(.cancelAction)
        }
    }

    @ViewBuilder private func tertiary(_ label: String, stacked: Bool) -> some View {
        if !label.isEmpty {
            Button { model.choose(UInt32(DG_UPDATE_WINDOW_TERTIARY)) } label: {
                Text(label)
                    .font(.system(size: 12.5))
                    .foregroundStyle(palette.textMuted)
                    .fixedSize()
                    .padding(.vertical, 6)
                    .frame(maxWidth: stacked ? .infinity : nil)
                    .contentShape(Rectangle())
            }
            .buttonStyle(.plain)
        }
    }

    private func buttonLabel(_ label: String, stacked: Bool) -> some View {
        Text(label)
            .fixedSize()
            .padding(.horizontal, 14)
            .frame(maxWidth: stacked ? .infinity : nil)
            .frame(height: 30)
    }
}

private struct UpdateButtonStyle: ButtonStyle {
    let palette: UpdatePalette
    let prominent: Bool
    @State private var hovering = false
    @Environment(\.isEnabled) private var enabled

    func makeBody(configuration: Configuration) -> some View {
        let active = hovering || configuration.isPressed
        let shape = RoundedRectangle(cornerRadius: 8, style: .continuous)
        configuration.label
            .font(.system(size: 12.5, weight: .medium))
            .foregroundStyle(prominent ? Color.white : palette.text)
            .background(
                prominent
                    ? (active ? palette.primaryHover : palette.primaryFill)
                    : (active ? palette.controlHover : palette.controlFill), in: shape)
            .overlay(shape.strokeBorder(prominent ? .white.opacity(0.14) : palette.controlBorder, lineWidth: 0.5))
            .contentShape(shape)
            .opacity(enabled ? (configuration.isPressed ? 0.86 : 1) : 0.5)
            .onHover { hovering = $0 }
    }
}

private struct UpdateProgressBar: View {
    let value: Double
    let fill: Color
    let track: Color
    @Environment(\.accessibilityReduceMotion) private var reduceMotion

    var body: some View {
        GeometryReader { proxy in
            let width = proxy.size.width
            ZStack(alignment: .leading) {
                Capsule().fill(track)
                if value >= 0 {
                    Capsule()
                        .fill(fill)
                        .frame(width: max(value > 0 ? 6 : 0, width * min(1, value)))
                        .animation(reduceMotion ? nil : .easeOut(duration: 0.2), value: value)
                } else if reduceMotion {
                    Capsule().fill(fill.opacity(0.45))
                } else {
                    TimelineView(.animation) { context in
                        let phase = context.date.timeIntervalSinceReferenceDate.truncatingRemainder(dividingBy: 1.5) / 1.5
                        let segment = width * 0.32
                        Capsule()
                            .fill(fill)
                            .frame(width: segment)
                            .offset(x: -segment + (width + segment) * phase)
                    }
                }
            }
            .clipShape(Capsule())
        }
        // The value animates inside the bar. Without its own geometry the fill
        // would also drift when the window changes height.
        .geometryGroup()
    }
}
