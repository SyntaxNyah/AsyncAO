# Step 3b: today's behaviour

What tabs, the pinned tab, the theme editor preview, replay and export do at build `1363d890`
(2026-12-15), before any step 3b work. Requirement 42 of `docs/STEP3B_REQUIREMENTS.md`: every line
here still holds when step 3b is done, unless the requirements change it; those lines say which
requirement replaces them. The test that pins a line is named after it where one exists.

## Tabs

- A tab is created when a dial succeeds (`connectWith` → `allocateTab`); while dialling, the lobby shows
  Connecting with Cancel and the session is untouched (#115).
- The tab limit is the `TabCap` setting, default 6, from 1 to 99. Dead tabs whose connection is gone do not
  count, and opening a tab removes them first (`allocateTab`). At the limit, the lobby says "N tabs max — close
  one first". `TestTabCap`.
- Clicking a background chip switches to it. Clicking the active chip parks it and shows the lobby while it
  stays connected; connecting from there opens another tab.
- The right end of a background chip closes it, after a confirm unless "Instant disconnect" is on or the tab is
  dead. The confirm survives the tab moving or closing while it is open. `TestRequestCloseTabConfirms`,
  `TestConfirmPendingCloseTabByPointer`, `TestConfirmPendingCloseTabDropsStale`.
- Chips can be dragged to reorder; the active tab stays the same session. `TestMoveTab`.
- Ctrl+click cycles a chip's colour. The colour belongs to the server address, so two tabs on one server share
  it. (Changed by requirement 30: the colour belongs to the tab.)
- A chip shows the server name, cut to a maximum length, with "· player N" for an added player; a background
  chip adds its unread count, or ✕ when it is dead. (Changed by 9 and J8: character and area.)
- The tab strip follows the theme: a theme rect, a recorded placement, or docked; the Edit Layout editor can move
  it.
- The tab bar is inert while the disconnect dialog or the close confirm is open. `TestTabBarInertUnderDialog`.
- "Restore tabs" (setting, or the launch flag after a device loss) reopens the tabs open at the last shutdown.
  `TestCollectOpenTabs`. (Extended by 33: added players are asked for again.)
- The tab strip and every per-tab label draw without allocating (chip labels are memoised).

## Switching tabs

- Switching parks the active tab: its room and message raster are dropped, then its whole state is copied into
  its `courtTab`. The next tab's state is copied in, and its room is rebuilt without the fresh-entry resets, so
  its iniswap, emote and `/pos` survive (`TestTabParkActivateRoundTrip`, #141 fixed in `1363d890`). (Changed by
  step 1: no copy, the tab and App share the state; and by step 2: the room is kept, hidden, and shown again with
  the latest message settled, `TestABackgroundTabKeepsItsRoom`. Panels and the evidence box are no longer reset
  on the way back.)
- The returning tab's unread count goes to zero; its theme binding comes back with it
  (`ensureThemeForSession`); the asset folders of its origin are registered again (`applyFolders`).
- Warnings and field undo histories are cleared on a switch, as they belong to a session.
- The shared log caches can never show the previous tab's lines, even on a quick A→B→A
  (`logViewEpoch`). `TestTabSwitchNoLogCrossover`.
- The stage scenery is re-bound per tab, so the old tab's background never shows. `TestBuildRoomRebindsSceneryPerTab`.
- The A/M button flips between areas and music only, as AO2's does; from the player list it goes to areas (#84,
  not part of this work).

## Background tabs

- Every background tab's connection is drained each frame, at most a fixed number of packets per tab
  (`tabPumpBudget`), in `Frame` and in `Background` (minimized). Its keepalive keeps running.
- Background events are applied by `routeBackgroundEvent` (`TestTabBackgroundRouting`):
  - IC messages go into its IC log (capped), its transcript, unread +1; friend and callword alerts fire with the
    server's name; the player's own echo clears a pending send.
  - OOC lines go into its OOC log and transcript; unread +1 only with "Notify on OOC"; OOC callwords only with
    that setting, never for an area list.
  - Mod calls go into its OOC log, unread +1, a mod-call notification, and the recent IC context is saved as a
    clip.
  - A background change is remembered for the server; a wiping one clears the tab's WT/CE splash, testimony badge
    and shown evidence. (Step 2: the testimony badge is kept by the session, so RT packets in the background now
    turn it on and off too, `TestSessionTracksTheTestimonyBadge`.)
  - A position change (KFO-family servers move you with an area change) is tracked.
  - Commands, settings and player lists mark the command hints stale.
  - An added player granted on that server opens its own tab.
  - A disconnect (kick, ban, close) marks the tab dead with the reason and writes it to its OOC log.
