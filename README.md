# Screen Meter

A family game for less screen time. Everyone sets daily limits for each other,
earns points for every limit kept, dares each other, and climbs a weekly
leaderboard. Parents turn points into real rewards.

Working name and domain: Screen Meter, screenmeter.app (not registered yet).

## What's here

| Folder | What it is |
| --- | --- |
| `api/` | Go server: families, limits, usage, points, dares, rewards. SQLite database. |
| `app/` | Expo (React Native, JavaScript) iPhone app, with a web preview. |
| `app/modules/screen-time/` | Swift bridge to Apple's Screen Time APIs (FamilyControls, DeviceActivity, ManagedSettings). |
| `app/targets/` | The three Screen Time extensions (monitor, shield look, shield buttons), added to Xcode by `@bacons/apple-targets` on prebuild. |
| `utility/seed/` | Fills a database with the [MOCK] Rivera family. |
| `utility/ota-publish.sh` | Builds the iPhone app and puts it on the Mac's install page. |
| `utility/install-launchd.sh` | Keeps the server running on the Mac (launchd). |
| `docs/compliance.md` | App Store, privacy and money notes. |

Anything fake is labeled `[MOCK]` (sample data) or `[TEST]` (stand-ins that go
before release), in the code and on screen.

## Run it on your Mac

Needs Go 1.26 and Node 22 or newer.

```sh
# 1. A real database with sample data
go run ./utility/seed -db screenmeter.db

# 2. The server on http://localhost:8090 (and HTTPS on :8091)
go run ./api/cmd/server -db screenmeter.db

# 3. The app (press w for the web preview, i for the iOS simulator)
cd app && npm install && npx expo start
```

Tests: `go test ./...`

The app talks to `http://localhost:8090` (set in `app/app.json` under
`extra.apiUrl`). If the server isn't running it shows [MOCK] data with a banner.
The [TEST] avatars at the top switch who you are acting as: Mom and Dad are
parents, Maya and Leo are kids.

## Put it on your iPhone

Same delivery as Orange Mic and Heater: the Mac builds the app and serves an
install page on your home network (or VPN). No App Store, no TestFlight.

On the Mac Studio, from the repo:

```sh
./utility/ota-publish.sh 10.0.0.90   # the address your phones use to reach the Mac
```

It builds and starts the server as a launchd agent (HTTP :8090, HTTPS :8091,
data in `~/.screen-meter`), seeds the [MOCK] family the first time, builds the
app with its three Screen Time extensions, has Apple sign it for the team's
registered devices (the App Store Connect key in `secret_mgr`, as for Orange
Mic) and publishes it. Re-run it for every new build.

On each iPhone, in Safari:

1. Open `http://10.0.0.90:8090/install/`.
2. Download the Screen Meter certificate, install it in Settings, General,
   VPN & Device Management, then turn it on in Settings, General, About,
   Certificate Trust Settings. Once per phone.
3. Tap Install.

The phone has to be registered to the developer team (the same list Orange Mic
uses), including the kids' phones. The app reaches the server at
`https://10.0.0.90:8091`, so it works at home or on the VPN.

It's a development-signed build because Screen Time works in development
builds right away. Ad hoc, TestFlight and App Store builds need Apple to
approve the Family Controls (Distribution) entitlement first.

For Xcode by hand: `cd app && npx expo prebuild -p ios`, then open
`app/ios/ScreenMeter.xcworkspace`.

How usage gets counted: Apple never shows apps the exact minutes. The monitor
extension gets an event at every 15 minutes of use in the picked apps, saves
it in the App Group, and the app sends it to the server the next time it
opens. When a limit is passed, the shield goes up; "Keep going" lifts it and
the day counts as missed.

## Scoring

- 10 points for each limit kept for a whole day (`POST .../days/{day}/score`).
- Dares: 1 to 7 days, 5 to 100 points, earn points only (no wagers).
- Rewards: a kid asks, a parent approves behind a grown-ups-only question.
- Weeks start on Monday.

## Not done yet

- Sign in with Apple and family invites (the [TEST] header `X-Member-ID` stands in).
- Day scoring runs on request; it should run nightly on the server.
- Hosting: the server runs locally only.
- App icon and store screenshots.
