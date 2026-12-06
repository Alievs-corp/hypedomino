# Analytics events

First-party product analytics (#181). Privacy rules are `docs/privacy.md` section 6.4 and data item D-24; this document lists the events and how the client sends them.

## 1. Rules

- Nothing is tracked, queued or written to disk before the `analytics` consent purpose is on (`docs/privacy.md` 6.2). An event tracked before consent is dropped, not held.
- Withdrawing consent drops every queued event at once and stops sending; the caller rotates the analytics id.
- An analytics id belongs to the account signed in when it was drawn. A sign-in of a different account on the same device drops the events not yet sent and closes the queue; the new account's `analytics` choice opens it with a new id (`docs/privacy.md` 6.4, #73). The same account signing in again or a token refresh keeps the id and its queued events. As after a withdrawal, the new id gets its first `app_open` on the next run.
- An event carries the analytics id, its name, one optional label, one optional integer value, the device time, and the platform and app version of the build that sent it (owner decision of 2026-12-05, #852 tenth set item 7, #1028). Never an account id, email, nickname, IP, install id or free text.
- Events go only to the game's own server. No third-party analytics SDK ships.
- Analytics never decides anything: revenue and economy KPIs (#147) come from the ledger and purchase records, not from these events.

## 2. Client events

| Event | Label | Value | Funnel step |
|---|---|---|---|
| `app_open` | none | 0 | Install (first `app_open` of an analytics id), session |
| `sign_in` | Provider: `google` or `apple` | 0 | Login |
| `nickname_set` | none | 0 | Login |
| `screen_view` | Screen id | 0 | |
| `queue_join` | Queue mode | 0 | First match |
| `purchase_start` | Product id | 0 | Purchase |
| `purchase_cancel` | Product id | 0 | Purchase |

The client sends only names on this list (`AnalyticsEvents.IsClientEvent`); any other name is ignored.

The funnel starts at consent (owner decision of 2026-11-29, #852 eighth set item 8). Events from before consent stay dropped (section 1), so the Install step is the first `app_open` of an analytics id, tracked on the first frame the queue holds the `analytics` consent, not the first launch of the app. A Login step (`sign_in`, `nickname_set`) that happens before the account's consent is read is not tracked, so the Install → Login funnel counts only players who turned `analytics` on, from that point on; installs and sign-ins without consent are not in it.

The funnel is install → login → first match → purchase, and each step must happen within 7 days of the start at consent (owner decision of 2026-11-29, #852 ninth set item 11; login by `sign_in` or `nickname_set`, the 1 to 28 day window bound and finished matches only confirmed on 2026-11-30). Install is the account's first `app_open`, login a `sign_in` or `nickname_set`, first match the server's `match_end` of a finished ranked, casual or friend room match and purchase the server's `purchase_complete` (section 3); `queue_join`, `purchase_start` and `purchase_cancel` belong to those steps in the table above but are not counted. Because the first sign-in of a fresh install comes before its consent is read, a new account usually reaches the login step through `nickname_set` at its profile setup. The admin KPI screen shows it per weekly cohort (section 5).

Where the client tracks them (`Game/Analytics/AppAnalytics`, `Game/Profile/NicknameSaver`, `Game/Shop/ShopPurchase`, `Game/ScreenHost`). An event tracked while `analytics` is off is dropped (section 1), so every call site runs only through `AnalyticsQueue.Track`:

- `app_open`: once per app run, on the first frame the queue holds the `analytics` consent. Consent is known only after the account's choices are read, so the event cannot fire at the first frame of the run. A withdrawal and a new grant in the same run do not track it again; the new analytics id gets its first `app_open` on the next run.
- `sign_in`: when a provider sign-in (`AuthSession.SignIn`) ends signed in, labeled `google` or `apple` (`AuthSession.ProviderName`). Resuming a stored session is not a sign-in. A sign-in on a fresh install happens before the account's consent is read, so it is dropped unless the queue already holds consent from earlier in the run.
- `nickname_set`: when the server accepts a nickname save (`NicknameSaver`, `PUT /profile/nickname`). The nickname itself is never tracked.
- `screen_view`: every time a screen becomes the top screen of the screen stack (`ScreenStack.TopShown`): a state screen shown for a new app state, a screen opened from the lobby or another screen, and the screen revealed again by Back. A screen that is already the top is not tracked again: a new app state with the same screen, opening a screen already on the stack, and Back on the root screen track nothing. The match has no screen on the stack and tracks none; the match result screen opens over it when the match finishes. The label is the screen's id (owner decision of 2026-11-28), its screen name in snake_case (`ScreenViewIds.Of`), and `ScreenHost` gives each screen its id when it builds it:

  | Screen id | Screen |
  |---|---|
  | `login` | Login (app state `Login`) |
  | `lobby` | Lobby (app state `Lobby`) |
  | `room` | Friend room (app state `Room`) |
  | `update_required` | Update required notice (app state `UpdateRequired`) |
  | `maintenance` | Maintenance notice (app state `Maintenance`) |
  | `privacy_notice` | First-launch privacy notice |
  | `policy_consent` | Consent step shown again after sign-in for a new privacy policy version (`docs/privacy.md` 6.1) |
  | `policy_update` | One-time notice of an editorial privacy policy change (`docs/privacy.md` 6.1) |
  | `match_result` | Match result, opened over the finished match |
  | `pass` | Pass |
  | `promo` | Promo code |
  | `shop` | Shop |
  | `settings` | Settings |
  | `ranking` | Ranking |
  | `collection` | Collection |
  | `profile` | Profile |
  | `missions` | Missions |
  | `medals` | Medals |

  Like `sign_in`, a screen shown before the account's consent is read is dropped, so the first screen of a run is usually not tracked; it is tracked again when it is next shown with consent. A new screen gets its id from its name the same way; renaming a screen changes its id, so a screen keeps its name once shipped.
- `queue_join`: when a join intent is sent (`MatchQueue.TryJoin` returns true). The label is the queue and the mode as `docs/matchmaking.md` names them: `ranked_1v1`, `ranked_2v2`, `casual_1v1` or `casual_2v2` (owner decision of 2026-11-29, #852 item 11). A join that is not sent is not tracked.
- `purchase_start`: when the store purchase of an offer opens (`docs/economy.md` 7.5 step 2), that is when `ShopPurchase` hands the store product id from the `POST /shop/begin` answer to the billing SDK (`IStoreBilling.Purchase`). The label is that store product id, never the offer id, price or currency. A purchase that never reaches the store (no store billing on the device, a refused or unreadable begin, no response) is not tracked, and a retry of an unsettled receipt (`ShopPurchase.Retry`) does not track it again.
- `purchase_cancel`: when the store answers that the player cancelled that purchase (`StoreBillingOutcome.Cancelled`), labeled with the same store product id. A deferred, failed or unavailable store answer is not a cancel; a completed purchase is the server's `purchase_complete` (section 3).

## 3. Server events

Match end, purchase, reward, mission and pass events are written by the server from its own records (`docs/privacy.md` 6.4). For a player without `analytics` they carry no analytics id and only feed aggregates. All five are built.

Every server event is written through `analytics.RecordServerIn`, one row with its label and value, in the same transaction as its source, and reads the player's consent there. When the latest `analytics` record of the account (`consent_records`, `docs/privacy.md` 6.3) is a grant, the row carries the account's analytics id first seen (`analytics_ids`) most recently after its latest `analytics` withdrawal. When the account has sent several analytics ids since that withdrawal, for example from several devices, the row carries the newest of them (owner decision of 2026-11-20). Otherwise, or when the account has sent no analytics id since that withdrawal, the row is written with no analytics id. An id from before a withdrawal is never bound again: the client rotates it then (section 1), and server events carry the new id once the client has sent it. A server event never has a device time: it is written from a server record, not by a device. It carries the platform and app version of the player's WebSocket session (owner decision of 2026-12-05, #852 item 2, #1045): `analytics.RecordServerIn` asks the node's session manager (`session.Manager.ClientBuild`) for the `ClientHello` platform and app version of the account's newest open connection on that node, with the same rules as the ingest (section 5: a platform other than `android` or `ios` and a malformed app version are stored as empty). When the account has no open connection on the node that writes the event, for example a cron job, an admin action, the analytics relay after the player left or a session on another node, both are empty.

| Event | Source | Label | Value |
|---|---|---|---|
| `match_end` | Match record (D-12) | Mode: `ranked_1v1`, `ranked_2v2`, `casual_1v1`, `casual_2v2`, `custom_1v1`, `custom_2v2`, `training_1v1` or `training_2v2` | 1 win, 0 loss |
| `purchase_complete` | Validated purchase (D-17) | none | 0 |
| `reward_grant` | Ledger entry (D-16) | Ledger reason | Coins |
| `mission_complete` | Mission progress (D-16) | Mission slug | 0 |
| `pass_level` | Pass progress (D-16) | Season id | Level |

The labels and values of `match_end`, `mission_complete`, `pass_level` and `reward_grant` are the owner decision of 2026-11-29 (#852 eighth set, item 8).

`match_end`: `matchstore.Finish` writes the match outcome to the `analytics` outbox topic in the same transaction as the result, for every match kind (`docs/matchmaking.md` section 4). The game server's relay on that topic (`HD_OUTBOX_POLL`) writes one `match_end` row per human player of the outcome, cancelled matches included, to `analytics_events`. Each row carries the player's analytics id as above, with the consent as it stands when the relay writes the row, and its time is the match end. Its label is the match kind and mode as `<kind>_<mode>` (`matchstore.Outcome.Kind` and `Mode`): `ranked_1v1`, `ranked_2v2`, `casual_1v1` and `casual_2v2` name the queue and mode the same way as `queue_join` (section 2), and a friend room (`docs/matchmaking.md` R-55) is `custom_1v1` or `custom_2v2`. A training match (R-60, `docs/matchmaking.md` section 5) is `training_1v1` or `training_2v2` (owner decision of 2026-11-29, #852 ninth set, item 4). Its value is 1 when the player's team won (`PlayerOutcome.Won`) and 0 otherwise; a cancelled match has no winner, so every row of it has value 0. `analytics_sources` keeps the topic and key of every applied outbox row, so a redelivered match writes nothing twice; it holds no account and no link to the events.

`mission_complete`: `mission.Store.ApplyMatch` writes one row per mission the match completes, in the same transaction as the mission's `completed_at` and its reward grant (`docs/pass-missions-medals.md` section 10). The match is applied once per player (`mission_matches`) and a completed mission is never completed again, so the row needs no `analytics_sources` entry. Like `match_end` the row carries the player's analytics id only with `analytics` on, and its time is the match end. Its label is the mission slug, the mission id without its `mission.` prefix (`docs/pass-missions-medals.md` 4.2, `[a-z0-9_]+`), and its value is 0.

`pass_level`: every pass XP gain (match XP, bundle XP, level purchase, Premium+) goes through `pass.Store.addXpIn`, which writes one row per level the new XP total crosses, in the same transaction as `pass_progress` and the level grants (`docs/pass-missions-medals.md` section 10). An XP key is applied once (`pass_xp_events`), so a repeated gain writes nothing twice; after a Premium revoke (`RevokePremiumIn`) lowers the XP, levels reached again write new rows. Like `match_end` the row carries the player's analytics id only with `analytics` on, and its time is the server time of the XP gain (the match end for match XP). Its label is the pass season id (`season_<n>`, `docs/pass-missions-medals.md` 2.1) and its value is the level reached, so a gain from level 3 to level 5 writes the values 4 and 5.

`reward_grant`: every reward bundle (missions, pass levels, daily login, promo codes, rank rewards, shop and chest offers, store purchases, admin grants) goes through `reward.Engine.ApplyIn`, which writes one row when it records a new grant in `reward_grants`, in the same transaction as the grant's ledger entries (`docs/economy.md` sections 4 and 5). A store purchase therefore also writes a `reward_grant` row; `purchase_complete` stays its own event. A repeated idempotency key writes nothing, and a revoke or a reinstatement is not a grant. Like `match_end` the row carries the player's analytics id only with `analytics` on, and its time is the server time of the grant. Its label is the grant's ledger reason (`reward.Grant.Reason`, `docs/economy.md` section 5: for example `mission`, `pass_reward`, `daily_login`, `promo`, `rank_reward`, `event_reward`, `purchase`, `first_purchase_bonus`, `shop_purchase`, `chest_purchase`), never the source type or ref; an admin grant is labeled `admin_adjust`. This replaces the source-type label of the owner decision of 2026-11-20. Its value is the bundle's coins (`Report.Coins`), 0 for a grant without coins; crystals, items, medals, pass XP and the coins of a duplicate compensation (`duplicate_compensation`, a separate ledger entry) are not counted.

`purchase_complete`: `purchase.Store` writes one row when a receipt-validated purchase moves to `granted` (`docs/economy.md` section 7), from `POST /shop/complete` or from the store notification that settles a pending purchase, in the same transaction as the purchase state and its grants. A repeated completion of a granted purchase, a refund and a reversal write nothing. Like `match_end` the row carries the player's analytics id only with `analytics` on, has no label and value 0, and its time is the server time of the grant. The price, currency and product of the purchase are never recorded, so the row keeps no label and value 0 (owner decision of 2026-11-20); revenue comes from the purchase records (section 1).

## 4. Sending

`Core/Analytics/AnalyticsQueue` holds tracked events in memory while the device is offline; they are never written to disk. `Flush` hands at most `AnalyticsBatchSize` events to an `IAnalyticsSender`, one send at a time. When the queue holds `AnalyticsQueueLimit` events, the oldest is dropped.

`Game/Analytics/ApiAnalyticsSender` posts the batch to `POST /analytics/events` (section 5) through the signed API client, with the access token. The API client adds the `X-HD-Platform` (`android` or `ios`) and `X-HD-App-Version` (`Application.version`) headers to every request from Android and iOS (`ClientBuildHeaders`, `docs/admin.md` 5.14), so every batch carries the platform and app version of the build; the editor sends neither. It reports the batch as settled, so it leaves the queue, when the server answers 200, and when it refuses the batch for good: 400 (`analytics.malformed`), 403 `analytics.consent_required` and 409 `analytics.id_taken` (section 5). Every other answer keeps the batch for the next flush: no response (offline), a lost session, 429, 5xx and any other refusal. An expired access token is refreshed once by the API client before the answer counts.

`Core/Analytics/AnalyticsFlushTimer` flushes every `AnalyticsFlushSeconds` of real time (section 6) and at once when the app pauses. `Game/AnalyticsBoot` builds the queue, the sender and the timer when the network layer starts and drives the timer from a hidden object (`Update` and `OnApplicationPause`). The device time of an event is the UTC Unix time in milliseconds. A full batch does not trigger a send of its own: the docs define only the timer and the pause, and a size trigger would repeat a failing send while offline.

## 5. Server ingest

`POST /analytics/events` (`server/internal/analytics`) takes the access token and `{analyticsId, events: [{name, label, value, clientTimeMs}]}` as JSON.

- `analyticsId` is a random UUID in its 36-character form. The first account that sends it owns it (`analytics_ids`); the same id from another account answers 409 `analytics.id_taken` and stores nothing. This table is the only link from an analytics id to an account (`docs/privacy.md` P-7) and is what deletion and export use.
- The account must have the `analytics` consent on (`docs/privacy.md` 6.3). Otherwise the answer is 403 `analytics.consent_required` and nothing is stored, so a batch that races a withdrawal is dropped; the sender drops such a batch, since events from before consent are not held.
- An event is kept only if its name is on the client list in section 2, its value is 0, `clientTimeMs` is positive and its label matches the event: none for `app_open` and `nickname_set`, `google` or `apple` for `sign_in`, and for the others an id of at most 64 letters, digits, `_`, `.` or `-` starting with a letter or digit. Any other event is dropped and the rest of the batch is kept, so a client that knows a newer event does not lose the batch. Server event names are never accepted from the client.
- The answer is 200 `{accepted}`, the number of events stored. A body that is not valid JSON, is larger than 64 KiB or has no valid analytics id answers 400 `analytics.malformed`; a 400 or 409 batch will never be accepted, so the sender drops it rather than retrying.
- Platform and app version: the ingest reads `X-HD-Platform` and `X-HD-App-Version` of the request (section 4) and stores them with every event of the batch. A platform other than `android` or `ios` and an app version that is not 1 to 64 letters, digits, `_`, `.` or `-` starting with a letter or digit are stored as empty, and the batch is still kept, so the editor and a build without the headers still send. They are self-declared labels for reports, never trusted for anything else (NT-1).
- `analytics_events` stores the analytics id, name, label, value, platform, app version, the device time as sent and the server receive time. The source IP, the account id and every other request header are never stored.
- Erasure: `analytics_ids` is an erase-rows table in account deletion and its events go with it. Export: the `analytics` section lists the account's events with their analytics id, platform and app version.
- The global per-IP and per-account rate limits (`HD_RATE_*`) cover the route.
- Retention: every run of the hourly deletion job (`server/cmd/account-deletion run`, `docs/backup-restore.md` 3.7) deletes the `analytics_events` rows whose server receive time is older than `HD_ANALYTICS_RAW_RETENTION`, default 9480 h, which is `AnalyticsRawRetentionDays` (395) of `docs/privacy.md` section 4. The device time is never used for it. `analytics_ids` rows stay: they are the account's link for deletion and export and go with the account. The purge runs even when the deletion log is unreachable, and a failure of either fails the job. The same run deletes the server events of section 3 by their time and the `analytics_sources` rows older than the cutoff.
- Daily aggregates without ids (owner decision of 2026-12-05, #852 tenth set item 7, #1028): in the same statement as the purge, before any row of an economy day (server UTC, by receive time) is deleted, the whole day is counted into `analytics_daily`, one row per day, event name, label, platform and app version with the number of events (`events`), the sum of their values (`value_sum`) and the number of distinct analytics ids among them (`analytics_id_count`; a server event without an analytics id counts as an event but not as an id). Client and server events of section 3 are counted alike. A day is counted once, whole, at the first run that deletes one of its rows, so a later run that deletes the rest of that day adds nothing; a row that arrives for an already counted day is not added. The rows hold no analytics id, account id or device time, stay after the purge and are not touched by account deletion or export. The job prints how many days it counted. Raw events purged before this was built were not counted.

Retention cohorts (#147, `GET /admin/analytics/kpis`, `docs/admin.md` 9.1) are computed from these rows when asked and never stored. Cohorts count accounts, not analytics ids (owner decision of 2026-11-29, #852 item 10): every analytics id is read through `analytics_ids` as the account that owns it, so an account with several ids (a rotation after a withdrawal, several devices) is one member. An account joins the cohort of the economy day of its first `app_open` by receive time under any of its ids, and counts as retained on D1 or D7 with an `app_open` under any of its ids received on the day after or seven days after. Only the counts leave the query, never an account or analytics id. A cohort older than the raw retention only shows the rows still kept.

Funnel per weekly cohort (GN-14, section 2, owner decision of 2026-11-29, #852 ninth set item 11), computed by `GET /admin/analytics/kpis` from the same rows when asked and never stored:

- Members: the accounts of the weekly retention cohort, so the install count of a week is the size of its weekly cohort. The funnel of an account starts at the receive time of its first `app_open` under any of its analytics ids, the consent moment as analytics sees it (section 2).
- Steps: login (`sign_in` or `nickname_set`), first match (a `match_end` labelled `ranked_*`, `casual_*` or `custom_*` whose match record (`matches`, D-12) of the account, ending at the same time, is not cancelled: a cancelled match and a training match (`training_*`, #852 ninth set item 4) never count; the match record is read only to drop those, the step itself is still the consented analytics row) and purchase (`purchase_complete`), each under any analytics id of the account, received at or after the start and before the start plus the funnel window. An account counts at a step only when it also reached every step before it within the window; the order of the steps inside the window is not checked, so a purchase before the first match still counts once both happened. Server events of section 3 carry an analytics id only while `analytics` is on, so a step made with consent withdrawn is not linked to the account and does not count.
- Window: 7 days by default, the owner decision. The analyst sets it per report with `funnelDays` (1 to 28) on the admin screen; it is a view setting, not stored config, and the report states the window it used.
- Only events received before today's economy day count. A week is `final` once the window of its last possible member has ended, that is its Monday plus 7 days plus the window is today or earlier; until then its counts can still grow and the screen marks it in progress.
- A share is a step divided by the step before it, one decimal, none when the step before is 0. Only counts leave the query, never an account or analytics id.

Daily active accounts (DAU, owner decision of 2026-11-29, #852 item 9): an account is active on an economy day (server UTC) when it makes at least one authenticated request that day, a session refresh included. It does not depend on `analytics` consent. The record is `activity_days` (`server/internal/activity`), one row per account and economy day:

- `token.Service` reports the account of every access token it accepts (`Verify`, so every HTTP route with the access token and the WebSocket hello) and of every successful refresh. A sign-in, a refused or expired token and a refused refresh are not activity.
- Each game server node keeps the accounts it has seen this economy day in memory and queues only the first sighting of each, so a request adds no database write. The queue is written every `HD_OUTBOX_POLL` (default 2 s) as one idempotent insert (`on conflict do nothing`), and once more when the node stops. A failed write keeps the queue for the next run. Several nodes, a restart or a retry write the same row, so an account counts once per day. The seen set starts empty at each economy day (server UTC); rows for an account that no longer exists are skipped.
- `GET /admin/analytics/kpis` counts the rows per day as daily active accounts and divides the completed matches of the day (training matches left out), per mode and in total, by them (`matchesPerAccount`, two decimals, empty on a day without active accounts). Only the counts leave the query, never an account id.
- Retention: the hourly deletion job deletes the rows of days before the economy day of `HD_ANALYTICS_RAW_RETENTION` ago (`AnalyticsRawRetentionDays`, 395 days, `docs/privacy.md` D-31), and prints how many. In the same statement it first writes the number of accounts of each of those days to `activity_daily` (`day`, `accounts`), the daily count without ids, which stays after the purge (#1028); a day already counted is not counted again. Erasure: `activity_days` is an erase-rows table in account deletion. Export: the `activity_days` section lists the account's days.
- ARPDAU (`docs/soft-launch.md` 5.1) uses these same counts as its divisor (below).

Revenue and ARPDAU (owner decision of 2026-12-05, #852 tenth set item 6, #1027), computed by `GET /admin/analytics/kpis` from the purchase records (D-17), not from analytics, when asked and never stored:

- Price source: the store receipt the server verified (`docs/economy.md` 7.5 step 3). Google Play: `total` of the order the receipt names, read from the Play Developer API `orders.get` with the receipt's order id (`GPA.…`) once the purchase is verified, `units` and `nanos` as micros and `currencyCode` as the currency (the tax-inclusive amount the buyer paid; the purchases API answer carries no price); App Store: `price` (milli-units, multiplied by 1000) and `currency` of the signed transaction. `purchases` keeps them as `price_micros` and `currency` (ISO 4217, three capital letters). A receipt without a usable price (missing, negative, a malformed currency, or a Google order the Orders API does not return) is still granted and keeps no price; a pending purchase recorded without a price takes the price of the receipt that later grants it. Purchases recorded before the price was read have none.
- Revenue per economy day (server UTC) of the store purchase time and per currency: the sum of the prices and the number of purchases. Only purchases in `granted` state from production count, so it is net of refunds: a refunded purchase leaves its day when the refund notice arrives, and a reversed refund counts again. Pending, cancelled and sandbox purchases never count. Currencies are never converted or added together. The amount is what the store reports on the receipt; the store fee is not taken off.
- ARPDAU per day and currency: that revenue divided by the daily active accounts of the same day (above), in micros rounded to a whole micro, none on a day without active accounts.
- `revenue` in the answer lists only days and currencies with at least one counted purchase, as `{day, currency, purchases, amountMicros, arpdauMicros}`. Only counts and sums leave the query, never an account or transaction id.

KPI history (owner decision of 2026-12-05, #852 eleventh set item 3, #1046): `GET /admin/analytics/kpis` takes an optional end day (`to`), so a window older than the raw retention can be shown. A day of the window with a row in `activity_daily` or `analytics_daily` was counted at the purge, and the report lists it in `aggregateDays`: its daily active accounts are `activity_daily.accounts` and its event counts per name are the sum of `analytics_daily.events` over label, platform and app version, never the raw rows left of that day. Every other day is counted from the raw rows (`activity_days`, `analytics_events`). Cohorts and funnels need the analytics ids of raw rows, so a daily cohort on such a day and a weekly cohort or funnel whose week covers one are left out of the answer. Completed matches and revenue come from the match and purchase records and are not affected.

## 6. Config

The three keys are in the `liveops` domain of remote config (`docs/admin.md` 3.1, 5.14), edited, published and rolled back at `/config/liveops`. The defaults and bounds below are the launch values (owner decision of 2026-11-29, #852 item 11).

| Key | Default | Min | Max | Meaning |
|---|---|---|---|---|
| `AnalyticsBatchSize` | 50 | 1 | 400 | Most events in one send |
| `AnalyticsQueueLimit` | 500 | 1 | 5000 | Most events held while offline |
| `AnalyticsFlushSeconds` | 60 | 10 | 3600 | Time between flushes, in seconds |

The maximum batch is `AnalyticsSettings.MaxBatchSize` (400): 400 of the longest event the server accepts (a 64-character label) fit the 64 KiB body limit of section 5, so no batch is refused as too large. `AnalyticsQueueLimit` must be at least `AnalyticsBatchSize`, a key left out counting as its default; `server/internal/liveops` refuses any other snapshot, in the admin API and in `config-publish -domain liveops`.

Delivery: the game server follows the published `liveops` snapshot and sends the three values, with the defaults for keys not published, in `ServerHello.analytics_config` of every accepted hello (`proto/README.md`). The client starts with `AnalyticsSettings.Draft` (the same defaults) and `Game/Analytics/AnalyticsTuning` applies the values of each accepted hello: the queue takes the new batch size and limit and drops its oldest events above the new limit, and the flush timer restarts its interval when the interval changes. Values outside the client limits (a batch of 0 or above 400, a queue below the batch, an interval of 0) are ignored and the current settings stay. A server without a database sends no values, and the client keeps its current settings.
