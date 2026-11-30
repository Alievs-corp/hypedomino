# Push notifications

Scope: device tokens, notification categories and the server's send path (#132). Campaign definitions and scheduling live in the admin panel (`docs/admin.md` 5.13, #146). Personal data rows: `docs/privacy.md` D-11 and D-22.

## 1. Categories

| Category | Covers | Default | Legal basis |
|---|---|---|---|
| `gameplay` | Rewards ready, friend invites, season reminders, SEV1 notices (`docs/launch-runbook.md`; the only pushes not held by the quiet hours, PN-11) | On | Contract (D-22) |
| `promotional` | Promotional and event notifications | Off | `promotional_push` consent (`docs/privacy.md` 6.2) |

- **PN-1** A notification is sent only when the account's setting for its category is on. A category that is off sends nothing to any device.
- **PN-2** The OS permission is asked at the first contextual moment, never at first launch (`docs/privacy.md` 6.1). Without it the client does not register a token.
- **PN-3** Turning `promotional` on is the `promotional_push` consent; the client shows it with the other consent purposes and in Settings, Privacy (#157).
- **PN-9** Every change of `promotional` writes one `consent_records` row (`docs/privacy.md` 6.3) in the same transaction as the setting: purpose `promotional_push`, the new state, the policy and app versions from the request, source `settings` and server time. Saving the same value again writes nothing. A `promotional_push` choice made on the first-launch consent step is written by `POST /consents/first-launch` instead, with source `first_launch`, and sets `promotional` in the same transaction (`docs/privacy.md` 6.3).

## 2. Devices

- **PN-4** A device registers its FCM (Android) or APNs (iOS) token after sign-in and whenever the OS rotates it. A token belongs to one account; registering it again under another account moves it.
- **PN-5** The client removes its token before logout. Logout from every device (`POST /auth/logout-all`) and an account deletion request delete all of the account's tokens on the server. A token that FCM or APNs reports as invalid is deleted at once (D-22 retention).
- **PN-6** Payloads carry game string keys (`titleKey`, `bodyKey`), never resolved text; the device shows them in the player's language (`docs/localization.md`).
- **PN-10** The client keeps the token in memory only. `Game/Push/PushDevice` sends `PUT /push/devices` for a token the server has not yet accepted, one request at a time; a token rotated while a request is in flight is sent after it, and a failed registration is retried on the next `Register` (sign-in or rotation). `Unregister` sends `DELETE /push/devices` and finishes whatever the server answers, so logout is never blocked.

## 3. API

Player HTTP API with the access token (`server/internal/push`):

| Route | Effect |
|---|---|
| `PUT /push/devices` `{token, platform, timeZone}` | Registers the token; `platform` is `android` or `ios`; `timeZone` is the device's IANA time zone or empty (PN-15) |
| `DELETE /push/devices` `{token}` | Removes the player's own token |
| `GET /push/settings` | `{gameplay, promotional}` |
| `PUT /push/settings` `{gameplay, promotional, policyVersion, appVersion}` | Changes the categories given, keeps the others, returns `{gameplay, promotional}`. A change of `promotional` needs `policyVersion` (the `PrivacyPolicyVersion` the player saw) and `appVersion`, and writes a consent record (PN-9) |

Errors: `push.token_required`, `push.unknown_platform`, `push.malformed`, `push.consent_context_required` (400).

## 4. Sending

- **PN-7** The server sends through one sender per platform behind a single interface; tests use a fake. FCM and APNs credentials come only from the environment (`docs/environments.md`).
- **PN-8** Owner setup before real sends: a Firebase project with an FCM service account for the Android app, and an APNs authentication key (key id, team id, bundle id) for the iOS app.

## 5. Send hours

Owner decision of 2026-11-29 (#852, eighth set, item 5). The hours are `liveops` keys (`docs/admin.md` 5.14), edited at `/config/liveops` and read through `liveops.Values.PushHours`; a key not yet published counts as its default.

| Key | Default | Min | Max | Meaning |
|---|---|---|---|---|
| `PushQuietStartHour` | 22 | 0 | 23 | First local hour of the quiet hours |
| `PushQuietEndHour` | 9 | 0 | 23 | First local hour after the quiet hours |
| `PushScheduledHour` | 18 | 0 | 23 | Local hour at which a scheduled push is sent |

- **PN-11** Quiet hours run from `PushQuietStartHour:00` to `PushQuietEndHour:00` in the device's local time, across midnight when the start is later than the end (22:00 to 09:00 by default). Equal hours mean no quiet hours. A push for a device inside them is held and sent at the next `PushQuietEndHour:00` there (`push.Hours.SendAt`, decided 2026-11-29). When a daylight saving change skips that hour, or the `PushScheduledHour` of PN-12, the push goes at the first instant after the skipped hour. A SEV1 notice (`docs/launch-runbook.md` 6.1 and 8) is never held (`Message.IgnoresQuietHours`).
- **PN-12** A scheduled push (a push campaign or a reminder with a send day) is sent on its day at `PushScheduledHour:00` in each device's local time (`push.Hours.ScheduledOn`), not at one UTC instant for everyone.
- **PN-13** A snapshot whose `PushScheduledHour` falls inside its quiet hours is refused (400 `invalid`), a key left out counting as its default.
- **PN-14** A push whose content ends (`Message.ExpiresAt`, for example the end of a live event) at or before its send time is dropped, held or not.
- **PN-15** The local time is the device's IANA time zone (`Asia/Baku`), sent by the client with `PUT /push/devices` and kept on the device record (`push_devices.time_zone`, D-22), used for nothing but these hours. The client sends `TimeZoneInfo.Local.Id` only when it is an IANA name (`UTC` or `Area/City`) and otherwise none; a device without a time zone counts as UTC. A name the server's time zone database does not know, `Local`, or one longer than 64 characters never refuses the registration: the token is stored with an empty time zone (the device counts as UTC) and the server logs a warning with the name. A registration replaces the stored time zone.
- `push.Notifier.Notify` applies PN-11 and PN-14 per device at the server time it is given: it sends the devices that are due, returns the held devices with their send time (`Delivery.Held`) and counts the dropped ones. Not built yet: the FCM and APNs senders (PN-7, PN-8), the store and job that send held pushes at their time, and the campaign scheduler (`docs/admin.md` 5.13); until then nothing sends a push.
