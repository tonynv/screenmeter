// DeviceActivityMonitor extension. iOS calls it when a 15-minute step is
// reached. It records the step for the app to send to the server, and puts
// the shield up once the limit is passed.
import DeviceActivity
import FamilyControls
import ManagedSettings

class DeviceActivityMonitorExtension: DeviceActivityMonitor {
  override func intervalDidStart(for activity: DeviceActivityName) {
    // A new day: take down yesterday's shield for this category.
    ManagedSettingsStore(named: .init(activity.rawValue)).clearAllSettings()
  }

  override func eventDidReachThreshold(_ event: DeviceActivityEvent.Name, activity: DeviceActivityName) {
    let parts = event.rawValue.split(separator: "|")
    guard parts.count == 2, let minutes = Int(parts[1]) else { return }
    let category = String(parts[0])
    SharedStore.recordStep(category: category, minutes: minutes)

    let limit = SharedStore.limit(for: category)
    guard limit > 0, minutes > limit, let sel = SharedStore.selection(for: category) else { return }
    let store = ManagedSettingsStore(named: .init(category))
    store.shield.applications = sel.applicationTokens.isEmpty ? nil : sel.applicationTokens
    store.shield.applicationCategories = sel.categoryTokens.isEmpty ? nil : .specific(sel.categoryTokens)
    store.shield.webDomains = sel.webDomainTokens.isEmpty ? nil : sel.webDomainTokens
  }
}
