# AsyncAO functionality checklist

Manual QA checklist for the client (`bin/asyncao.exe`). Tick `[x]` when a step works; note the build/commit and any
failure next to the item. Built from the running client and `docs/FEATURES.md`.

## 1. Start-up, window and menus

- [ ] Launch `bin/asyncao.exe`; the main window opens, is responsive and has no console (release build).
- [ ] Window title shows the build version; the menu bar shows **Servers, View, Window, Extras, Help**.
- [ ] Move, resize, maximise, minimise and restore the window; the layout survives and content redraws.
- [ ] The client remembers its window position/size and restores it on the next launch.
- [ ] Open each menu; items enable/disable in the right screens; clicking outside closes it.
- [ ] `View` and `Window` options work (fullscreen, UI scaling, overlay/chrome visibility).
- [ ] `Extras` opens the extra tools/panels listed below.
- [ ] `Help` opens help/about/changelog/server help pages and closes cleanly.
- [ ] Quit confirm works (with and without “Don't ask again”); the process exits cleanly.

## 2. Server list / lobby

- [ ] Server list loads from the master list; search, filtering, sort and “show old/legacy” behave.
- [ ] Saved/favourite servers persist across restarts.
- [ ] Connect by address accepts `host:port`, `ws://…` and `wss://…`; an invalid address shows a clear error.
- [ ] Connecting shows “Joining …” and can be stopped with Escape / the button; nothing is torn down while dialling.
- [ ] A failed dial shows a readable error in the lobby and does not leave a dead tab.
- [ ] Double-click/Enter/Join connects and moves to character select; joining a server already open switches to its tab.
- [ ] The lobby red strip shows connection errors/refusals/removal notices, with working Close / Join again.
- [ ] Server list redraws correctly at the current window size and UI scale.

## 3. Character select and Wardrobe

- [ ] Character list loads; search filters by name; “Show taken” and sort order work.
- [ ] Character icons load; hovering/selection shows the selected character; preview text and layout fit.
- [ ] Picking a character joins the courtroom; the picked character and showname show in the courtroom.
- [ ] The Wardrobe sidebar shows Characters, Iniswaps and My Folders with counts.
- [ ] Creating, renaming and deleting folders works; favourites can be added/removed and persist.
- [ ] Iniswaps list shows and selecting one updates the character look.
- [ ] **Spectate** enters the room without a character; **Privacy** opens its options; **Disconnect** leaves cleanly.
- [ ] Character select survives resizing and the UI scale at the current setting.

## 4. Courtroom: chat and message display

- [ ] IC chat sends with Enter; own echo confirms delivery; the input clears after the server echo.
- [ ] Showname, IC colour, preanim, flip, sound, shout, evidence and effects choices are sent correctly.
- [ ] OOC chat sends and shows in the OOC log with the chosen OOC name; `/` commands reach the server.
- [ ] Plus/private messages (PM threads) open and receive replies; the thread list is usable.
- [ ] Links in chat are detected/opened; Copy/edit context actions work.
- [ ] Typewriter speed, catch-up and blip timing match settings; the first line completes when skipped.
- [ ] Long messages wrap, scroll, and keep the log tail pinned unless the user scrolls up.
- [ ] The IC/OOC/area logs cap and scroll correctly; clear-log and transcript options work.
- [ ] Message queue/backlog shows/handles bursts; shouting and catch-up behave per settings.
- [ ] The chatbox shows the theme skin (or the flat fallback) and selected text colours.

## 5. Courtroom: scene, sprites and effects

- [ ] Background, desk and position load for the current area; `/bg`, `/pos` and `/area` update the stage.
- [ ] Speaker sprites use the current emote; idle/talk/preanim transitions play.
- [ ] Pairing works: pair partner placement, flip and order; un-pair clears it.
- [ ] Witness/testimony and cross-examination splashes show and clear; the Testimony badge behaves.
- [ ] Penalty bars show and animate on HP changes; judge row shows/hides per position and server.
- [ ] Shouts (including custom shouts from char.ini) play with art/sound and follow the queue setting.
- [ ] Screen realisation, screenshake and frame-synced SFX/flash/shake work; Reduce motion suppresses them.
- [ ] Zoom/speedline emotes show the correct speedlines and hide the desk/pair as expected.
- [ ] Desk mods, additive text and server-family (AO2/KFO/DRO) behaviour match the spec.
- [ ] Cold-load modes (hold previous / show nothing / hold message), missing-sprite placeholder and self-heal work.
- [ ] Live-scene eviction/reload does not leave the stage black or stale.

## 6. Evidence, roster and court tools

- [ ] Evidence list/grid/inspector loads; add, edit, delete and present work; the icon-size slider works.
- [ ] Evidence image browsing picks local/server images; “Stream from server” toggles the source.
- [ ] Incoming edits show the keep-mine/accept-theirs compare; swap-while-editing asks before discarding.
- [ ] Presented evidence pops the image and logs the line; the evidence popup closes/reset correctly.
- [ ] Player list/roster loads; area list shows statuses, locks, spectators and CM column.
- [ ] Following a player or jumping to an area works; area history/back works.
- [ ] Mod dashboard/CM panel: target selection, ban/kick/mute, reason chips/durations and audit log work.
- [ ] Server clocks/timers show, start/pause and clear correctly.

## 7. Music, sound and volumes

- [ ] Music plays when the server announces a track; volume follows master/music settings and per-server profiles.
- [ ] `/stop` and the M keyboard/menu stop silence the track and clear Now Playing.
- [ ] Track changes crossfade/sync/loop as configured; loop points (sidecar/DRO/folder ini) work.
- [ ] One track plays at a time; “Music across tabs” off isolates tabs and resumes on return where it would be.
- [ ] “Music across tabs” on lets the active tab take over and lets the owner continue in the background.
- [ ] Closing a tab that owns music stops it or hands off to the active tab; other tabs’ music is untouched.
- [ ] Streaming off stops fetching/playing; turning it back on resumes on the next track/room entry.
- [ ] SFX, blips, shout sounds, alerts (friend/callword/modcall) and message ducking work independently.
- [ ] Mute chips/levels persist as intended; disabled audio devices do not crash the client.

## 8. Tabs, chips, pinned window and reconnect

- [ ] Opening a second server adds a tab; the active chip highlights; the tab limit blocks extra tabs with a clear message.
- [ ] Two tabs on the same server work; chips show server, character and area (no “player N” suffix).
- [ ] Unread counts show on background chips; opening a tab clears its unread and marks where missed lines start.
- [ ] Ctrl+click cycles a tab's colour; two tabs on the same server colour independently.
- [ ] Shift+click a chip opens Rename; confirming changes the label (char/area remain); blank restores the automatic label.
- [ ] Drag a chip to reorder; active tab stays the same session and remains active after the move.
- [ ] Drag a background chip down to tear it off and pin it; right-click toggles pin/unpin; the split pane works.
- [ ] The pinned pane shows its own live stage/log/chat; sending there targets the pinned session, not the active one.
- [ ] Swap pinned/active control works; closing a pinned tab unpins it first.
- [ ] Background tabs keep logging/transcript/roster state and send alerts (friend/callword/modcall once per packet).
- [ ] Closing a tab confirms and names any added-player tabs that close with it (first player).
- [ ] Closing a background tab releases its room, transcript and cached graphics; dead tabs are reaped on new opens.
- [ ] Kicked/banned tabs show the reason and ✕ and never auto-reconnect.
- [ ] A dropped auto-reconnect tab shows “(reconnecting)”, reconnects in place, restores character/position/drafts/logs and writes a reconnected line.
- [ ] Reconnect replays pending AP requests; a refused added-player tab ends as a dead chip with the server reason, not a closed lobby return.
- [ ] Active reconnect keeps the frozen courtroom on screen instead of flashing character select while handshaking.
- [ ] Auto-reconnect off returns to the lobby/dialog with Reconnect/Back to lobby; the settings toggle applies to open connections too.
- [ ] Closing the active tab/last tab shows the lobby or previous tab as expected, never a half-built screen.

## 9. Themed UI and layout

- [ ] AO2 themes load with the expected design/canvas scaling, letterboxing and element layout.
- [ ] Theme editor opens, previews a canned demo room, edits elements/fonts/colours, saves and exits cleanly.
- [ ] Theme import/export/bundle tools work; copied themes remain editable without touching the original.
- [ ] Layout editors (themed elements, classic slots, toolbox pieces, floating panels) move/resize elements and persist.
- [ ] The tab strip follows the theme rect / recorded placement / docked fallback and can be moved by the editor.
- [ ] Theme errors/fallbacks show a clear chip/report; missing art uses the fallback or placeholder.
- [ ] Font selection/fallback/emoji rendering covers mixed text, CJK and emoji; zooming text keeps glyphs sharp.

## 10. Settings

- [ ] General: window/display, tab cap, restore tabs, update/release options, quit confirm, reduce motion.
- [ ] Audio & Chat: volumes, mute, ducking, alerts, toasts, message timing, notification/alert options.
- [ ] Assets: formats/learned behaviour, extra asset hosts, folders, caches, disk cache size/clear.
- [ ] Power user: renderer/frame pacing, cold-load modes, sprite caps, budgets, timings, resets with two-click confirm.
- [ ] Data: settings export/import, presets (save/apply/delete), reset, config location/portable behaviour.
- [ ] Settings search jumps to the right tab; every change applies live or is marked restart-applied.
- [ ] Closing Settings leaves the current screen/session unchanged.

## 11. Local assets, studio and extras

- [ ] Local asset folders/.zip packs layer over server assets; stopped folders and invalid packs report clearly.
- [ ] Adding/removing/rechecking folders applies without restart; local pack changes re-check on focus.
- [ ] Log browser lists sessions/files, filters, searches, copies and exports clips.
- [ ] Replay records/plays a session with controls; scene maker builds/previews scenes and saves.
- [ ] GIF, WebP and comic exports run off-thread, show progress, cancel/finish cleanly and open the result.
- [ ] Jukebox loads local/URL music, playlists, search and playback controls work; notebook/knowledge panels work.
- [ ] Content report/package tools produce the expected report and bundle.
- [ ] Debug panel shows packet inspector/debug log/worker/cache/perf sections; F3 perf HUD toggles.
- [ ] Desktop notifications, clipboard copy, file reveal/open URL, proxy settings and update checks behave as configured.

## 12. Input, accessibility and performance

- [ ] Hotkeys work while focused in chat and in the courtroom; hotkey cheat sheet matches the bindings.
- [ ] Command hints/autocomplete, palette, emoji picker and context menus route the pointer/keyboard correctly.
- [ ] Click/drag/scroll capture is correct in panels, logs, scrollbars and popovers; wheel does not fall through.
- [ ] Keyboard-only navigation reaches the main controls; Esc peels one layer at a time.
- [ ] Reduced motion, font zoom, UI scale and screen size changes redraw cleanly.
- [ ] Idle screen stops redrawing at the configured idle rate; input wakes it instantly.
- [ ] Busy/background tabs stay bounded; the active courtroom remains responsive with several tabs open.


