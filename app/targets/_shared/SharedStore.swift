// Shared between the app module and the extensions. Everything goes through
// the App Group so the extensions (which can't reach the network) can hand
// usage steps back to the app.
import Foundation
import FamilyControls

enum SharedStore {
  static let appGroup = "group.com.tonynv.screenmeter"
  static var defaults: UserDefaults { UserDefaults(suiteName: appGroup)! }

  static func selection(for category: String) -> FamilyActivitySelection? {
    guard let data = defaults.data(forKey: "selection.\(category)") else { return nil }
    return try? JSONDecoder().decode(FamilyActivitySelection.self, from: data)
  }

  static func save(selection: FamilyActivitySelection, for category: String) {
    if let data = try? JSONEncoder().encode(selection) {
      defaults.set(data, forKey: "selection.\(category)")
    }
  }

  static func limit(for category: String) -> Int { defaults.integer(forKey: "limit.\(category)") }
  static func setLimit(_ minutes: Int, for category: String) { defaults.set(minutes, forKey: "limit.\(category)") }

  static func today() -> String {
    let f = DateFormatter()
    f.calendar = Calendar(identifier: .gregorian)
    f.dateFormat = "yyyy-MM-dd"
    return f.string(from: Date())
  }

  // Usage steps are kept as "day|category" -> minutes, highest value wins.
  static func recordStep(category: String, minutes: Int) {
    var usage = defaults.dictionary(forKey: "usage") as? [String: Int] ?? [:]
    let key = "\(today())|\(category)"
    usage[key] = max(usage[key] ?? 0, minutes)
    defaults.set(usage, forKey: "usage")
  }

  static func drainUsage() -> [[String: Any]] {
    let usage = defaults.dictionary(forKey: "usage") as? [String: Int] ?? [:]
    defaults.removeObject(forKey: "usage")
    return usage.map { key, minutes in
      let parts = key.split(separator: "|", maxSplits: 1).map(String.init)
      return ["day": parts[0], "category": parts.count > 1 ? parts[1] : "All apps", "minutes": minutes]
    }
  }
}
