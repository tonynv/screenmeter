// How the shield looks when a limit is passed.
import ManagedSettings
import ManagedSettingsUI
import UIKit

class ShieldConfigurationExtension: ShieldConfigurationDataSource {
  override func configuration(shielding application: Application) -> ShieldConfiguration {
    make(title: application.localizedDisplayName)
  }

  override func configuration(shielding application: Application, in category: ActivityCategory) -> ShieldConfiguration {
    make(title: application.localizedDisplayName)
  }

  private func make(title: String?) -> ShieldConfiguration {
    ShieldConfiguration(
      backgroundBlurStyle: .systemMaterialLight,
      backgroundColor: UIColor(red: 1.0, green: 0.97, blue: 0.94, alpha: 1),
      icon: UIImage(systemName: "timer"),
      title: .init(text: "Time's up for today", color: .label),
      subtitle: .init(text: "Your family set this limit in Screen Meter. Keep going and today's points for it are gone.", color: .secondaryLabel),
      primaryButtonLabel: .init(text: "Close app", color: .white),
      primaryButtonBackgroundColor: UIColor(red: 1.0, green: 0.48, blue: 0.18, alpha: 1),
      secondaryButtonLabel: .init(text: "Keep going", color: .systemOrange)
    )
  }
}
