# Step 3b target architecture: block diagrams

One picture of the end state described in `docs/STEP3B_DESIGN.md` (requirements in
`docs/STEP3B_REQUIREMENTS.md`). It shows the blocks we are aiming for, not today's code; the
"where the tree stands" note at the end maps the blocks to what exists now.

## 1. Package blocks and import direction

Arrows mean "imports" (top imports bottom). A package only imports packages below it or in its
own row. The short form below the diagram follows the design doc: `<-` means the right side
imports the left.

```
┌────────────────────────────────────────────────────────────────────────────────────┐
│ cmd/asyncao                                                                        │
│ host: locked SDL main loop · FrameScheduler · window/events · App.Frame/Background │
└───────────────────────────────────────────┬────────────────────────────────────────┘
                                            │ imports
┌───────────────────────────────────────────▼────────────────────────────────────────┐
│ internal/ui                                                                        │
│ App (app-wide state only) · tabs.Set · panes · App.screens[tab.ID]*tabScreen       │
│ AlertSink implementation · HDID derived at the dial · widget kit · theme · lobby   │
└────────────┬────────────────────────────┬────────────────────────────┬─────────────┘
             │ imports                    │ imports                    │ imports
┌────────────────────────┐   ┌────────────────────────┐   ┌────────────────────────┐
│ internal/tabs          │   │ internal/tab           │   │ internal/render (SDL)  │
│ Set: tabs, active,     │   │ Tab: Session, Room,    │   │ StageView: viewport +  │
│ pinned, limit, close   │   │ Logs, Draft, Prompts,  │   │ chat box drawing       │
│ Pump · Advance · Music │   │ Handle · Send…         │   │ Audio: sfx, blips,     │
│ AlertSink interface    │   │                        │   │ alerts, one music chan │
└──────┬─────────────────┘   └────┬──────────────┬──────┘   └────────────────────────┘
       │ imports                   │ imports      │ imports
       ▼                           ▼              ▼
┌────────────────────────┐   ┌────────────────────────┐   ┌────────────────────────┐
│ internal/connection    │   │ internal/courtroom     │   │ internal/scene         │
│ socket · players       │   │ Courtroom: messages →  │   │ Scene · Feedback       │
│ AP · login · keepalive │   │ scene · SetView        │   │ SpriteLayer · Slide    │
│ Status · Reconnect     │   │ Apply(fb) · Session    │   │ Scaling · Style ·      │
│                        │   │ (one player)           │   │ text effects           │
└──────────┬─────────────┘   └────────────┬───────────┘   └───────────▲────────────┘
           │ imports                      │ imports                   │ reads scene
           ▼                              ▼                           │
┌──────────────────────────────────────────────────────────────────────┴─────────────┐
│ shared lower libraries                                                              │
│ internal/protocol (Conn · Packet player mark · Seq)                                 │
│ config · theme · assets · media · network · helper · cache · platform · audio       │
│ internal/sound: Sound · NopSound · loop metadata (courtroom, render)                │
└────────────────────────────────────────────────────────────────────────────────────┘
```

```
protocol  <- connection <- tab <- tabs <- ui <- cmd/asyncao
protocol  <- courtroom  <- tab
scene     <- courtroom, render, ui
sound     <- courtroom, render
render    <- ui
```

`render` imports `scene` and never `courtroom` or `tab`; `scene` is plain data and imports
nothing but `theme` colour and `time`. `connection` knows nothing about tabs, logs, the stage or
settings beyond what it is handed. `tab` knows nothing about other tabs, the music channel, SDL
or panes; it is told `onScreen` and writes alert requests to an output value. `ui` is the only
place that knows which tab is active, pinned or drawn where.

## 2. Packet and draw flow on the main thread

