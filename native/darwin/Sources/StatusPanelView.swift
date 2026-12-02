import Foundation
import SwiftUI

struct StatusPanelPlanPayload: Codable, Sendable, Equatable, Identifiable {
    var id: Int64
    var timeRange: String
    var title: String
    var status: String
    var active: Bool
    var badge: String
}

struct StatusPanelPayload: Codable, Sendable, Equatable {
    var logicalDay: String
    var dayBadge: String
    var pause15Short: String
    var pause30Short: String
    var pause60Short: String
    var pauseIndefiniteShort: String
    var quitShort: String

    var showSummary: Bool
    var focusCaption: String
    var focusValue: String
    var focusProgress: Double
    var focusFulfilled: Bool
    var showProgressBar: Bool
    var showDistraction: Bool
    var distractionCaption: String
    var distractionValue: String
    var distractionOver: Bool

    var planSectionTitle: String
    var planCountText: String
    var plans: [StatusPanelPlanPayload]
    var morePlansText: String
    var canTogglePlans: Bool
}

@MainActor
final class StatusPanelModel: ObservableObject {
    @Published var status: StatusSnapshot
    @Published var details: StatusPanelPayload?

    let onAction: (UInt32, Bool) -> Void
    let onTogglePlan: (StatusPanelPlanPayload) -> Void
    let onShowPlans: () -> Void

    init(
        status: StatusSnapshot,
        onAction: @escaping (UInt32, Bool) -> Void,
        onTogglePlan: @escaping (StatusPanelPlanPayload) -> Void,
        onShowPlans: @escaping () -> Void
    ) {
        self.status = status
        self.onAction = onAction
        self.onTogglePlan = onTogglePlan
        self.onShowPlans = onShowPlans
    }
}

struct StatusPanelView: View {
    static let width: CGFloat = 264
    static let cornerRadius: CGFloat = 18

    @ObservedObject var model: StatusPanelModel

    private var statusDotColor: Color {
        switch model.status.icon {
        case UInt32(DG_STATUS_ICON_ACTIVE): return .green
        case UInt32(DG_STATUS_ICON_PAUSED): return .orange
        case UInt32(DG_STATUS_ICON_WARNING): return .red
        case UInt32(DG_STATUS_ICON_BUSY): return .accentColor
        default: return .secondary
        }
    }

    var body: some View {
        VStack(alignment: .leading, spacing: 0) {
            headerSection

            if let details = model.details, details.showSummary {
                panelDivider
                summarySection(details)
            }

            if let details = model.details, !details.plans.isEmpty {
                panelDivider
                planSection(details)
            }

            panelDivider
            footerSection
        }
        .frame(width: Self.width)
        .fixedSize(horizontal: true, vertical: true)
        .overlay {
            RoundedRectangle(cornerRadius: Self.cornerRadius, style: .continuous)
                .strokeBorder(.primary.opacity(0.16), lineWidth: 0.5)
                .allowsHitTesting(false)
        }
    }

    private var panelDivider: some View {
        Divider()
            .opacity(0.6)
            .padding(.horizontal, 12)
    }

    private var headerSection: some View {
        VStack(alignment: .leading, spacing: 10) {
            HStack(alignment: .firstTextBaseline, spacing: 8) {
                HStack(alignment: .center, spacing: 7) {
                    Circle()
                        .fill(statusDotColor)
                        .frame(width: 8, height: 8)
                    Text(model.status.title)
                        .font(.system(size: 13, weight: .semibold))
                        .foregroundStyle(.primary)
                        .lineLimit(2)
                        .fixedSize(horizontal: false, vertical: true)
                }
                Spacer(minLength: 6)
                if let badge = model.details?.dayBadge, !badge.isEmpty {
                    Text(badge)
                        .font(.system(size: 11, weight: .medium))
                        .monospacedDigit()
                        .foregroundStyle(.secondary)
                        .fixedSize(horizontal: true, vertical: false)
                }
            }

            if model.status.pauseDurationsEnabled {
                HStack(spacing: 6) {
                    pausePill(
                        label: nonEmpty(model.details?.pause15Short, fallback: model.status.pause15Label),
                        action: UInt32(DG_STATUS_ITEM_PAUSE_15)
                    )
                    pausePill(
                        label: nonEmpty(model.details?.pause30Short, fallback: model.status.pause30Label),
                        action: UInt32(DG_STATUS_ITEM_PAUSE_30)
                    )
                    pausePill(
                        label: nonEmpty(model.details?.pause60Short, fallback: model.status.pause60Label),
                        action: UInt32(DG_STATUS_ITEM_PAUSE_60)
                    )
                    pausePill(
                        label: nonEmpty(model.details?.pauseIndefiniteShort, fallback: model.status.pauseIndefiniteLabel),
                        action: UInt32(DG_STATUS_ITEM_PAUSE_INDEFINITE)
                    )
                }
            } else {
                Button {
                    model.onAction(UInt32(DG_STATUS_ITEM_TOGGLE_PAUSE), false)
                } label: {
                    Text(model.status.primaryActionLabel)
                        .font(.system(size: 12, weight: .medium))
                        .frame(maxWidth: .infinity)
                        .padding(.vertical, 6)
                }
                .buttonStyle(PanelActionButtonStyle(prominent: model.status.primaryActionEnabled))
                .disabled(!model.status.primaryActionEnabled)
            }
        }
        .padding(.horizontal, 14)
        .padding(.vertical, 12)
    }

