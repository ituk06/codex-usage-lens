import AppKit
import Combine
import UserNotifications

@MainActor
final class SwitcherAppDelegate: NSObject, NSApplicationDelegate, UNUserNotificationCenterDelegate {
    let model = AppModel.live()
    let updater = AppUpdater()

    private let recorder = AccountRecorder.shared
    private var ready = false

    private func recordActive() {
        guard ready, !model.isMutating else { return }
        let profile = model.codexAccounts.first { $0.id == model.activeAccountID }
        recorder.observe(model.activeIdentityConfirmed ? profile?.accountID : nil)
    }

    private var wakeObservation: AnyCancellable?

    func applicationDidFinishLaunching(_ notification: Notification) {
        model.onSettledChange = { [weak self] in
            guard let self else { return }
            self.recordActive()
            self.updater.accountOperationInProgress = self.model.isMutating || self.model.isAddingAccount
        }
        if Bundle.main.bundleIdentifier != nil {
            UNUserNotificationCenter.current().delegate = self
            model.onLowUsage = { [weak model] title, message in
                model?.postLowUsageNotification(title: title, message: message)
            }
        }
        updater.start()
        if CommandLine.arguments.contains("--statistics") { StatsWindow.show(model) }
        wakeObservation = NSWorkspace.shared.notificationCenter.publisher(for: NSWorkspace.didWakeNotification)
            .sink { [weak self] _ in
                Task { @MainActor in self?.model.refreshWeeklyUsage() }
            }
        Task {
            await model.startBackgroundUsageRefresh()
            model.loadingProfiles = false
            ready = true
            recordActive()
        }
    }

    func applicationWillTerminate(_ notification: Notification) {
        ready = false
        recorder.observe(nil)
        model.cancelAddingAccount()
        model.stopBackgroundUsageRefresh()
    }

    nonisolated func userNotificationCenter(
        _ center: UNUserNotificationCenter,
        willPresent notification: UNNotification
    ) async -> UNNotificationPresentationOptions {
        [.banner, .list]
    }
}