```
 OFF THE MAIN THREAD (per socket)
 ┌─────────────────────────────────────────────────────────────────────┐
 │ readLoop: read frame → split player mark → decode → stamp Seq       │
 │   → bounded backlog → deliverLoop → one Incoming channel per socket │
 │   → SDL wake event                                                  │
 └──────────────────────────────┬──────────────────────────────────────┘
                                │ packets in arrival order
 ┌──────────────────────────────▼─────────────────────────────────────────────────────┐
 │ LOCKED MAIN THREAD — App.Frame / App.Background                                    │
 │                                                                                    │
 │  tabs.Set.Pump(now)                                                                │
 │   └─ per connection: Connection.Next(budget, fn)                                   │
 │       ├─ connection packets: ID · AP answers · KK/KB/BD · AUTH                     │
 │       └─ fn(packet, receiving players)                                             │
 │           └─ tabs.Set: per receiving Tab.Handle(p, onScreen, &alerts)              │
 │               ├─ Session.HandlePacket → protocol state                             │
 │               ├─ Room: audible/silent queues, hidden settles → scene.Scene         │
 │               ├─ Logs · transcript · unread · read mark · status lines             │
 │               └─ Alert requests (friend · callword · mod call + IC clip)           │
 │           └─ AlertSink: played once per packet per connection (RJ3)                │
 │                                                                                    │
 │  tabs.Set.Advance(dt)                                                              │
 │   └─ active and pinned rooms only: Room.Update(dt) → Scene                         │
 │                                                                                    │
 │  pane (main / pinned / tool-stage)                                                 │
 │   └─ StageView.Draw(ren, *scene.Scene, layout) → scene.Feedback                    │
 │       └─ pane hands Feedback to the room that made the scene: Room.Apply(fb)       │
 │                                                                                    │
 │  tabs.Music → one MusicPlan → render.Audio (one music channel)                     │
 │  alerts → notification · alert sounds (any tab, also while minimized)              │
 └────────────────────────────────────────────────────────────────────────────────────┘
```

Background tab: same `Tab.Handle`, `onScreen=false`; the room is in `ViewHidden`, settles the
latest message without art requests or sound. Pinned tab: `onScreen=true`, `ViewSilent`, full
message lifecycle, no sound. Active tab: `onScreen=true`, `ViewAudible`. Rooms without a
connection (replay, maker, exports, editor preview) own their own courtroom and pane and are not
in `tabs.Set`, so they cannot change a tab.

## 3. State ownership

```
 ┌──────────────────────────── per player-tab ─────────────────────────────────────────┐
 │ tab.Tab                                                                             │
 │   Session *courtroom.Session · Room *courtroom.Courtroom                            │
 │   Logs: IC · OOC · PM threads · area logs · seq · Unread · ReadMark · transcript     │
 │   Draft: IC/OOC/PM drafts · sent history · next-message choices · char/pos/emote    │
 │   Prompts: server login/password prompts and their input · Status                   │
 │   Name · colour · connection PlayerID + *connection.Connection                      │
 │                                                                                     │
 │ ui.tabScreen  (App.screens map[tab.ID]*tabScreen, capped by tabs.MaxTabs)           │
 │   open panels · scrolls · floating box positions · A/M list toggle                  │
 │   plain data, bound to the tab; holds no graphics memory                             │
 └─────────────────────────────────────────────────────────────────────────────────────┘

 ┌──────────────────────────── per connection ─────────────────────────────────────────┐
 │ connection.Connection                                                              │
 │   socket (*protocol.Conn) · address as entered · server name · HDID                 │
 │   players on it (first first, capped) · pending AP · login/rights/mute · keepalive  │
 │   Status: Connecting · Live · Reconnecting{Attempt,NextAt} · Ended{Reason}          │
 │   Reconnect policy · end reason (Dropped/Kicked/Banned/Closed/Refused)              │
 └─────────────────────────────────────────────────────────────────────────────────────┘

 ┌──────────────────────────── per visible stage ─────────────────────────────────────┐
 │ ui.pane  (one per visible stage)                                                    │
 │   *render.StageView (Viewport + chat box raster/animated text + glyph cache)        │
 │   emote button / icon / thumbnail texture pages · log wrap caches                   │
 │   main · pinned · replay · maker · export · editor preview (only while open)        │
 │   a background tab other than the pinned one owns no pane and no graphics memory    │
 └─────────────────────────────────────────────────────────────────────────────────────┘

 ┌──────────────────────────── per server (remembered) ───────────────────────────────┐
 │ config.Prefs keyed by the address as entered                                       │
 │   last background · asset origin · visit time · volume profile · server settings     │
 │   last character (plus learned asset formats and folder casing per asset host)     │
 └─────────────────────────────────────────────────────────────────────────────────────┘

 ┌──────────────────────────── app-wide ──────────────────────────────────────────────┐
 │ ui.App                                                                              │
 │   settings · friends · callwords · volumes · window · font zooms · theme library    │
 │   media/texture caches · lobby · menus · tabs.Set · registry of panes               │
 │   render.Audio (one sound device) · tabs.Music owner · debug log                    │
 └─────────────────────────────────────────────────────────────────────────────────────┘
```

