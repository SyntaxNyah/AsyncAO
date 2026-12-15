# `internal/tabs` — where state lives

`tabs` is the set of open tabs: the ordered `tab.Tab` values, the active tab,
the pinned tab, the connections, the tab limit and `tabs.Music`. This file is
the state ownership table for the whole client: it says which object owns which
piece of state, so no piece is copied between tabs or kept in two places.

The table below is the source of truth for where each piece of state lives.

| State | Per player-tab (`tab.Tab`, `ui.tabScreen`) | Per connection (`connection.Connection`) | Per server, remembered (`config.Prefs`, keyed by address) | App-wide |
|---|---|---|---|---|
| Socket, keepalive, reconnect attempts, end reason | | yes | | |
| Login, moderator rights, connection mute, HDID | | yes | auto-login credentials | |
| Players on the connection, pending `AP` | | yes | | |
| Alert collapse for one packet | | yes (per pump) | | |
| Character list, areas, music list, roster, evidence, timers, current area and track | `Session` | | | |
| Stage (`scene.Scene`), message queue | `Room` | | | |
| IC/OOC/PM/area logs, unread badge, read mark, transcript file | `Logs` (content), `courtTab.unread` (badge); the open transcript writer per session is on `App.translogs` | | | |
| Drafts, sent history, next-message choices, char, iniswap, position, emote | `Draft` | | last character | |
| Server prompts and their input | `Prompts` | | | |
| Panels open, scrolls, floating boxes, A/M list toggle | `tabScreen` | | | |
| Timer and its chips, showname/IC-phrase key caches, hotkey sheet, settings/overlay flags (`showJukebox`, `showReset`, `showPowerUser`, `pendingCloseTab`, …) | | | | `App` |
| Chip colour, custom name | `tab.Tab` | | | |
| Last background, asset origin, visit time, volume profile, server settings | | | yes | |
| Learned asset formats and folder casing | | | per asset host | |
| Graphics: stage view, chat raster, texture pages, wrap caches | | | | per `pane` (main, pinned, tool rooms); `App` keeps the shared scratch textures (`clientTex`, `popupCanvas`, `colorWheel`, `mayoTex`) |
| Music owner and the music channel | | | | `tabs.Music`, `render.Audio` |
| Settings, callwords, volumes, window, font zooms, theme library, media and texture caches, lobby, debug log | | | | yes |

## Notes

- **Per player-tab.** One tab is one player. `tab.Tab` owns its
  `courtroom.Session` (protocol state), its `courtroom.Courtroom` (`Room`, the
  scene and the message queue), its `Logs`, `Draft` and `Prompts` (by pointer:
  the UI's `sessionState` points at the same values, never at copies), its chip
  colour, name and custom label. The UI keeps one `courtTab` per tab holding
  that `tab.Tab` (`ref`), the session state and the view state (`ui.tabScreen`,
  cached on the tab as `scr`), bounded by `tabs.MaxTabs`. None of this is reset
  by switching tabs.
- **Per connection.** `connection.Connection` owns everything that belongs to
  the socket rather than to a player: the socket, keepalive, reconnect attempts
  and end reason, the login state, moderator rights, the connection mute, the
  HDID (derived in `internal/ui` at the dial), the ordered players with their
  `connection.PlayerID`s, pending `AP` requests and the connection status.
  Alerts for one packet are collapsed here, per pump, so a packet that reaches
  several players on one connection makes one sound and one notification.
- **Per server, remembered.** `config.Prefs` stores what outlives a tab for a
  server, keyed by the server address: auto-login credentials, the last
  character, last background, asset origin, visit time, volume profile and
  server settings. Writes are last-write-wins, and tabs share nothing else.
  Learned asset formats and folder casing are remembered per asset host.
- **Graphics memory lives on `ui.pane`.** A pane is one visible stage:
  `main`, `pinned`, and one each for replay, the scene maker, exports and the
  theme editor preview while they are open. The pane holds the
  `render.StageView`, the texture pages of emote buttons, icons and thumbnails,
  and the log wrap caches. A background tab therefore holds no images of its
  own; rebinding a pane to another tab frees or rebuilds its graphics memory.
  The app-wide texture store may still hold a background tab's images until it
  evicts them.
- **The music owner is a tab.** `tabs.Music` names the `*tab.Tab` that owns the
  one music channel (nil is silence), not a server address, so two tabs on the
  same server are separate owners. The channel itself is `render.Audio`. The
  music rules and the `Music across tabs` setting decide what is played;
  `tabs.Music` only produces a plan for `ui` to apply.
- **`ui.App` holds app-wide state and the tab-less fallback.** Settings, lobby,
  theme, window, menus, the `tabs.Set`, the panes, the app-wide view state above,
  `appState` (the session a lobby/test has before any tab exists) and `passState`
  (the explicit state of a pinned or preview pass; `activeState()` resolves a
  tab's state through its `courtTab`). Draw functions take the tab's `tab.Tab`,
  its `ui.tabScreen` and the `ui.pane` they draw into; nothing embeds a "current
  session" pointer.
- **Rooms without a connection.** Rooms opened outside the tab set (theme
  editor preview, replay, scene maker, exports) own their own
  `courtroom.Courtroom`, their own `ui.pane`, and, for the editor preview, their
  own `tab.Logs` value. They are not in `tabs.Set`, so they cannot change a
  tab.
- **The tab set.** `tabs.Set` is the ordered mirror of the UI's tab list,
  re-synced by `App.syncTabSet` whenever the list changes. It owns the active/
  pinned bookkeeping and the return history, decides which connections are due
  for an automatic retry (`Set.Pump` / `DialFinished`) and which tabs close with
  a first player (`Set.ClosesWith`), and holds the `tabs.Music` policy. The UI
  list (`App.tabs`) remains the view the drawing code iterates; `Set.Close`,
  `Set.Swap`, `Set.Advance`, `Set.Len` and `Set.Limit` exist for tests and the
  planned move of the list itself into the set (tools/unusedapi's baseline
  tracks them).