    private func pausePill(label: String, action: UInt32) -> some View {
        Button {
            model.onAction(action, false)
        } label: {
            Text(label)
                .font(.system(size: 11.5, weight: .medium))
                .lineLimit(1)
                .minimumScaleFactor(0.85)
                .fixedSize(horizontal: model.details != nil, vertical: false)
                .frame(maxWidth: .infinity)
                .padding(.vertical, 5)
                .padding(.horizontal, 4)
        }
        .buttonStyle(PanelActionButtonStyle(prominent: false))
    }

    private func summarySection(_ details: StatusPanelPayload) -> some View {
        let focus = HStack(alignment: .firstTextBaseline, spacing: 5) {
            Text(details.focusCaption)
                .font(.system(size: 11.5))
                .foregroundStyle(.secondary)
            Text(details.focusValue)
                .font(.system(size: 12, weight: .semibold))
                .monospacedDigit()
                .foregroundStyle(details.focusFulfilled ? .green : .primary)
        }
        let distraction = HStack(alignment: .firstTextBaseline, spacing: 4) {
            Text(details.distractionCaption)
                .font(.system(size: 11.5))
                .foregroundStyle(.secondary)
            Text(details.distractionValue)
                .font(.system(size: 12, weight: .semibold))
                .monospacedDigit()
                .foregroundStyle(details.distractionOver ? .orange : .primary)
        }

        return VStack(alignment: .leading, spacing: 7) {
            ViewThatFits(in: .horizontal) {
                HStack(alignment: .firstTextBaseline, spacing: 6) {
                    focus.fixedSize(horizontal: true, vertical: false)
                    Spacer(minLength: 8)
                    if details.showDistraction {
                        distraction.fixedSize(horizontal: true, vertical: false)
                    }
                }
                VStack(alignment: .leading, spacing: 4) {
                    focus
                    if details.showDistraction { distraction }
                }
            }

            if details.showProgressBar {
                GeometryReader { proxy in
                    let clamped = min(1, max(0, details.focusProgress))
                    ZStack(alignment: .leading) {
                        Capsule()
                            .fill(Color.primary.opacity(0.1))
                        Capsule()
                            .fill(details.focusFulfilled ? Color.green : Color.accentColor)
                            .frame(width: max(clamped > 0 ? 4 : 0, proxy.size.width * clamped))
                    }
                }
                .frame(height: 5)
            }
        }
        .padding(.horizontal, 14)
        .padding(.vertical, 10)
    }

    private func planSection(_ details: StatusPanelPayload) -> some View {
        VStack(alignment: .leading, spacing: 7) {
            HStack(alignment: .firstTextBaseline) {
                Text(details.planSectionTitle)
                    .font(.system(size: 11.5, weight: .medium))
                    .foregroundStyle(.secondary)
                Spacer()
                if !details.planCountText.isEmpty {
                    Text(details.planCountText)
                        .font(.system(size: 11.5, weight: .medium))
                        .monospacedDigit()
                        .foregroundStyle(.secondary)
                }
            }

            VStack(alignment: .leading, spacing: 5) {
                ForEach(details.plans) { item in
                    planRow(item, canToggle: details.canTogglePlans)
                }
            }

            if !details.morePlansText.isEmpty {
                Button {
                    model.onShowPlans()
                } label: {
                    HStack(spacing: 4) {
                        Text(details.morePlansText)
                            .font(.system(size: 11))
                            .lineLimit(1)
                        Image(systemName: "arrow.right")
                            .font(.system(size: 9.5, weight: .medium))
                    }
                    .foregroundStyle(.secondary)
                    .padding(.leading, 21)
                    .padding(.top, 1)
                }
                .buttonStyle(.plain)
            }
        }
        .padding(.horizontal, 14)
        .padding(.vertical, 10)
    }

