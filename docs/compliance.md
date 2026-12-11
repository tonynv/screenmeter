# Compliance notes for Screen Meter

These are the things the App Store and the law ask for, and where the build
stands on each. Nothing here has been filed or submitted.

## Apple

- **Family Controls entitlement.** The Distribution version must be requested
  from Apple (developer.apple.com, Family Controls entitlement request) before
  TestFlight or the App Store. Development works now for testing on your own
  phones. Apple reviews why the app needs Screen Time.
- **Guideline 4.10.** The app can't charge for the Screen Time features
  themselves or sell Screen Time data. Keep any paid plan about extras.
- **Guideline 5.3.** No betting. Dares earn points only, nobody puts points or
  money on the line, and points can't be bought.
- **Kids.** If listed in the Kids Category: a parental gate before parent
  actions and any outside link (built: a multiplication question), no
  third-party analytics or ads (none are used), and a privacy policy.
- **Account deletion (5.1.1(v)).** Built in the API: a parent can delete the
  whole family (`DELETE /api/families/{id}`). The app still needs a button.
- **Sign in with Apple.** Planned as the only sign-in.
- **Privacy labels.** Usage stays as 15-minute steps per category; app names
  never leave the phone because Apple only gives opaque tokens.

## Money rewards (Apple Cash)

Apple has no public way for an app to send Apple Cash. Screen Meter only
records the reward and the parent's yes. The parent sends the money
themselves from the Wallet app (Apple Cash Family). The app never holds or
moves money, which keeps it out of payment and money-transmitter rules.

## Children's privacy (COPPA and similar)

Kids' accounts are made by a parent inside the family. Collect only a first
name and an emoji avatar for kids. No ads, no tracking, no data sale.

## For Tony

A paid app may need AWS outside-activity approval before launch. That's
yours to check; the build doesn't depend on it.
