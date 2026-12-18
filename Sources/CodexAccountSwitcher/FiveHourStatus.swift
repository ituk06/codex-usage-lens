import Foundation
import SwitcherCore

enum FiveHourStatus: Equatable {
    case pending
    case current(percent: Int, reset: Date, minutes: Int, renewed: Bool, stale: Bool)

    init?(state: UsageViewState, now: Date, renewed: Bool) {
        guard let usage = state.displayedUsage,
              let reset = usage.fiveHourResetsAt,
              let percent = usage.fiveHourRemainingPercent else { return nil }
        guard reset > now else {
            self = .pending
            return
        }
        let minutes = Int(ceil(reset.timeIntervalSince(now) / 60))
        self = .current(percent: percent, reset: reset, minutes: minutes,
                        renewed: renewed, stale: state.refreshError != nil)
    }
}
