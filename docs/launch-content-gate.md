# Launch content gate

The minimum catalogue a launch needs, what "ready" means for every piece of it, and the admin content gate report that checks it. The report is the evidence for release gate 3 (`docs/roadmap.md` section 4) and go/no-go item GN-3 (`docs/launch-runbook.md` section 3.1).

**Status: proposal.** The minimum counts in section 2 are the owner's (#198). Every other rule here is a proposal the owner approves by merging the pull request that adds or changes it; open owner decisions are section 7. Every minimum is admin config (ADR 0006); names in `CamelCase` code font are config keys (section 5).

Owned elsewhere and only referenced here: item shape, sources, availability and validation V-1 to V-19 (`docs/cosmetics.md`), rarity tiers and status colours (`docs/rarity.md`), pass seasons, missions and medals with PV-1 to PV-10 (`docs/pass-missions-medals.md`), ranked seasons (`docs/ranking.md`), reward bundles and promo codes (`docs/economy.md`), launch languages and string approval (`docs/localization.md`), admin objects, roles, publish and audit (`docs/admin.md`). No price, duration, colour or reward value is defined here.

## 1. Scope

| In | Out (owner) |
|---|---|
| Cosmetic and medal counts, item readiness, pass season 1 with its pass products, ranked season 1, mission pools, promo code templates | Crystal packs, the starter offer and the licensed test purchase (GN-22); performance budgets (gate 2); UI, banner and FAQ strings (GN-18, GN-26); kill switch and maintenance states (GN-17); leaderboard emblem art, needed only at the first season end (#178, `docs/ranking.md` 8.3) |

`launchAt` is the planned T-0 (`docs/launch-runbook.md` section 4) in server UTC, entered when the report is run. At the first launch, pass season 1 is `season_1` and ranked season 1 is the first ranked season.

## 2. Minimum catalogue

| Id | Category | Counts | Key | Default |
|---|---|---|---|---|
| MC-1 | Removed 2026-11-12 (characters; the game has no characters) | | | |
| MC-2 | Animated avatars | Ready `avatar` items with `animated` true | `ContentGateMinAvatarsAnimated` | 30 |
| MC-3 | Static avatars | Ready `avatar` items with `animated` false | `ContentGateMinAvatarsStatic` | 60 |
| MC-4 | Frames | Ready `frame` items | `ContentGateMinFrames` | 20 |
| MC-5 | Tables | Ready `table` items | `ContentGateMinTables` | 15 |
| MC-6 | Emoji | Ready `emoji` items | `ContentGateMinEmoji` | 40 |
| MC-7 | Medals | Ready medals | `ContentGateMinMedals` | 40 |
| MC-8 | Removed 2026-11-12 (lobby actions; the `action` type is removed) | | | |

- An item counts once, in the category of its `type` and `animated` flag, whatever its sources: `default` items (static, `docs/cosmetics.md` V-19), pass track items, shop, mission, promo, rank reward and event items all count.
- Only items in the active production manifest or progression domain count. A draft, a scheduled change set and a `retired` or `disabled` item do not.
- An animated item whose animation fails a readiness rule does not count as a static item instead; it is not ready (CG-8).

### 2.1 Rarity distribution

Owner decision OD-1: MC-2 to MC-5 each need at least one ready item of every tier from `common` to `legendary` (`docs/rarity.md` 1). `mythic` is not required, since it is sold only in time-limited offers. Emoji and medals have no per-tier minimum. Beyond that the report shows the count per category and `rarityId` as information. Constraints that already hold through other specs:

| Constraint | Source |
|---|---|
| Every type has at least one `live` `default` item, and every `default` item is static | `docs/cosmetics.md` V-11, V-19 |
| No `mythic` item on a pass track | `docs/pass-missions-medals.md` PV-10 |
| `mythic` items are sold only in time-limited offers | `docs/economy.md` 3.1 |
| No `mythic` medal at launch | `docs/pass-missions-medals.md` 5.3 |
| The starter offer needs a `rare` avatar and a `rare` frame; the first-purchase bonus an `epic` frame | `docs/economy.md` 7.3 |

## 3. Ready

A thing is ready only when every rule of its table holds in production at report time. "Four languages" means an `approved` value in `az`, `en`, `tr` and `ru`, present in the active bundle version of each language (`docs/localization.md` 2.1, 2.2). This is stricter than publish (V-16 needs only `en`): at launch no player meets a fallback string.

### 3.1 Cosmetic item

| Id | Rule | Source |
|---|---|---|
| CR-1 | In the active production manifest with `availability` `live` | `docs/cosmetics.md` 6, 7.3 |
| CR-2 | V-1 to V-19 pass when the report runs them again on current data. This includes `culturalReview` `approved`, `artSource` recorded, every source resolving to an existing record (V-15): a `shop` or `chest` source to an offer of that kind in the published shop, `first_purchase` to the published first-purchase bonus, `pass` to a level bundle of a published pass season, `mission` to a published mission, `promo` to the campaign of a promo code or template, `rank_reward` to a `rankRewards` bundle of the published ranking config | `docs/cosmetics.md` 5, 9 |
| CR-3 | `rarityId` resolves in the active rarity table, so the item has its rarity marks and status colour (the tier's `fill`; the manifest has no colour field) | `docs/rarity.md` 1, 7; V-14 |
| CR-4 | `staticAddress` (the static fallback) and, if `animated`, every animation address (`animationAddress`, every layer) resolve to an asset in the Addressables catalog version active in production | `docs/cosmetics.md` 8, V-2, V-17; ADR 0002 |
| CR-5 | Every asset of the item passes its server checks (format, size, atlas, frame count, static present); a table's newest passed static meets the table contrast minimum (`docs/asset-workflow.md` 5.4) | `docs/admin.md` 5.2, #93, #135 |
| CR-6 | `nameKey` in four languages | `docs/localization.md` 2.1 |

### 3.2 Medal

| Id | Rule | Source |
|---|---|---|
| MR-1 | Published in the active `progression` domain with `availability` `live` | `docs/pass-missions-medals.md` 5.1 |
| MR-2 | PV-8 passes when run again; `rarityId` resolves in the active rarity table and is not `mythic` | `docs/pass-missions-medals.md` 5.3, 9.1 |
| MR-3 | Every source resolves: a `live` achievement mission, an event mission of a published event, or a rank reward of a ranked season | `docs/pass-missions-medals.md` 5.1, 5.2 |
| MR-4 | `staticAddress` resolves in the active Addressables catalog version and its asset passes its server checks | `docs/admin.md` 5.2, 5.9 |
| MR-5 | `nameKey` and `descriptionKey` in four languages | `docs/pass-missions-medals.md` 5.1 |
| MR-6 | `culturalReview` is `approved` | `docs/pass-missions-medals.md` 5.1, `docs/localization.md` 6.1 |

### 3.3 Mission

Missions are the templates the server draws per-player assignments from (`docs/pass-missions-medals.md` 4.4); there is no separate template object.

| Id | Rule | Source |
|---|---|---|
| MS-1 | Every `live` mission is published in the active `progression` domain, and PV-5 and PV-7 pass when run again | `docs/pass-missions-medals.md` 4.2, 9.1 |
| MS-2 | Every daily slot 1 to `DailyMissionSlots` has at least max(2, `DailyMissionRerolls` + 1) `live` missions, and every weekly slot 1 to `WeeklyMissionSlots` at least max(2, `WeeklyMissionRerolls` + 1). Two let the draw avoid the previous period's mission; rerolls + 1 let every reroll find a mission not had in the period | `docs/pass-missions-medals.md` 4.4 |
| MS-3 | `nameKey` in four languages | `docs/pass-missions-medals.md` 4.2 |
| MS-4 | An achievement or event mission's `bundle` resolves; every cosmetic in it is ready (3.1) and every medal ready (3.2) | `docs/economy.md` 4 |

### 3.4 Pass season 1

The pass season whose window contains `launchAt`.

| Id | Rule | Source |
|---|---|---|
| PS-1 | Published in the active `progression` domain; PV-1 to PV-10 pass when run again | `docs/pass-missions-medals.md` 9.1 |
| PS-2 | Window equals the window of ranked season 1 (3.5) | `docs/pass-missions-medals.md` 2.1, OQ-2 |
| PS-3 | Every level 1 to `PassLevels` has a premium bundle; every cosmetic on either track is ready (3.1) | `docs/pass-missions-medals.md` 2.4 |
| PS-4 | The season's `products` name its `premium` and `premiumPlus` store products; each is sold by a `pass` offer of the published shop and its `storeStatus` is `active` in both Google Play and the App Store | `docs/admin.md` 5.6, 5.7, `docs/economy.md` 7.2 |
| PS-5 | `nameKey` set and in four languages | `docs/admin.md` 5.7 |

### 3.5 Ranked season 1

The ranked season whose window contains `launchAt`.

| Id | Rule | Source |
|---|---|---|
| RS-1 | `state` is `live`, or `scheduled` with `start` at or before `launchAt`; `end` is after `launchAt` | `docs/admin.md` 5.12 |
| RS-2 | The `ranking` publish checks pass when run again, for both modes | `docs/admin.md` 3.3, `docs/ranking.md` 3.1, 7.1, 7.2 |
| RS-3 | `rankRewards` has a bundle for every mode and every final tier; every cosmetic and medal in those bundles is ready | `docs/ranking.md` 2, `docs/economy.md` 2.6, #120 |
| RS-4 | `LeaderboardRegions` is published | `docs/ranking.md` 10 |
| RS-5 | `nameKey` in four languages | `docs/admin.md` 5.12 |

### 3.6 Promo code template

A template is a promo code record with `template` true (`docs/admin.md` 5.11): it stays a draft, never redeems, and is cloned to issue codes. Cloning adds the window, cap, code and, for `targeted`, the account list, and then follows `docs/economy.md` section 8, including second-admin approval above `PromoCoinsApprovalThreshold`, with a `mythic` item or with `passPremium`. A template does not hold `passPremium`; it is chosen when the code is issued.

| Id | Rule | Source |
|---|---|---|
| PT-1 | The three launch templates of the table below exist: for each role a template with that `role` (`docs/admin.md` 5.11), of the role's type and bundle. Welcome: exactly one cosmetic and 1 to `PromoCoinsApprovalThreshold` coins. Creator: exactly one cosmetic. Compensation: no bundle rule | `docs/economy.md` 8 |
| PT-2 | `campaignId` is set; `bundle` resolves and is not a store product | `docs/economy.md` 8, `docs/admin.md` 5.11 |
| PT-3 | Every cosmetic in the bundle is ready and lists the template's campaign as a `promo` source | `docs/cosmetics.md` 5, V-15 |

Launch templates (owner decision OD-2):

| Template | Type | Bundle | Cloned |
|---|---|---|---|
| Welcome | `multi_use` | One launch cosmetic and a coin amount at or below `PromoCoinsApprovalThreshold` | Once per launch campaign |
| Creator | `multi_use` | One cosmetic exclusive to the creator's campaign | Once per creator, each clone with its own `campaignId`, so redemptions are reported per creator |
| Compensation | `single_use` | Set at cloning by the product owner's compensation decision (`docs/launch-runbook.md` 6.5) | Per incident, as a generated batch |

The compensation template's bundle is filled at cloning, so PT-2 and PT-3 check it on the clone, not on the template. Templates without a role are not counted. That the creator cosmetic is exclusive to one creator's campaign is not checked: the template holds one cosmetic for all creators and each clone gets its own campaign.

## 4. Content gate report

Admin screen A-41 (`docs/admin.md` section 10). Computed by the admin API from published data only (AP-2); the browser shows the result. Built in #198: `server/internal/contentgate` runs the checks, the admin API serves them at `/admin/content-gate/reports` (`docs/admin.md` 9.1) and the panel at `/content-gate`. What it cannot check yet is listed in 4.5.

### 4.1 Inputs

| Input | Source |
|---|---|
| Environment | `production`; a `staging` run is a rehearsal and never evidence |
| `launchAt` | Entered by the runner, UTC |
| `configVersion` and every domain revision | The active snapshot (`docs/admin.md` 3.1, 5.17) |
| `manifestVersion` | The `cosmetics` domain of that snapshot |
| Addressables catalog version | The catalog version active in production (ADR 0002, #26) |
| String bundle version per language | The `localization` domain of that snapshot |
| Promo templates | Promo code records (not snapshot content, `docs/admin.md` 3.1) at run time |
| Promo campaigns | The campaign ids of every promo code and template at run time, for V-15 of `promo` sources |
| `PromoCoinsApprovalThreshold` | The admin API's promo config (`HD_PROMO_COINS_APPROVAL_THRESHOLD`), for PT-1 |
| Store status | `storeStatus` of the launch pass season's two products, read from both store APIs at run time with the store push credentials (`docs/admin.md` 5.6), for PS-4. A store without credentials answers `not_configured`, which fails PS-4 |
| Thresholds | Section 5 keys of the active snapshot and their repo defaults |

### 4.2 Checks

| Id | Check | Pass when |
|---|---|---|
| CG-2 to CG-7 | MC-2 to MC-7 | Count of ready items at or above the key's value; for MC-2 to MC-5 also at least one ready item per tier `common` to `legendary` (2.1). CG-1 was removed with MC-1 |
| CG-8 | Every `live` cosmetic and medal is ready | No `live` item fails a CR or MR rule. Failures list the item id and rule id |
| CG-9 | Missions | MS-1 to MS-4 hold |
| CG-10 | Pass season 1 | A pass season contains `launchAt` and PS-1 to PS-5 hold |
| CG-11 | Ranked season 1 | A ranked season contains `launchAt` and RS-1 to RS-5 hold |
| CG-12 | Promo templates | PT-1 to PT-3 hold for every template counted by PT-1 |
| CG-13 | Thresholds | No section 5 key is below its repo default |

- Each check is `pass`, `fail` or `unchecked` and lists every failing object with the rule id it broke. No check is skipped: missing data is a `fail`. A check is `unchecked` when nothing it can evaluate fails but one of its rules needs data the server does not hold yet (4.5); it lists those rules with the reason, and it is never a `pass`.
- A count of MC-2 to MC-7 counts the items that pass every rule the server can evaluate. While a rule is unchecked that count is an upper bound, so a count below its minimum is a sure `fail` and a count at or above it leaves the check `unchecked`.
- Information only, never pass or fail: counts per category and `rarityId` (2.1) and `live` items not ready per category. Drafts per category are not shown: published snapshots hold no drafts.

### 4.3 Verdict and record

- The verdict is `green` when every check passes, otherwise `red`. An `unchecked` check makes it `red`.
- A run stores an immutable report record: id, environment, `launchAt`, run time (server UTC), runner (admin account id), every version of 4.1, every threshold with its value, repo default and the `configVersion` that set it, every check with its result, failures and unchecked rules, the verdict. Records are never edited or deleted (table `content_gate_reports`, migration `00061`, a trigger refuses every `update`, `delete` and `truncate`); a JSON export is attached to the release issue.
- A report is stale once any version of 4.1 it read is no longer active. The screen marks it stale; a stale report is not evidence. The record keeps the latest snapshot version of every domain it read (`cosmetics`, `medals`, `missions`, `pass`, `rating`, `shop`, `localization`, `liveops`); a publish or rollback of any of them makes it stale. Promo templates, ranked seasons and asset checks are records without a version, so a change to them does not mark a report stale; run it again after such a change.
- GN-3 evidence: a `green`, non-stale `production` report run after the config freeze starts (T-3d) and still not stale at the go/no-go meeting. A content or config publish after the run makes it stale, so the report is run again.

### 4.4 Access, override and audit

| Item | Rule |
|---|---|
| Run | `super_admin`, `content`, `live_ops` (`docs/admin.md` 2.3). Running reads only and needs no approval |
| View | Every role. The report holds no personal data |
| Audit | Each run is an audit entry: action `create`, object `content_gate_reports` with the report id, the `configVersion` read, and the environment, `launchAt` and verdict as `after` (`docs/admin.md` section 7). Viewing and exporting write no entry |
| Thresholds | Changed only by a `liveops` config publish (`docs/admin.md` section 3), which is audited and, during the config freeze, approved by the release manager. Lowering one below its repo default is allowed but fails CG-13, so editing a number never turns the report green; the repo default changes by PR to this document |
| Override | No admin action marks a check passed or the verdict `green`. A `red` report is accepted only by a product owner waiver: a comment on #198 naming the report id and each waived check id (`docs/roadmap.md` section 4, `docs/launch-runbook.md` section 3). The release manager links the report and the waiver at GN-3 |

### 4.5 Not checkable yet

Rules whose data the server does not hold yet. The report lists them under each check they affect as `unchecked` with the reason below, so no check that depends on them can pass. Each row leaves the report once its data exists. The last column is what has to be decided or built first; none of it is defined by a spec yet, so none of it is implemented around.

| Rule | Missing | Checks | Needed |
|---|---|---|---|
| CR-4, MR-4 (catalog part), V-17 | The admin API does not read the Addressables catalog active in production, so no address can be resolved in it; the active catalog version (`HD_CATALOG_VERSION`) is not given to the admin API either and is not recorded | CG-2 to CG-8, and CG-9 to CG-12 where a bundle grants a cosmetic or medal | The catalog build and its publish with the item (`docs/admin.md` 5.2, `catalogVersion`, ADR 0002, #26): where the admin API reads the production catalog and its version from, and that version recorded as a 4.1 input |
| CR-5 (animation part) | Only the static slot has an upload with server checks (`docs/admin.md` 5.2); animation and table layer files have none, so only the static upload is checked | Same as CR-4 | Owner acceptance of the `anim` and `layer/<name>` format of ADR 0012 and the atlas and frame limits O-5 and O-6 of `docs/asset-workflow.md`, then those upload slots and their checks |
| CR-2 (V-15 of `event` sources) | Live events are not modelled, so an `event` source is not resolved to a published event. Listed only on the checks that count or grant an item with an `event` source; every other source type is resolved (3.1) | CG-2 to CG-8, and bundles granting such an item | The live event object of `docs/admin.md` 5.13 built (#146): its config domain, its publish rules and what "published" means for an event |
| MR-3 (event part) | Live events are not modelled, so an event mission's event is not checked for being published; the mission itself is checked to be `live` | CG-7, CG-8, and bundles granting medals | Same as the row above |

Without `HD_PROMO_KEY` the admin API cannot read promo templates, so CG-12 fails with PT-1. Without the Google Play or App Store credentials of the store push (`HD_PLAY_*`, `HD_ASC_*`) the admin API cannot read `storeStatus`, so CG-10 fails with PS-4.

## 5. Config

`liveops` domain (`docs/admin.md` 3.1, 5.14), admin API only, never sent to the client. Defaults are the launch values; integers >= 0.

| Key | Default | Section |
|---|---|---|
| `ContentGateMinAvatarsAnimated` | 30 | 2 |
| `ContentGateMinAvatarsStatic` | 60 | 2 |
| `ContentGateMinFrames` | 20 | 2 |
| `ContentGateMinTables` | 15 | 2 |
| `ContentGateMinEmoji` | 40 | 2 |
| `ContentGateMinMedals` | 40 | 2 |

Implemented in `server/internal/liveops` (#145): the admin API edits, publishes and rolls back these keys at `/config/liveops` (`docs/admin.md` 9.1), and `config-publish -domain liveops` checks a snapshot the same way. A snapshot with an unknown key, a value that is not an integer or a value below 0 is refused; a key it leaves out keeps its default.

Used here and defined elsewhere: `DailyMissionSlots`, `WeeklyMissionSlots`, `DailyMissionRerolls`, `WeeklyMissionRerolls`, `PassLevels` (`docs/pass-missions-medals.md`), `PromoCoinsApprovalThreshold` (`docs/economy.md`), `LeaderboardRegions` (`docs/ranking.md`).

## 6. Implementation and open items

- Built in #198. `contentgate.Run` re-runs the publish validators of `docs/admin.md` 3.3 on the published snapshots rather than a second copy of the rules: `cosmetics.ParseManifest` and `cosmetics.ValidateManifest` per item, `medal.Parse`, `mission.Parse`, `pass.Parse`, `rating.Parse`, `shop.Parse` and the `CheckSources` of missions, pass, ranking and shop. It reads the static uploads that passed their checks (#135), the active string bundles of the `localization` domain, the ranked seasons, the promo templates and the campaign ids of every promo code and template. It builds on #134 (roles, audit), #136 and #137 (catalogue), #140, #141, #142, #143, #145.
- Its tests: for each CG check a seeded production-like catalogue that fails it by one missing condition, and one complete catalogue that fails no check (`server/internal/contentgate`); a lowered threshold gives `red`; a publish after a run makes the run stale; run, view, history, export, audit and the role matrix through the admin API (`server/internal/adminapi`).
- Made checkable in #198 after the first report: the medal `culturalReview` field (MR-6, `docs/admin.md` 5.9), the pass season `nameKey` (PS-5, `docs/admin.md` 5.7), the promo template launch `role` (PT-1, `docs/admin.md` 5.11, migration `00062`) and V-15 from each source `ref` to its record (CR-2), with table-driven tests per check in `server/internal/contentgate` and per validator in `server/internal/medal`, `server/internal/pass`, `server/internal/promo` and `server/internal/adminapi`.
- Made checkable in #1030 (owner decision 2026-12-05 on #852, item 11): PS-4 reads the season's stored `products` (`docs/admin.md` 5.7), the `pass` offers of the published shop and the `storeStatus` of both stores (`server/internal/storesync`), with table-driven tests in `server/internal/contentgate`, `server/internal/storesync` and `server/internal/adminapi`.
- Widened in #1044 (owner decision 2026-12-05 on #852, item 1): an App Store product counts as `active` for PS-4 when its state is `APPROVED`, `WAITING_FOR_REVIEW` or `IN_REVIEW`; any other state, such as `READY_TO_SUBMIT`, stays `inactive` with the store state shown. Google Play is unchanged.
- #198 is closed when a `green` production report (or a waived `red` one) is linked at GN-3.

## 7. Owner decisions

Decided by the owner on 2026-10-26.

| Id | Question | Decision |
|---|---|---|
| OD-1 | Per-rarity minimums per category | MC-2 to MC-5 (MC-1 removed 2026-11-12): at least one ready item per tier `common` to `legendary` (2.1) |
| OD-2 | Promo templates at launch | Welcome, creator and compensation templates (3.6) |
