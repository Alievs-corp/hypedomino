# Friend lobby and custom matches

How friends play together: the friend lobby, team setup and the start of a custom match (R-55). Ranked and casual matches never use any of this: matchmaking forms the match and it opens straight into the loading screen (R-53, R-57). Owner decision 2026-10-28.

Owned elsewhere and only referenced: game rules of custom play (`docs/rules.md` R-55, R-57, R-58), friends and blocking (#153), emoji ownership and limits (#150, #151), avatars and frames (`docs/cosmetics.md`), the loading screen (#85).

## 1. Flow

| Stage | What the players see | Who moves it on |
|---|---|---|
| FL-1 Lobby | Every member's equipped avatar in its frame with nickname and rank badge, the leader marked, the invite panel and emoji | The creator, with Start |
| FL-2 Team setup | Two team columns with the seats of the chosen mode, each with its ready mark, the friends panel to invite into free seats | The creator, with Start match once every other seated player is ready |
| FL-3 Loading | The loading screen of every match (R-57, #85) | The server, when everyone is ready or `MatchLoadingSeconds` have passed |
| FL-4 Match | The match scene | The match end |
| FL-5 Back to lobby | Every member who is still in the room returns to FL-1 with the result shown | Automatic |

A member can leave the room in FL-1 and FL-2. Leaving during FL-3 and FL-4 is a leave under R-52 with no penalty (R-55).

FL-5 follows the server: when the custom match ends, the server puts the room back in the lobby phase, and the client of every member still in the room returns to it from the match on that `LobbyState`. A member who left the room during the match returns to the main lobby (`client/README.md`, `AppFlow.Room`).

## 2. Lobby (FL-1)

- Members: the creator plus invited friends, at most 4, the seat count of the largest mode (R-5). The room has a code for joining without an invite (#268).
- Members panel: each member shows as their equipped avatar inside their equipped frame, animated where the effect level allows and the static fallback otherwise, with nickname and rank badge. There is no 3D scene and no character (owner decision 2026-11-12).
- Own inventory: the room reads the player's own inventory (the worn emoji and the emoji slot count for the wheel), loaded on every accepted connection. A load that gets no answer, a server error or a rate limit is tried again 3 times, after 2, 4 and 8 seconds (a rate limit waits at least as long as the server asks); a refused or unreadable load is not. If it still fails, the next accepted connection loads it again. Signing out or into another account cancels a pending retry (owner decision 2026-11-28, `client/README.md`, `FriendLobbyLink`).
- Invite: from the friends panel (#153), an online friend gets an in-game invite; anyone else gets the room link (Room link below), which opens the game into the room, and the room code. A friend in a match or already in the room is not invited, and the panel sends one invite per friend until the room state changes (`client/README.md`, Friend lobby, `InvitePanel`). A blocked player cannot invite or be invited (#153).
- Emoji: a member sends an owned emoji (#150); it shows over their avatar for every member. The server refuses an emoji the member does not own and applies the same spam limit as in a match (#151).
- Leadership: the creator controls the room. When the creator leaves, control passes to the member who joined earliest; the room closes when the last member leaves.

### Room link

Owner decision 2026-11-29 (#852 item 4, for #154 and #279): the invite link of a room is the custom scheme link `hypedomino://room/<CODE>`, where `<CODE>` is the room code. Android opens it through an intent filter on the launcher activity (scheme `hypedomino`, host `room`), iOS through the `hypedomino` URL scheme of the player settings. Verified https links (Android App Links, iOS Universal Links) come later, once the game has a web domain; until then the link opens only an installed game, and the code in the share text is the way in for everyone else.

Owner decision 2026-12-05 (#852 tenth set item 3, #1025): the invite link becomes `https://<domain>/r/<CODE>`, opened by Android App Links and iOS Universal Links; the domain comes from config and is set later, and while it is empty no link is shared and the room code is shown. The server answers the domain association files `/.well-known/assetlinks.json` and `/.well-known/apple-app-site-association` (path `/r/*`) from the `HD_APP_LINKS_*` variables (`docs/environments.md` 2.1). A build with an invite domain adds an Android `VIEW` intent filter with `autoVerify` (scheme `https`, the domain, path prefix `/r/`) and the iOS associated domain `applinks:<domain>`; the custom scheme filter stays, so links of earlier builds still open.

- Share text: the invite panel shows the invite link of the room, `https://<domain>/r/<CODE>` (#1025), and its Copy invite button puts the share text on the clipboard: one line with the link and the room code (`lobby.invite.share` with `{link}` and `{code}`), so a friend whose device does not open the link types the code. The domain is a build input (`docs/environments.md` 2.5, `-inviteDomain`); while a build has none, the panel shows no link and the share text carries only the code (`lobby.invite.share_code` with `{code}`). The custom scheme link is no longer shared. There is no system share sheet yet.
- Parsing: the https invite link of the build's domain and the custom scheme link of earlier builds both open. The scheme and the host match in any case; an https link needs exactly the configured host (no port, no user) and the path `/r/`, and without a configured domain no https link opens; then come the code and at most one trailing `/`; a query (`?`) or fragment (`#`) after it is ignored. The code follows the typed-code rule exactly (`client/README.md`, `RoomCode`: the room alphabet in any case, spaces dropped, six characters), and percent-escapes are not decoded, so an escaped character makes the code invalid. Anything else (another scheme, host or path, a missing or extra path segment, an invalid code) is ignored and logged as `Room link outcome=Ignored`, without the link itself; no refusal shows, since the player typed nothing.
- Cold start and a running app: a cold start reads the link the app was opened with (`Application.absoluteURL`) when the network boot starts; a link that arrives while the app runs comes through `Application.deepLinkActivated`. Both take the same path.
- When it joins: the link sends the same `JOIN` as a typed code (`LobbyCommands.TryJoin`), and only while the app shows the main lobby (`AppFlow` state `Lobby`) on an accepted connection. Before that (boot, sign-in, the update or maintenance screen, a dropped connection) the code is held and sent as soon as the lobby is reached. In a match, ranked, casual or custom, the code is held until the match ends and the player is back in the main lobby, so a link never takes a player out of a running match (R-52, R-58). In a friend room, a link to that same room is dropped, and a link to another room is held until the player leaves the room. Only the newest link is held; it lives in memory only, never in device storage, and signing out drops it.
- The server decides as for a typed code (CLAUDE.md, zero trust): an unknown code, a full room, a started match or a ban comes back as the refusal of the `LobbyState` and shows on the lobby entry line (Refusal texts below). A held link sent later than it was tapped can meet a room that has closed meanwhile; that is the `UNKNOWN_CODE` refusal.

## 3. Team setup (FL-2)

- The creator picks the mode, 1v1 or 2v2, and places members into seats: N and S are one team, E and W the other (R-6); X and Y in 1v1 (R-8). Members may ask for a seat by tapping it; the creator decides (R-55).
- Free seats can still be filled by invite from the friends panel. Members who get no seat in 1v1 wait in the lobby until the match ends and see its result.
- Ready: every seat has a ready toggle that only the player in that seat switches, on and off, during team setup. A member without a seat has none (owner decision 2026-11-29, #852 item 12, #279).
- The leader does not press ready: their Start counts as their ready (owner decision 2026-11-29). The screen offers the leader no toggle and shows no ready mark on the leader's seat. The server leaves the leader's seat out of the start check; a `READY` the leader sends anyway is accepted and changes nothing about the start. When leadership passes, the new leader's own mark stops counting as well.
- Start match needs every seat of the mode filled (#268) and every seated player other than the leader ready. Then the match opens with the loading phase (FL-3).
- Ready means the player agrees to this line-up, so any change to the seating clears the ready mark of every seat: the creator places a member (a swap too), adds a member to a seat or removes a seated member, a seated member leaves or disconnects, or the mode changes. Going back to the lobby clears them too, and so does the start, so the next match after FL-5 is readied again. A member without a seat joining or leaving, an invite, a seat request or an emoji keeps them.
- There are no quick messages in the room; members talk with emoji only (#852 item 12).
- The creator can go back to the lobby from team setup; seats are kept.

## 4. What the server decides

- Membership, leadership, seats, the ready mark of each seat, mode, the start and the return to the lobby are server state; the client sends intents only (CLAUDE.md, zero trust).
- Emoji are relayed, not trusted: ownership is checked on every intent.
- A member whose match has not ended cannot join another room or queue (R-58).
- While the `friend_rooms.enabled` flag is off for the player (`docs/admin.md` 5.14), `CREATE`, `JOIN` and `START` are refused `CLOSED`; a custom match already started finishes. The client then hides the room entry and drops a room link instead of holding it.
- Nothing in a custom room grants coins, pass XP, missions, medals or rating (R-55, `docs/economy.md` 2.1).
- Protocol: `LobbyIntent`, `LobbyState`, `LobbyRelay` and `LobbyInvite` (`proto/README.md`). A member's emoji and mute come from their loadout when they create or join the room. The lobby has no actions: `LOBBY_COMMAND_ACT` and the `action` fields are deprecated and unused, and an `ACT` intent is refused like any unknown command. An in-game invite goes only to a friend. A member who disconnects outside a match leaves the room; during a custom match they keep their place until the reconnect grace ends. A seat left by a disconnected or removed player is played by the bot at the casual bot level of the matchmaking config (R-52, R-55).
- Rooms live on the node that created them, and the room code is unique across nodes. A player connected to another node who joins by code is moved to the room's node: the server closes the connection, the client reconnects as after any drop and arrives in the room with its `LobbyState`. In-game invites reach the friend on whichever node they are connected to (`server/README.md`, Cluster).
- The leader adds a member who has no seat to a free seat in team setup or during the match (`ADD`, R-55); during the match the member takes the seat back from the bot. A player outside the room joins it first; a removed player can join again only in the lobby or team setup, because a running match accepts no joins.

### Refusal texts

A refused command comes back as the `LobbyRefusal` of the `LobbyState`, and the screen shows its text. The built-in bundle (`docs/localization.md` 2.4) ships these `az` and `en` texts; a published bundle replaces them from admin, and `tr` and `ru` fall back along `docs/localization.md` 1.2 until translated. A typed code the client refuses before sending (`client/README.md`, `RoomCode`) shows the `UNKNOWN_CODE` text, since no room can have it.

| Refusal | Key | `az` | `en` |
|---|---|---|---|
| `UNAVAILABLE` | `lobby.room.refused.unavailable` | Otaq hazırda əlçatan deyil. Sonra yenidən yoxla | The room is not available right now. Try again later |
| `UNKNOWN_CODE` | `lobby.room.refused.unknown_code` | Bu kodla otaq yoxdur | There is no room with this code |
| `NOT_LEADER` | `lobby.room.refused.not_leader` | Bunu yalnız otaq lideri edə bilər | Only the room leader can do this |
| `SEAT_TAKEN` | `lobby.room.refused.seat_taken` | Bu oturacaq artıq tutulub | This seat is already taken |
| `NOT_IN_LOBBY` | `lobby.room.refused.not_in_lobby` | Bu oyunçu otaqda deyil | This player is not in the room |
| `ALREADY_IN_LOBBY` | `lobby.room.refused.already_in_lobby` | Oyunçu artıq otaqdadır | The player is already in a room |
| `FULL` | `lobby.room.refused.full` | Otaq doludur | The room is full |
| `SEATS_OPEN` | `lobby.room.refused.seats_open` | Matçı başlatmaq üçün bütün oturacaqları doldur | Fill every seat to start the match |
| `STARTED` | `lobby.room.refused.started` | Matç artıq başlayıb | The match has already started |
| `INVALID_SEAT` | `lobby.room.refused.invalid_seat` | Bu oturacaq seçilmiş rejimdə yoxdur | This seat is not in the chosen mode |
| `INVALID_MODE` | `lobby.room.refused.invalid_mode` | Bu rejimi seçmək olmur | This mode cannot be chosen |
| `IN_MATCH` | `lobby.room.refused.in_match` | Oyunçunun bitməmiş matçı var | The player has a match that has not ended |
| `WRONG_PHASE` | `lobby.room.refused.wrong_phase` | Bu, hazırda mümkün deyil | This is not possible right now |
| `BLOCKED` | `lobby.room.refused.blocked` | Bu oyunçunu dəvət etmək olmur | This player cannot be invited |
| `NOT_FRIEND` | `lobby.room.refused.not_friend` | Yalnız dostları dəvət etmək olar | Only friends can be invited |
| `NOT_READY` | `lobby.room.refused.not_ready` | Matçı başlatmaq üçün hamı hazır olmalıdır | Everyone must be ready to start the match |
| `NOT_SEATED` | `lobby.room.refused.not_seated` | Hazır olmaq üçün oturacaqda olmalısan | Take a seat to get ready |
| `CLOSED` | `lobby.room.refused.closed` | Dost otaqları hələlik bağlıdır. Casual və reytinq matçları açıqdır | Friend rooms are closed for now. Casual and ranked matches stay open |
| `RANKED_BAN` | `lobby.room.refused.ranked_ban` | Reytinq oyunlarından ban olunmusan, ona görə custom otaqlar sənin üçün bağlıdır. Casual matçlar açıqdır | You are banned from ranked play, so custom rooms are closed for you. Casual matches stay open |
| Any other refusal, including the deprecated `UNKNOWN_ACTION` | `notice.generic` | Nəsə alınmadı. Yenidən cəhd et | Something went wrong. Try again |

## 5. Decisions and open items

- Decided 2026-11-29 (#852 item 12, #279): every seat has a ready toggle and the creator starts only when every other seated player is ready; the creator's Start counts as their own ready (3); the room has no quick messages, only emoji.
- Decided 2026-11-29: the room link is `hypedomino://room/<CODE>` (2, Room link); https App Links and Universal Links wait for a web domain.
- Decided 2026-12-05 (#852 tenth set item 3): the https invite link is `https://<domain>/r/<CODE>` with Android App Links and iOS Universal Links; the domain is set later in config (2, Room link). Open: the domain, the Apple team id and the signing certificate fingerprints for the server variables.
- Decided 2026-11-12, replacing the 2026-10-28 decision on lobby actions: the lobby has no 3D characters and no actions, and the `action` cosmetic type is removed (`docs/cosmetics.md`). Members show as avatars with frames.
- Decided 2026-10-28: no bot seats in custom matches. A 2v2 needs four players; with fewer, the room plays 1v1.
