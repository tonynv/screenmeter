Pod::Spec.new do |s|
  s.name           = 'ScreenMeterScreenTime'
  s.version        = '0.1.0'
  s.summary        = 'Screen Time bridge for Screen Meter'
  s.author         = ''
  s.homepage       = 'https://screenmeter.app'
  s.license        = { :type => 'Proprietary' }
  s.platforms      = { :ios => '16.0' }
  s.source         = { git: '' }
  s.static_framework = true
  s.dependency 'ExpoModulesCore'
  s.frameworks     = 'FamilyControls', 'DeviceActivity', 'ManagedSettings'
  s.source_files   = '**/*.swift'
end
