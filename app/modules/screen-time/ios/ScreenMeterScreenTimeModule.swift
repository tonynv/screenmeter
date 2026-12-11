import DeviceActivity
import ExpoModulesCore
import FamilyControls
import ManagedSettings
import SwiftUI

public class ScreenMeterScreenTimeModule: Module {
  public func definition() -> ModuleDefinition {
    Name("ScreenMeterScreenTime")

    // kind: "child" on a kid's phone (a parent in Family Sharing approves),
    // "individual" on a parent's own phone (Face ID approves).
    AsyncFunction("requestAuthorization") { (kind: String) async throws -> String in
      let member: FamilyControlsMember = kind == "child" ? .child : .individual
      try await AuthorizationCenter.shared.requestAuthorization(for: member)
      switch AuthorizationCenter.shared.authorizationStatus {
      case .approved: return "approved"
      case .denied: return "denied"
      default: return "notDetermined"
      }
    }

    AsyncFunction("pickApps") { (category: String, promise: Promise) in
      guard let root = UIApplication.shared.connectedScenes
        .compactMap({ ($0 as? UIWindowScene)?.keyWindow?.rootViewController }).first
      else {
        promise.resolve(false)
        return
      }
      let start = SharedStore.selection(for: category) ?? FamilyActivitySelection()
      var host: UIHostingController<PickerView>!
      host = UIHostingController(rootView: PickerView(title: category, selection: start) { picked in
        if let picked { SharedStore.save(selection: picked, for: category) }
        host.dismiss(animated: true)
        promise.resolve(picked != nil)
      })
      root.present(host, animated: true)
    }.runOnQueue(.main)

    // Watches the picked apps every day, with an event at each 15-minute step
    // up to the limit plus one step past it, so the monitor can report usage.
    AsyncFunction("syncLimit") { (category: String, dailyMinutes: Int) throws -> Bool in
      SharedStore.setLimit(dailyMinutes, for: category)
      guard let sel = SharedStore.selection(for: category) else { return false }
      var events: [DeviceActivityEvent.Name: DeviceActivityEvent] = [:]
      for step in stride(from: 15, through: dailyMinutes + 15, by: 15) {
        events[DeviceActivityEvent.Name("\(category)|\(step)")] = DeviceActivityEvent(
          applications: sel.applicationTokens,
          categories: sel.categoryTokens,
          webDomains: sel.webDomainTokens,
          threshold: DateComponents(hour: step / 60, minute: step % 60)
        )
      }
      let schedule = DeviceActivitySchedule(
        intervalStart: DateComponents(hour: 0, minute: 0),
        intervalEnd: DateComponents(hour: 23, minute: 59),
        repeats: true
      )
      let center = DeviceActivityCenter()
      let name = DeviceActivityName(category)
      center.stopMonitoring([name])
      try center.startMonitoring(name, during: schedule, events: events)
      return true
    }

    AsyncFunction("drainUsage") { () -> [[String: Any]] in
      SharedStore.drainUsage()
    }
  }
}

struct PickerView: View {
  let title: String
  @State var selection: FamilyActivitySelection
  let done: (FamilyActivitySelection?) -> Void

  var body: some View {
    NavigationStack {
      FamilyActivityPicker(selection: $selection)
        .navigationTitle(title)
        .toolbar {
          ToolbarItem(placement: .cancellationAction) { Button("Cancel") { done(nil) } }
          ToolbarItem(placement: .confirmationAction) { Button("Done") { done(selection) } }
        }
    }
  }
}
