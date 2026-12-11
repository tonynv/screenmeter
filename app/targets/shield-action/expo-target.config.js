// Built into the Xcode project by @bacons/apple-targets on `npx expo prebuild`.
/** @type {import('@bacons/apple-targets/app.plugin').ConfigFunction} */
module.exports = (config) => ({
  type: 'shield-action',
  displayName: 'Screen Meter Shield Action',
  bundleIdentifier: '.shield-action',
  deploymentTarget: '16.0',
  entitlements: {
    'com.apple.developer.family-controls': true,
    'com.apple.security.application-groups': config.ios.entitlements['com.apple.security.application-groups'],
  },
});
