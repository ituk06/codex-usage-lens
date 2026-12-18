import Foundation

struct StatEvent: Sendable, Encodable {
    let date: Date, file: String, owner: String, model: String, project: String
    var tokens = 0, input = 0, cache = 0, output = 0, reasoning = 0, turns = 0
    var seconds = 0.0
}

struct LocalStats: Sendable {
    var events = [StatEvent]()
    var skipped = 0

    static func scan(timeline: AccountTimeline = AccountTimeline(), root: URL = FileManager.default.homeDirectoryForCurrentUser.appendingPathComponent(".codex")) -> Self {
        var result = Self()
        let fm = FileManager.default
        let iso = ISO8601DateFormatter()
        iso.formatOptions = [.withInternetDateTime, .withFractionalSeconds]
        let plain = ISO8601DateFormatter()
        for folder in ["sessions", "archived_sessions"] {
            let dir = root.appendingPathComponent(folder)
            guard fm.fileExists(atPath: dir.path),
                  let files = fm.enumerator(at: dir, includingPropertiesForKeys: nil) else { continue }
            for case let url as URL in files where url.pathExtension == "jsonl" {
                if Task.isCancelled { return result }
                autoreleasepool {
                    guard let data = try? Data(contentsOf: url, options: .mappedIfSafe) else {
                        result.skipped += 1
                        return
                    }
                    var owner = "", model = "—", project = "—", previous = [String:Int]()
                    var start = 0
                    let file = url.lastPathComponent
                    while start < data.count {
                        let end = data[start...].firstIndex(of: 10) ?? data.count
                        defer { start = end + 1 }
                        let head = String(decoding: data[start..<min(end,start+200)], as: UTF8.self)
                        guard ["session_meta","turn_context","token_count","task_complete","task_started"].contains(where: head.contains) else { continue }
                        guard let row = try? JSONSerialization.jsonObject(with: data[start..<end]) as? [String:Any],
                              let p = row["payload"] as? [String:Any],
                              let stamp = row["timestamp"] as? String,
                              let date = iso.date(from: stamp) ?? plain.date(from: stamp) else {
                            result.skipped += 1
                            continue
                        }
                        let kind = row["type"] as? String
                        if kind == "session_meta" {
                            owner = statsID(p["creator_account_id"] as? String)
                        }
                        if kind == "turn_context" || kind == "session_meta" {
                            if let cwd = p["cwd"] as? String { project = URL(fileURLWithPath: cwd).lastPathComponent }
                            model = p["model"] as? String ?? model
                            continue
                        }
                        guard kind == "event_msg" else { continue }
                        var event = StatEvent(date: date, file: file, owner: timeline.resolve(date,creator:owner), model: model, project: project)
                        switch p["type"] as? String {
                        case "task_started": event.turns = 1
                        case "task_complete":
                            guard let ms = p["duration_ms"] as? Int, ms > 0 else { continue }
                            event.seconds = Double(ms) / 1000
                        case "token_count":
                            guard let info = p["info"] as? [String:Any],
                                  let usage = info["total_token_usage"] as? [String:Int],
                                  let total = usage["total_tokens"] else { continue }
                            if total < previous["total_tokens",default:0] { previous = [:] }
                            func delta(_ key: String) -> Int { max(0,(usage[key] ?? 0) - (previous[key] ?? 0)) }
                            event.tokens = delta("total_tokens")
                            event.input = delta("input_tokens")
                            event.cache = delta("cached_input_tokens")
                            event.output = delta("output_tokens")
                            event.reasoning = delta("reasoning_output_tokens")
                            previous = usage
                            guard event.tokens > 0 else { continue }
                        default: continue
                        }
                        result.events.append(event)
                    }
                }
            }
        }
        return result
    }
}

struct StatTotals {
    var tokens = 0, input = 0, cache = 0, output = 0, reasoning = 0, turns = 0
    var files = Set<String>()
    var seconds = 0.0
    init(_ events: [StatEvent]) {
        for e in events {
            tokens += e.tokens
            input += e.input
            cache += e.cache
            output += e.output
            reasoning += e.reasoning
            turns += e.turns
            files.insert(e.file)
            seconds += e.seconds
        }
    }
    var duration: String {
        String(format: "%d:%02d:%02d", Int(seconds)/3600, Int(seconds)/60%60, Int(seconds)%60)
    }
}

import CryptoKit

func statsID(_ value: String?) -> String {
    guard let value, !value.isEmpty else { return "" }
    return SHA256.hash(data: Data(value.utf8)).map { String(format:"%02x",$0) }.joined()
}

struct AccountTimeline: Codable, Sendable {
    struct Point: Codable, Sendable {
        let start: Date
        let key: String
    }
    private(set) var changes: [Point] = []
    static let path = FileManager.default.urls(for:.applicationSupportDirectory,in:.userDomainMask)[0]
        .appendingPathComponent("Codex Account Switcher/statistics-timeline.json")

    static func load() throws -> Self {
        guard FileManager.default.fileExists(atPath:path.path) else { return Self() }
        return try JSONDecoder().decode(Self.self,from:Data(contentsOf:path))
    }

    mutating func record(_ key: String, at date: Date) {
        guard changes.last?.key != key else { return }
        changes.append(Point(start:date,key:key))
    }

    func resolve(_ date: Date, creator: String) -> String {
        var low = 0, high = changes.count
        while low < high {
            let mid = (low + high) / 2
            if changes[mid].start <= date { low = mid + 1 } else { high = mid }
        }
        return low == 0 ? creator : changes[low-1].key
    }
}

@MainActor
final class AccountRecorder {
    static let shared = AccountRecorder()
    private var timeline = try? AccountTimeline.load()
    private var current: String?
    private(set) var failed = false

    func observe(_ id: String?) {
        guard current != (id ?? "") else { return }
        guard var updated = timeline else { failed = true; return }
        updated.record(statsID(id),at:Date())
        do {
            try JSONEncoder().encode(updated).write(to:AccountTimeline.path,options:.atomic)
            timeline = updated
            current = id ?? ""
            failed = false
        } catch { failed = true }
    }
}
