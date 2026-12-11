// Built into the Xcode project by @bacons/apple-targets on `npx expo prebuild`.
/** @type {import('@bacons/apple-targets/app.plugin').ConfigFunction} */
module.exports = (config) => ({
  type: 'device-activity-monitor',
  displayName: 'Screen Meter Monitor',
  bundleIdentifier: '.monitor',
  deploymentTarget: '16.4',
  entitlements: {
    'com.apple.developer.family-controls': true,
    'com.apple.security.application-groups': config.ios.entitlements['com.apple.security.application-groups'],
  },
});