## 4. Threads and the audio boundary

```
 ┌───────────────────────────── MAIN THREAD (LockOSThread, SDL) ─────────────────────────────┐
 │ window and events · every sdl/ttf/mix render call · texture creation/upload (render.Pump) │
 │ StageView.Draw · tabs.Set.Pump · Tab.Handle · Session.HandlePacket · Room.Update          │
 │ Room.Apply(fb) · tabs.Music decisions · reconnect timing                                  │
 └───────────────▲─────────────────────────▲──────────────────────────▲────────────────────┘
                 │ Incoming chan (bounded) │ wake event               │ apply plan
 ┌───────────────┴─────────────┐ ┌─────────┴───────────────┐ ┌────────┴────────────────────┐
 │ per socket goroutines       │ │ dial workers (capped    │ │ render.Audio (called from   │
 │ readLoop · deliverLoop      │ │ by tab limit, off-thread│ │ main only) → SDL3_mixer     │
 │ writeLoop · keepaliveLoop   │ │ so #115 cannot freeze)  │ │ audio thread plays; music   │
 │ (no SDL)                    │ │                         │ │ decodes via mix.Decoder     │
 └─────────────────────────────┘ └─────────────────────────┘ └─────────────────────────────┘

 other goroutines (no SDL): media fetch + decode pools · disk cache writer · prefs saver ·
 transcript writers (one per open tab, capped by tab limit) · toasts

 minimized: App.Background runs tabs.Set.Pump and Advance every minimized nap, so packets,
 alerts, reconnects and the music owner keep up while the window is not drawing.
```

## 5. Where the tree stands (orientation only)

The diagrams above are the target. As of the working tree after `85c89f02` (Step 3b step 4 in
progress):

| Block | State |
|---|---|
| `internal/protocol`, `internal/courtroom`, `internal/render`, `internal/ui` | Exist; Step 3b steps 0–3 landed, step 4 partly committed (`scene.Feedback` + `Courtroom.Apply`). |
| `internal/scene` | New package in the uncommitted working tree (`Scene`, `Feedback`, `SpriteLayer`, `ScalingMode`, `SpriteStyle`, parts of overlay/scaling/text). Not yet tracked; `render/viewport.go` already imports it. |
| `internal/sound` | New package in the uncommitted working tree (`Sound`, `NopSound`, music loop helpers moved out of courtroom/render). Not yet tracked. |
| `render.StageView`, `ui.pane` | New: `StageView` wraps the viewport and owns the chat message's raster/animated text, glyph cache, cache key and the stage-to-stage `Rebind` reset; `ui.pane` holds one per visible stage (main, pinned, replay, editor preview, scene-maker preview, export jobs) with the char-icon, emote-button and player-row texture pages, the pair/pos/style preview pages, and the IC/OOC/area/pinned log wrap caches. Chatbox skin/showname drawing is still in `ui`; `StageView.Draw` and golden pictures are not written yet (rest of step 4). |
| `internal/connection`, `internal/tab`, `internal/tabs` | `internal/connection` owns the socket, players, AP, login, status and reconnect policy (step 5). `internal/tab` has a minimal `Tab` (identity, connection role, status, session/room pointers); `internal/tabs` has the `Music` owner policy and the `Set` container with package tests, not yet wired into `ui` (step 6 began). `Logs`/`Draft`/`Prompts`/`Handle` still live in `ui` (step 7). `protocol.Packet` carries the player mark and per-socket seq. Today `ui.handleTabEvent` (`internal/ui/tabevents.go`) plays the `Tab.Handle` role and `App.sessionState` (shared by pointer with `courtTab.state`) holds `Logs`/`Draft`/view state. |
| `ui.tabScreen` + `App.screens` | Not yet written (step 7). Panel flags and scrolls currently live in `sessionState`; a few panels (Extras, Group Chat, pieces panel, hotkey scroll) still live app-wide on `App`. |

See `docs/STEP3B_DESIGN.md` §8 for the step list and §3 for the ownership table this diagram
visualises.

