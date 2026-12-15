# Step 3b requirements: one session per tab, and the scene

Version 4: reviewed by a reader without code knowledge, then decided by the maintainer on
2026-12-15.

What AsyncAO must do once step 3b is finished. Part 1 says what the player sees; part 2 says
what the code must allow (rules for building it); part 3 gives the numbers to check against.
Unless a requirement says otherwise, today's behaviour stays: "today" means build `c18cda88`
(AsyncAO `v2.3.0-devel`, 2026-12-15).

## Words

- **Tab**: one connection to one game server, shown as a chip in the tab bar.
- **Active tab**: the tab on screen. The others are **background tabs**.
- **Pinned tab**: one background tab shown in a movable, resizable floating window over the
  active tab (the pinned pane), with its own stage, log and chat box. Only one tab can be
  pinned.
- **Stage**: the picture of the courtroom: background, desk, characters, chat box, effects.
- **IC / OOC**: in-character chat (spoken in the courtroom) and out-of-character chat.
- **Callword**: a word the player chose that alerts them when someone says it.
- **Mod call**: a player asking the server's moderators for help; moderators get an alert.
- **Iniswap**: playing a character using another character's look.
- **Transcript**: the optional log file the client writes for each session.
- **Music owner**: the tab whose server chose the track that is playing.
- **Server families**: AO2, KFO and DRO servers differ in small rules about positions and
  scenes.

Bugs named here: #141, the player's position resets when switching tabs (fixed on its own);
#115, connecting to a dead server froze the window (fixed). #84, the A/M button forgets that
the player list was open, was named here too, but it does not come from tabs: the button flips
between areas and music only, as AO2's does, so it is not part of this work.

# Part 1: what the player sees

## A. Switching tabs

1. A tab belongs to one server connection from the moment the connection is made until the
   tab is closed. While connecting, the lobby shows "Connecting" with Cancel, and no tab
   exists yet.
2. Switching away from a tab and back keeps everything the player set or typed in it:
   - their position, character, iniswap and selected emote;
   - drafts in the IC, OOC and private-message boxes, and their sent-message history;
   - the choices for the next message (colour, text effects, pre-animation, flip, shouts,
     sound);
   - which panels and lists are open and where each is scrolled;
   - the IC log, the OOC log and private-message threads;
   - prompts the server opened (login, password) and the player's input in them.
3. What a switch may change, and nothing else:
   - the stage of the tab being left stops; on return it is shown as in 4;
   - the music, as section C says;
   - the returning tab's unread count goes to zero;
   - which chat box has the keyboard (the active tab's IC box, unless the pinned pane's box
     was clicked).
4. On return the stage shows the room as it is now: the current background, desk and
   positions, each character on their resting sprite, and the last message's text fully
   shown. Effects that last (a changed background, an overlay, a testimony banner) are
   shown; one-off effects (screen shake, flash, shouts, sounds) are not replayed.
5. A message that was still typing out when the player switched away is finished in the log
   and transcript. On return it is shown complete (as in 4).
6. Returning to a tab never shows, even for one frame, another tab's stage, log, names or
   characters.
7. Actions in one tab do not change another tab, except the per-server memory in 8.
8. Some things are remembered per server and outlive the tab (for example the last
   background seen there). They are kept by the server's address as the player entered it.
   With two tabs on the same server, the last change wins.
9. Two tabs on the same server are allowed (section J). Their chips show the character name
   and the area after the server name. (Decided 2026-12-15.)

## B. Background tabs

10. A background tab stays connected and keeps its logs, players, area, music track and
    position up to date, the same as if it were active.
11. Background and active tabs log, write transcripts and alert in the same way. The only
    difference is that the active tab counts no unread messages.
12. A background tab counts unread IC messages from other players on its chip. OOC messages
    count only if the player turned that on (servers post automatic OOC messages). On
    return, the log marks where the unread messages start. (Decided 2026-12-15.)
13. Friend alerts, callword alerts and mod calls work from every tab and name the server and
    the tab's character. A mod call also saves the recent IC context, as it does today.
14. Server prompts in a background tab (login, password) wait until the tab is opened.
    Server moves (area change, position change) apply at once.
15. The pinned tab counts as a background tab for 10 to 14, except that it is on screen, so
    it counts no unread messages.
16. Background tabs keep running when the window is minimized or loses focus. Alerts from
    any tab work then too, and so does reconnecting (24, 27), for every tab. (Decided
    2026-12-15; today a drop while minimized waits for the window to come back.)

