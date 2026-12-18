import SwitcherCore
import Foundation
import Testing
@testable import CodexAccountSwitcher

@Test func cumulativeStatisticsIgnoreDuplicates() throws {
    let dir = FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString)
    defer { try? FileManager.default.removeItem(at: dir) }
    let folder = dir.appendingPathComponent("sessions")
    try FileManager.default.createDirectory(at: folder, withIntermediateDirectories: true)
    var lines = Data()
    func add(_ payload: [String:Any], type: String = "event_msg") throws {
        lines.append(try JSONSerialization.data(withJSONObject: [
            "timestamp":"2026-01-02T00:00:00.000Z","type":type,"payload":payload
        ]))
        lines.append(10)
    }
    try add(["creator_account_id":"sample"],type:"session_meta")
    try add(["type":"task_started"])
    for n in [10,10,40] {
        try add(["type":"token_count","info":["total_token_usage":["total_tokens":n,"cached_input_tokens":5]]])
    }
    try add(["type":"task_complete","duration_ms":62500])
    try lines.write(to:folder.appendingPathComponent("test.jsonl"))
    let stats = LocalStats.scan(root:dir)
    let totals = StatTotals(stats.events)
    #expect(stats.events.first?.owner == statsID("sample"))
    #expect(totals.tokens == 40)
    #expect(totals.cache == 5)
    #expect(totals.turns == 1)
    #expect(totals.duration == "0:01:02")
}

@Test func accountSwitchInsideOneConversation() throws {
    let now = Date()
    var log = AccountTimeline()
    log.record("first",at:now)
    log.record("first",at:now.addingTimeInterval(1))
    log.record("second",at:now.addingTimeInterval(2))
    log.record("",at:now.addingTimeInterval(3))
    let copy = try JSONDecoder().decode(AccountTimeline.self,from:JSONEncoder().encode(log))
    #expect(copy.changes.count == 3)
    #expect(copy.resolve(now.addingTimeInterval(-1),creator:"old") == "old")
    #expect(copy.resolve(now.addingTimeInterval(1),creator:"old") == "first")
    #expect(copy.resolve(now.addingTimeInterval(2.1),creator:"old") == "second")
    #expect(copy.resolve(now.addingTimeInterval(4),creator:"old") == "")
}

@Test func russianSystemLocaleAndLabels() {
    #expect(L10n.systemLanguage(for: "ru-RU") == .russian)
    #expect(L10n.systemLanguage(for: "ru_RU") == .russian)
    #expect(L10n.string("settings",language:.russian) == "Настройки")
    #expect(Set(L10n.allStrings(language:.russian).keys) == Set(L10n.allStrings(language:.english).keys))
}

@Test func englishDefaultPreservesExplicitChoice() throws {
    #expect(AppSettings.default.language == .english)
    for language in AppLanguage.allCases {
        var settings = AppSettings.default
        settings.language = language
        let data = try JSONEncoder().encode(settings)
        #expect(try JSONDecoder().decode(AppSettings.self,from:data).language == language)
    }
}
