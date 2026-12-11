// What the shield's buttons do. "Close app" leaves the shield up. "Keep going"
// lifts it for the rest of the day; the usage steps already recorded mean the
// limit counts as missed when the day is scored.
import ManagedSettings

class ShieldActionExtension: ShieldActionDelegate {
  override func handle(action: ShieldAction, for application: ApplicationToken, completionHandler: @escaping (ShieldActionResponse) -> Void) {
    respond(action, completionHandler)
  }

  override func handle(action: ShieldAction, for category: ActivityCategoryToken, completionHandler: @escaping (ShieldActionResponse) -> Void) {
    respond(action, completionHandler)
  }

  private func respond(_ action: ShieldAction, _ done: (ShieldActionResponse) -> Void) {
    switch action {
    case .primaryButtonPressed:
      done(.close)
    case .secondaryButtonPressed:
      for name in ["Social", "Games", "Video", "All apps"] {
        ManagedSettingsStore(named: .init(name)).clearAllSettings()
      }
      done(.defer)
    @unknown default:
      done(.close)
    }
  }
}