## C. Sound

17. The pinned pane plays no sound effects, blips or shouts. Background tabs play none
    either. Alert sounds (friend, callword, mod call) play from any tab.
18. Only one music track is heard at a time.
19. With "Music across tabs" off: the active tab's track plays; a tab's track goes silent
    while it is in the background and, on return, is heard where it would be by now, as if
    it had kept playing (today's behaviour). It starts over only if the music had to change
    meanwhile. (Decided 2026-12-15.)
20. With "Music across tabs" on: the track keeps playing across switches and follows its
    owner's changes. Only the active tab can become the owner: a background tab's server
    starting a track does not take over the music. (Decided 2026-12-15.)
21. When the owner is closed or disconnects, its track stops, and the active tab's own track
    starts, if it has one.
22. Turning "Music across tabs" on or off takes effect at once, by the rules above.

## D. Losing a connection

23. If the active tab drops, the player sees why over the frozen courtroom (a message that
    was typing out is shown complete) and can reconnect or go back to the lobby. Automatic
    reconnecting follows the setting.
24. If a background tab drops, nothing pops up over the active tab. It reconnects by itself,
    following the same automatic-reconnect setting as the active tab, and its chip shows
    "reconnecting" meanwhile. If it cannot reconnect, its chip shows ✕, the reason is
    written into its OOC log, and the reason is shown when the player opens it. (Decided
    2026-12-15.)
25. Kicks and bans are told apart from other drops ("Kicked: …", "Banned: …"), and never
    reconnect automatically, in any tab.
26. If the pinned tab drops, the player is told on screen which server and why, the pane
    closes, and the tab stays as a background tab, reconnecting as in 24.
27. Reconnecting a tab, automatically or by the player, keeps its logs, drafts, position
    and choices, and writes a "reconnected" line into its log.
28. A disconnected tab keeps its logs readable until the player closes it. Opening a new
    tab removes disconnected tabs first (today's behaviour).

## E. Opening, closing and many tabs

29. The number of tabs is limited by a setting (default 6, from 1 to 99). Disconnected tabs
    do not count. Reconnecting a tab in place does not count as a new tab. Lowering the limit
    keeps the tabs that are open and blocks new ones until the count is under it.
30. Tabs can be reordered, coloured and renamed, and dragged off the bar to pin them. The
    player can swap the pinned tab and the active tab. The colour belongs to the tab, so two
    tabs on one server can have different colours. (Decided 2026-12-15; today it belongs to
    the server address.)
31. Closing a tab stops its music if it owns the track (then 21), closes its transcript, and
    frees everything it held; only the per-server memory (8) and files on disk remain.
32. After closing the active tab, the client shows the tab that was active before it, or the
    lobby if there is none. It never shows a half-built screen.
33. "Restore tabs" reopens the tabs open at the last shutdown, as today, including added
    players: after the first player is back, each added player is asked for again with `AP`,
    in the old order. (Decided 2026-12-15.)

## F. The pinned tab

34. The pinned pane shows the pinned tab's live stage, log and chat box.
35. Sending from the pinned pane's chat box sends to the pinned tab's server, with that tab's
    character, position and choices.
36. Pinning and unpinning a tab change nothing in that tab's state.
37. The pinned pane stays a movable, resizable floating window, as today; how it behaves
    when the client window is resized is written down before the work starts and kept.
    (Decided 2026-12-15.)

## G. Rooms without a connection

38. The theme editor's preview shows a canned demo courtroom. It is not a tab, has no
    connection, plays no sound, and cannot change any tab.
39. The replay player, the scene maker and exports show stages without a connection. They
    cannot change any tab. Their sound follows today's behaviour and the volume settings.

## H. What the stage shows

40. A message looks the same on the live stage, in the pinned pane, the replay player, the
    scene maker, exports and the editor preview, at the same size: checked by comparing
    pictures of a fixed set of reference messages.
41. Messages in one tab are shown in the order they arrive.

## I. Nothing lost

42. Every behaviour of tabs, the pinned tab, the preview, replay and export that works today
    still works, unless this document changes it. A list of today's behaviours is written
    before the work starts and checked at the end.

## J. The same server twice

Two ways exist. **Separate connections**: the player opens the server again from the lobby;
each tab has its own connection, login and reconnect. **Several players on one connection**
(Akashi's `several_players`, the `AP` packet): one connection carries several players, each
with its own tab, character, area and names; the login, moderator rights, mutes and address
belong to the connection and count for all of them. Akashi counts both kinds toward its limit
of players per address.

J1. Each player is its own tab with its own state, as sections A to F say, whichever way it
    was opened.
J2. The music owner is a tab, never a server address: a second tab on the same server is a
    different tab and cannot take over the music while in the background (decision 20).
J3. A message the server sends to every player on one connection reaches each of their tabs
    and is logged in each, but plays its alert sound, saves its mod-call clip and shows its
    notification once per connection.
J4. When a connection with several players drops, all of them drop. Reconnecting (by the
    setting, or by the player) connects the first player again, then asks for each added
    player again; every tab keeps its own state as in 27. If the server refuses an added
    player on reconnect, that tab shows the server's reason and ✕.
J5. A kick or ban sent to the connection ends every player on it, and none of them
    reconnects automatically (25).
J6. Closing the first player's tab ends the added players on that connection, because the
    server ties the connection to its first player. The client asks before closing it, naming
    the tabs that will close.
J7. Logging in is done once per connection; added players have the same rights and never
    log in themselves.
J8. An added player's chip shows the character and the area, like two separate connections
    (9), instead of "· player N".
J9. Adding a player counts as opening a tab for the tab limit (29). When the server refuses,
    the player sees the server's reason.

# Part 2: rules for building it

43. A tab's state is never copied to show it, draw it, or send from it; the pinned pane and
    the preview work on their tab directly. (Today's copying was thought to cause #141, #84
    and the suspected bug 4; it causes none of them.)
44. One written list says which state belongs to a tab and which to the whole app (settings,
    friends, volumes, window, font zooms, theme library, media caches). The list is part of
    the work and lives in the code's documentation.
45. One set of code decides what a message does to a tab's logs, transcript, unread count
    and alerts, whether the tab is active or not. (Today there are two copies.)
46. What the stage shows is described by one value, the scene, that the message logic
    produces. The drawing code reads only the scene and cannot change the message logic or
    a tab.
47. The rules for what a message puts on stage (positions, pairs, desks, backgrounds, shouts,
    effects, the server-family differences) can be tested without a window or graphics card.
48. A tab's behaviour (receiving messages, logs, unread counts, disconnects, sending) can be
    tested without a window.
49. The scene and the message logic run on the main loop, in message order.
50. The work done for background tabs in one frame has a fixed limit (today: a set number of
    packets per tab per frame).
51. A background tab other than the pinned one holds no images or rendered text in graphics
    memory. The shared texture cache may keep images a background tab used until the cache
    evicts them. (Decided 2026-12-15.)
52. Drawing a frame allocates no memory, as today.
53. The work is done in steps; after each step the client works and all checks pass.
53a. A tab's session stands for one player, not one connection. The connection (socket,
    login, keepalive, reconnect, closing) is its own part, shared by the players on it, as
    Akashi splits `ClientPerson` from `ClientIdentity`.

# Part 3: numbers

Measured on the maintainer's machine (AMD Ryzen 7 5800X3D, Windows 11) at build `c18cda88`,
before any 3b work, and written into this section. The finished work must not be worse.

54. `BenchmarkRenderFrame`, `BenchmarkFrameIdle` and `BenchmarkBackgroundIdle`: no slower
    and still no allocations.
55. A new benchmark, one active tab and five background tabs each receiving 20 IC messages a
    second: the active tab's frame time no more than 10% above its frame time with no
    background tabs. Today's figure is measured first.
56. Time from clicking a tab to its stage being complete on screen, with assets in the disk
    cache: no longer than today's, measured with three tabs.
57. Memory with six tabs open for 30 minutes on busy servers: process memory and graphics
    memory no higher than today's.

# Decisions (2026-12-15)

- Background tabs reconnect by themselves, by the same setting, never after a kick or ban
  (24, 25).
- The log marks where missed messages start (12).
- Two connections to one server show the character and the area on their chips (9).
- With "Music across tabs" on, only the active tab can take over the music (20).
- The pinned tab stays a floating window (37); music with "Music across tabs" off works as
  today (19); every tab may reconnect while the window is minimized (16); the shared texture
  cache may keep a background tab's images (51); colour is per tab (30); "Restore tabs"
  asks for added players again (33).
- Section J (the same server twice) added; added players' chips show the character and area
  too (J8).