    private func planRow(_ item: StatusPanelPlanPayload, canToggle: Bool) -> some View {
        let isDone = item.status == "done"
        let isSkipped = item.status == "skipped"
        let symbol: String = isDone ? "checkmark.circle.fill" : (isSkipped ? "minus.circle" : "circle")
        let symbolColor: Color = isDone ? .green : (item.active ? .accentColor : .secondary)

        return HStack(alignment: .center, spacing: 6) {
            Button {
                model.onTogglePlan(item)
            } label: {
                Image(systemName: symbol)
                    .font(.system(size: 13.5, weight: .medium))
                    .foregroundStyle(symbolColor)
                    .frame(width: 16, height: 16)
                    .contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            .disabled(!canToggle)
            .opacity(canToggle ? 1 : 0.5)

            Text(item.timeRange)
                .font(.system(size: 11))
                .monospacedDigit()
                .foregroundStyle(.secondary)
                .fixedSize(horizontal: true, vertical: false)

            Text(item.title)
                .font(.system(size: 12))
                .foregroundStyle(isDone || isSkipped ? .secondary : .primary)
                .strikethrough(isDone, color: .secondary)
                .lineLimit(1)
                .truncationMode(.tail)

            Spacer(minLength: 4)

            if !item.badge.isEmpty {
                Text(item.badge)
                    .font(.system(size: 10, weight: .medium))
                    .foregroundStyle(Color.accentColor)
                    .padding(.horizontal, 6)
                    .padding(.vertical, 1.5)
                    .background(Color.accentColor.opacity(0.14), in: Capsule())
                    .fixedSize(horizontal: true, vertical: false)
            }
        }
    }

    private var footerSection: some View {
        HStack(spacing: 6) {
            Button {
                model.onAction(UInt32(DG_STATUS_ITEM_OPEN), true)
            } label: {
                Text(model.status.openLabel)
                    .font(.system(size: 12, weight: .medium))
                    .lineLimit(1)
                    .frame(maxWidth: .infinity)
                    .padding(.vertical, 5.5)
                    .padding(.horizontal, 8)
            }
            .buttonStyle(PanelActionButtonStyle(prominent: false))

            Button {
                model.onAction(UInt32(DG_STATUS_ITEM_OPEN_RECORDINGS), true)
            } label: {
                Image(systemName: "folder")
                    .font(.system(size: 12.5, weight: .medium))
                    .frame(width: 30, height: 26)
            }
            .buttonStyle(PanelActionButtonStyle(prominent: false))
            .help(model.status.recordingsLabel)
            .accessibilityLabel(model.status.recordingsLabel)

            Button {
                model.onAction(UInt32(DG_STATUS_ITEM_QUIT), true)
            } label: {
                Text(nonEmpty(model.details?.quitShort, fallback: model.status.quitLabel))
                    .font(.system(size: 12, weight: .medium))
                    .lineLimit(1)
                    .padding(.vertical, 5.5)
                    .padding(.horizontal, 10)
            }
            .buttonStyle(PanelActionButtonStyle(prominent: false))
            .help(model.status.quitLabel)
        }
        .padding(.horizontal, 14)
        .padding(.vertical, 10)
    }

    private func nonEmpty(_ preferred: String?, fallback: String) -> String {
        guard let preferred, !preferred.isEmpty else { return fallback }
        return preferred
    }
}

private struct PanelActionButtonStyle: ButtonStyle {
    var prominent: Bool
    @State private var hovering = false

    func makeBody(configuration: Configuration) -> some View {
        configuration.label
            .foregroundStyle(prominent ? Color.white : Color.primary)
            .background(backgroundColor(pressed: configuration.isPressed), in: RoundedRectangle(cornerRadius: 6, style: .continuous))
            .overlay(
                RoundedRectangle(cornerRadius: 6, style: .continuous)
                    .strokeBorder(Color.primary.opacity(prominent ? 0.0 : 0.08), lineWidth: 0.5)
            )
            .onHover { hovering = $0 }
    }

    private func backgroundColor(pressed: Bool) -> Color {
        if prominent {
            return Color.accentColor.opacity(pressed ? 0.78 : (hovering ? 0.92 : 1.0))
        }
        if pressed {
            return Color.primary.opacity(0.14)
        }
        return Color.primary.opacity(hovering ? 0.10 : 0.05)
    }
}
