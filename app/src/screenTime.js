// JS side of the Screen Time bridge. The native half is the Expo module in
// app/modules/screen-time (Swift, iOS only). On the web preview, in Expo Go,
// or before the Family Controls entitlement is granted, every call is a no-op
// so the rest of the app keeps working.
import { requireOptionalNativeModule } from 'expo';

const native = requireOptionalNativeModule('ScreenMeterScreenTime');

export const screenTime = {
  available: !!native,

  // Ask iOS for Screen Time permission. 'child' for a kid's phone in the
  // parent's Family Sharing group, 'individual' for a parent's own phone.
  async authorize(kind = 'individual') {
    if (!native) return 'unavailable';
    return native.requestAuthorization(kind);
  },

  // Opens Apple's app picker for a category. Apple returns opaque tokens, not
  // app names, so the choice is saved on the phone only.
  async pickApps(category) {
    if (!native) return false;
    return native.pickApps(category);
  },

  // Starts or updates the daily DeviceActivity schedule for a limit, with a
  // threshold event every 15 minutes so the monitor can report usage steps.
  async syncLimit(category, dailyMinutes) {
    if (!native) return false;
    return native.syncLimit(category, dailyMinutes);
  },

  // Reads the usage steps the monitor extension left in the shared App Group
  // and clears them. Returns [{ day, category, minutes }].
  async drainUsage() {
    if (!native) return [];
    return native.drainUsage();
  },
};
