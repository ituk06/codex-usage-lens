import Foundation
import Testing
import SwitcherCore
@testable import CodexAccountSwitcher

struct FiveHourStatusTests {
    let now = Date(timeIntervalSince1970: 1_800_000_000)

    @Test func weeklyOnlyHasNoFiveHourSummary() {
        let weekly = WeeklyUsage(remainingPercent: 77, resetsAt: now)
        #expect(FiveHourStatus(state: .loaded(weekly), now: now, renewed: false) == nil)
    }

    @Test func countdownAndDeadline() {
        let reset = now.addingTimeInterval(61)
        let usage = WeeklyUsage(remainingPercent: 70, resetsAt: now,
                                fiveHourRemainingPercent: 0, fiveHourResetsAt: reset)
        #expect(FiveHourStatus(state: .loaded(usage), now: now, renewed: false)
                == .current(percent: 0, reset: reset, minutes: 2, renewed: false, stale: false))
        #expect(FiveHourStatus(state: .loaded(usage), now: reset, renewed: true) == .pending)
        #expect(FiveHourStatus(state: .stale(usage, "offline"), now: reset.addingTimeInterval(60),
                               renewed: false) == .pending)
    }

    @Test func renewedAndStaleAreDistinct() {
        let reset = now.addingTimeInterval(18000)
        let usage = WeeklyUsage(remainingPercent: 20, resetsAt: now,
                                fiveHourRemainingPercent: 98, fiveHourResetsAt: reset)
        #expect(FiveHourStatus(state: .loaded(usage), now: now, renewed: true)
                == .current(percent: 98, reset: reset, minutes: 300, renewed: true, stale: false))
        #expect(FiveHourStatus(state: .stale(usage, "offline"), now: now, renewed: true)
                == .current(percent: 98, reset: reset, minutes: 300, renewed: true, stale: true))
    }
}