- (Changed by step 3: background tabs follow the same rules as the tab in front, `handleTabEvent`. They now drop
  ignored players' IC and OOC, log songs, server notices, mutes, logins and case calls, keep the roster's showname
  and pair caches, and name speakers through their own server's char.ini; `tabevents_test.go`.)
- A background tab plays nothing, except the music stream it owns with "Music across tabs" on.
- A background tab's connection that closes marks it dead with the reason; it is never reconnected
  (`TestParkedTabDeathArmsWithoutActiveModal`). (Changed by 24.)

## Coming back to a dead tab

- Died while in court: the courtroom is rebuilt and frozen under the disconnect dialog with the stored reason,
  with its audio stopped. `TestActivateDeadInCourtTabOpensDialog`.
- Died before court: the tab is torn down and the lobby says "<server> disconnected while backgrounded".

## Losing the active connection

- A drop freezes the live courtroom under the disconnect dialog (Back to lobby, Reconnect); with no room it goes
  to the lobby. `TestHandleInvoluntaryDropFreezesALiveCourtroom`, `TestHandleInvoluntaryDropWithNoRoomGoesToLobby`.
- Leaving on purpose goes straight to the lobby. `TestVoluntaryDisconnectGoesToLobby`.
- Kicks and bans show "Kicked: …" / "Banned: …" and never reconnect automatically. `TestFriendlyDisconnectReason`.
- Automatic reconnect retries from the lobby with growing delays and never gives up; it is suppressed away from
  the lobby. `TestAutoReconnectRetriesFromLobbyNeverGivesUp`, `TestAutoReconnectSuppressedOffLobby`.
  (Replaced in step 6: the App-level lobby countdown is gone; every tab's connection owns its retry schedule and
  reconnects in place, including while minimized. The settings toggle updates open connections.)
- It is not polled while minimized: a drop while minimized waits for the window to come back. (Changed by 16.)
- Reconnect from the dialog dials again with the same server and name. `TestReconnectFromDialogRedials`.
- Esc closes the dialog to the lobby. `TestEscClosesDisconnectDialogToLobby`.

## Music

- One music stream. With "Music across tabs" off, parking ducks it to silence and it keeps playing; coming back
  un-ducks it, so it is heard where it would be by now. `TestMusicTabDuckOnPark`, `TestMusicResumeDuckDecision`.
- With "Music across tabs" on, the stream keeps playing and follows its owner's track changes from the
  background. The owner is a server address (`musicOwnerKey`), so a second tab on the same server counts as the
  owner too. (Changed by 20 and J2.)
- A track still downloading is awaited; the await is dropped on park and on stop, and times out.
  `TestMusicAwaitDeliverySettles`, `TestMusicAwaitClearedOnParkAndStop`, `TestMusicAwaitTimeoutReleases`,
  `TestSettleAwaitTimeoutDecision`.
- Turning "Music across tabs" off while a stream is ducked releases it. `TestMusicAcrossTabsToggleUnwedges`.
- Closing a background tab stops a ducked stream (it can't tell whose it is), unless the active tab awaits a
  track. `TestCloseParkedTabStopsOrphanStream`, `TestCloseParkedTabPreservesActiveAwait`.
- The message duck (music lowered while someone talks) is cleared before volumes on park.
  `TestParkClearsMessageDuckBeforeVolumes`, `TestRederiveMessageDuckClearsStale`.

## The pinned tab

- Right-click a background chip pins it; right-click again unpins. Dragging a background chip below the strip
  tears it off and pins it. `TestTabTearOffToSplit`.
- The pinned tab draws in a movable, resizable floating window (`clientWin`): default size centred until first
  placed, never smaller than its minimum, kept 8 px inside the client window and clamped back in when the client
  window shrinks; its place and size are remembered when a drag or resize ends.
- The window shows the pinned tab's stage (its own room on `NopAudio` and its own viewport), its IC log and an IC
  input; or, in full mode, the full themed courtroom of that tab. It can zoom and pan its stage.
  `TestClientViewSrcZoom`, `TestClientZoomWheel`, `TestRenderFullClientTextureRestores`.
- Sending from its input sends on the pinned tab's connection with its character and choices.
  `TestSendICSplitTargetsPinnedSession`.
- Clicking the control button swaps the pinned tab and the active tab. `TestControlPinnedClientSwaps`,
  `TestClientControlClick`.
- The pinned tab plays no sound; shake and flash still show.
- If the pinned tab drops, "Pinned server <name> disconnected: <reason>" is shown and the window closes.
- Closing the pinned tab unpins it first. `TestConfirmPendingCloseTabRunsClearSplit`.
- Ignored players are not filtered in the pinned window's stage. (Changed by step 2: the pinned window shows its
  tab's own room, silent, filtered by that tab's server's ignore list, `TestThePinnedWindowUsesTheTabsOwnRoom`; its
  char.ini lookups use its own server instead of the active tab's.)

## Several players on one connection

- "+ player" shows on the tab strip only when the active tab's server announces `several_players` and is ready.
- A granted player opens its own tab at once, with the connection's login (no login of its own), its own session
  and the server's settings. `TestASecondPlayerGetsItsOwnTab`, `TestASecondPlayerKeepsOtherServersApart`.
- With no room for a tab, the request is refused before asking, and a grant that arrives after the tabs filled up
  is closed again. `TestASecondPlayerNeedsRoomForATab`.
- Closing the first player's tab ends the added players; the close confirm says so.

## Theme editor preview

- A canned offline demo courtroom that owns the screen; it swaps its own session in for its pass and puts the
  live one back. It opens no network connection and probes no assets. `TestPreviewKeepsNetworkClosed`,
  `TestEditorPreviewProbesNothing`.
- It does not take the primary tab's char.ini result. `TestThePreviewPassDoesNotEatThePrimarysCharINI`.
- It ignores key and click storms, refuses theme changes while shown, and freezes under Reduce motion.
- Leaving it frees the demo's chat textures and restores the selection. `TestLeavingPreviewFreesTheDemosChatTextures`,
  `TestBothDoorsLeavePreviewWithTheSelectionRestored`.
- A closed preview costs one nil pointer. `TestClosedPreviewCostsOneNilPointer`.

## Replay, scene maker and exports

- The replay player and the scene maker build their own room (`newRoom`) from recorded messages and play sound
  through the normal audio with the volume settings.
- GIF, WebP and comic exports build a room stepped by the export's own clock and draw it off screen; the themed
  chatbox of an export uses the same rect resolution as the live one.

## Numbers (requirement 54 to 57)

Measured on the maintainer's machine (AMD Ryzen 7 5800X3D, Windows 11, Go 1.27.5) at `1363d890`, six runs
each; the raw output is `docs/step3b/baseline-1363d890.txt`, for `benchstat` against later runs.

| Benchmark | Time | Memory | Allocations |
|---|---|---|---|
| `BenchmarkRenderFrame` (render) | 283.6 µs ± 4% | 0 | 0 |
| `BenchmarkFrameIdle` | 235.9 µs ± 2% | 8.5 B | 0 |
| `BenchmarkBackgroundIdle` | 470.5 ns ± 1% | 0 | 0 |
| `BenchmarkFrameBusyBackgroundTabs` (55) | 239.0 µs ± 1% | 70.4 KiB | 941 |
| `BenchmarkTabSwitch` (56) | 175.8 µs ± 1% | 2.6 KiB | 25 |
| `BenchmarkBusyTabsMemory` (57) | heap in use 9.0 MiB ± 22% | | |

- 55: five busy background tabs cost the active frame 1.3% (239.0 against 235.9 µs); the limit is 10%.
- 56 and 57 are measured without a screen: the switch benchmark ends on the frame after the switch (its tabs have
  no court, so it shows character select), and the memory benchmark counts the Go heap only. Graphics memory and
  the time until a stage is complete need the real client on real servers and are measured there before the work
  is called done.
