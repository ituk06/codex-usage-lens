import WebKit
import SwitcherCore

@MainActor
enum StatsWindow {
    static var window: NSWindow?
    private static let resources = [Bundle.main.resourceURL, Bundle.main.bundleURL]
        .compactMap { $0 }
        .compactMap { Bundle(url:$0.appendingPathComponent("CodexAccountSwitcher_CodexAccountSwitcher.bundle")) }
        .first ?? Bundle.module
    static let languages = resources.url(forResource:"languages",withExtension:"txt")
        .flatMap { try? String(contentsOf:$0,encoding:.utf8) }?
        .split(separator:"\n").map { $0.components(separatedBy:"|") } ?? []

    static func language(_ model: AppModel) -> String {
        if let saved = UserDefaults.standard.string(forKey:"statsLanguage"),
           languages.contains(where: { $0.first == saved }) { return saved }
        return UserDefaults.standard.string(forKey:"statsLanguage") == "auto" ? automaticLanguage(model) : "en"
    }

    static func automaticLanguage(_ model: AppModel) -> String {
        let supported = Set(languages.compactMap(\.first))
        return Locale.preferredLanguages.map { String($0.prefix(2)).lowercased() }
            .first(where:supported.contains) ?? "en"
    }

    static func title(_ model: AppModel) -> String {
        languages.first { $0.first == language(model) }?[2] ?? "Statistics"
    }

    static func show(_ model: AppModel) {
        if window?.isVisible != true {
            guard let url = resources.url(forResource:"dashboard",withExtension:"html"),
                  let page = try? String(contentsOf:url,encoding:.utf8) else { return }
            let config = WKWebViewConfiguration()
            config.websiteDataStore = .nonPersistent()
            let bridge = DashboardBridge(model)
            for name in ["refresh","language","appearance"] {
                config.userContentController.add(bridge,name:name)
            }
            let web = WKWebView(frame:NSRect(x:0,y:0,width:1050,height:785),configuration:config)
            web.navigationDelegate = bridge
            web.underPageBackgroundColor = .clear
            web.setValue(false, forKey:"drawsBackground")
            let defaults = UserDefaults.standard
            let mode = defaults.integer(forKey:"statsTheme")
            let amount = defaults.object(forKey:"statsTransparency") as? Int ?? 45
            let loading = languages.first { $0.first == language(model) }?.last ?? "Loading…"
            let setup = "window.loadingText = '\(loading)'; window.initialTheme = [\(mode),\(amount)]"
            config.userContentController.addUserScript(WKUserScript(source:setup,injectionTime:.atDocumentStart,forMainFrameOnly:true))
            let w = NSWindow(contentRect:web.frame,styleMask:[.titled,.closable,.miniaturizable,.resizable],
                             backing:.buffered,defer:false)
            w.isOpaque = false
            w.backgroundColor = .clear
            let blur = NSVisualEffectView(frame:web.bounds)
            blur.material = .hudWindow
            blur.appearance = NSAppearance(named: .darkAqua)
            blur.alphaValue = 0.55
            blur.blendingMode = .behindWindow
            blur.state = .active
            web.autoresizingMask = [.width,.height]
            let container = NSView(frame:web.bounds)
            blur.autoresizingMask = [.width,.height]
            container.addSubview(blur)
            container.addSubview(web)
            w.contentView = container
            w.minSize = NSSize(width:540,height:450)
            w.isReleasedWhenClosed = false
            w.center()
            window = w
            web.loadHTMLString(page,baseURL:nil)
        }
        window?.title = "Codex · " + title(model)
        NSApp.activate(ignoringOtherApps:true)
        window?.makeKeyAndOrderFront(nil)
    }
}

private struct DashboardPayload: Encodable, Sendable {
    let events: [StatEvent]
    let skipped: Int
    let names: [String:String]
    let languages: [[String]]
    let automatic: String
    let preference: String
}

@MainActor
private final class DashboardBridge: NSObject, WKScriptMessageHandler, WKNavigationDelegate {
    let model: AppModel
    init(_ model: AppModel) { self.model = model }

    func webView(_ webView: WKWebView, decidePolicyFor action: WKNavigationAction,
                 decisionHandler: @escaping @MainActor @Sendable (WKNavigationActionPolicy) -> Void) {
        decisionHandler(action.request.url?.scheme == "about" ? .allow : .cancel)
    }

    func userContentController(_ controller: WKUserContentController, didReceive message: WKScriptMessage) {
        guard message.frameInfo.isMainFrame, let web = message.webView else { return }
        if message.name == "appearance" {
            guard let values = message.body as? [Int], values.count == 2,
                  (0...2).contains(values[0]), (0...70).contains(values[1]) else { return }
            UserDefaults.standard.set(values[0],forKey:"statsTheme")
            UserDefaults.standard.set(values[1],forKey:"statsTransparency")
            return
        }
        if message.name == "language", let code = message.body as? String,
           code == "auto" || StatsWindow.languages.contains(where: { $0.first == code }) {
            UserDefaults.standard.set(code,forKey:"statsLanguage")
            StatsWindow.window?.title = "Codex · " + StatsWindow.title(model)
            return
        }
        guard message.name == "refresh" else { return }
        Task { [weak web] in
            await model.start()
            var profiles = [String:String]()
            for a in model.codexAccounts {
                if let id = a.accountID { profiles[statsID(id)] = a.preferredTitle }
            }
            let names = profiles, languages = StatsWindow.languages, preference = UserDefaults.standard.string(forKey:"statsLanguage") ?? "en"
            let automatic = StatsWindow.automaticLanguage(model)
            do {
                let json = try await Task.detached(priority:.utility) {
                    let stats = LocalStats.scan(timeline:try AccountTimeline.load())
                    let encoder = JSONEncoder()
                    encoder.dateEncodingStrategy = .secondsSince1970
                    let blob = try encoder.encode(DashboardPayload(events:stats.events, skipped:stats.skipped,
                        names:names,languages:languages,automatic:automatic,preference:preference))
                    return String(decoding:blob,as:UTF8.self)
                }.value
                _ = try await web?.callAsyncJavaScript("receive(JSON.parse(payload))",
                    arguments:["payload":json],in:nil,contentWorld:.page)
            } catch {
                _ = try? await web?.callAsyncJavaScript("fail(msg)",
                    arguments:["msg":error.localizedDescription],in:nil,contentWorld:.page)
            }
        }
    }
}
