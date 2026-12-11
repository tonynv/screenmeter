// Built into the Xcode project by @bacons/apple-targets on `npx expo prebuild`.
/** @type {import('@bacons/apple-targets/app.plugin').ConfigFunction} */
module.exports = (config) => ({
  type: 'shield-config',
  displayName: 'Screen Meter Shield',
  bundleIdentifier: '.shield-config',
  deploymentTarget: '16.0',
  entitlements: {
    'com.apple.developer.family-controls': true,
    'com.apple.security.application-groups': config.ios.entitlements['com.apple.security.application-groups'],
  },
});
