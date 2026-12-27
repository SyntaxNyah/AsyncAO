# AsyncAO — Changelog

What changed, newest first. The "What's New" screen renders this embedded file,
so every build ships its own history offline. The version you're running is
tagged "installed" below.

## v2.3.0-rc.6 - 2026-12-27

The sixth test build for v2.3.0. Only players with **Include pre-releases**
switched on get this update. Restyle now stays on everyone in a group pair, tab
labels can be changed, and the theme editor and AO2 themes are gone.

### Before you update
- **AO2 themes no longer work.** Only AsyncAO themes, which have an
  `asyncao_theme.ini`, are listed and used. If you use an AO2 theme, AsyncAO says
  that it was not applied.
- **The theme editor is gone**, with making, copying and exporting themes and the
  gallery of presets. Importing an `.aotheme` file still works.

### Restyle
- **Restyle stays on everyone in a group pair** while somebody else speaks, as it
  does on a pair partner. In a group of three or more, somebody who last spoke
  before you joined can look plain until they speak again.

### Tabs
- **Settings ▸ General ▸ Tab labels** chooses what a tab shows: the server name,
  the character and the area. Click a part to show or hide it, drag the parts into
  another order, and set what is between them. Open tabs change at once.

### Emote preview
- The preview you get by resting the mouse on an emote always stays in the main
  window. One that you keep open with a right-click can still have a window of its
  own.

## v2.3.0-rc.5 - 2026-12-16

The fifth test build for v2.3.0. Only players with **Include pre-releases**
switched on get this update. Several features and many Power user settings are
gone, tabs work in a new way underneath, and the server list and the Wardrobe
have small changes. Please report tabs that behave differently from before.

### Before you update
- **Do Not Disturb is gone**, with its Ctrl+D hotkey and the badge in OOC. Toasts
  and alerts work as they did; mute AsyncAO if you want quiet.
- **Streamer mode is gone**, so names and addresses in OOC are no longer masked.
- **Friends are gone**: the friend lists, buttons, highlights, alerts and sounds.
  Group Chat and private messages stay.
- **The emoji picker button in the IC bar is gone.** You can still type emoji.
- **Music history is gone**, with the OOC + Jukebox quick-save button. Jukebox
  playlists, favourites, adding by hand, export and import stay.
- **The option to skip WSS certificate checks is gone.** wss:// connections always
  check the server's certificate.
- **The Origin settings in Power user are gone.** AsyncAO no longer sends a made-up
  Origin or Referer.
- **Characters are always looked up in lowercase folders.** The folder casing
  option is gone, so art on a server with capitalised folders may not load.
- **Mac builds need macOS 13 or newer.** AsyncAO is built with Go 1.27 now.

### Power user
- **These are built in now, at their usual values:** shout length,
  preanim wait, the IC queue depth, the catch-up flash, slow-host patience, the
  sprite downscale and animated sprite limits, texture compression and the clip
  of sprites to the stage.
- Reset all Power user options keeps working for what is left.

### Tabs
- **Tabs were rebuilt underneath.** Each tab keeps its own room and log, the room
  of a background tab stays hidden and silent, and every tab handles messages the
  same way.
- **Shift+click a tab to rename it.** An empty name brings the automatic one
  back.
- **A tab you close shows who you added to it** in the question that asks first.
- **Coming back to a tab no longer resets your /pos.**

### Pair menu
- **Reset Position** puts Offset X and Offset Y back at 0.
- **Each axis has a lock** next to its − and + buttons. A closed lock means the
  axis is locked; an open lock means it is not. A locked axis stays where it is
  when you type, use − and +, scroll the wheel, drag your sprite, press the arrow
  keys or use `/offset`, while the other axis still moves. Reset Position still
  sets a locked axis to 0.
- The menu can no longer be made narrower or shorter than its controls need.

### Server list
- **Connect by address and sharing saved servers are one row now**, split in the
  middle. The left half opens the address form, the right half has **Export**
  and **Import**.

### Wardrobe
- Settings ▸ General ▸ Wardrobe ▸ **Padding** sets the space inside each card of
  the Grid view and each row of the List view, from 0 to 16 px. 8 px is what it
  was before.

## v2.3.0-rc.4 - 2026-12-15

The fourth test build for v2.3.0. Only players with **Include pre-releases**
switched on get this update. Restyle and Text FX now travel in a packet of their
own on servers that support it, and **Restyle now works with pairing**.

### Restyle and Text FX
- **Restyles now work with pairing.** On servers with MEX, everyone sees your
  partner in their own Restyle look next to you, not only the one who is
  speaking, even if they haven't seen your partner speak before.
- On Akashi and Nyathena servers with **MEX**, your Restyle look and Text FX go in
  a packet of their own instead of hidden characters in your message. Other
  clients no longer type them out with blips, and they no longer use up the
  length limit of a message.
- Your look now goes with every message there, so someone who joins late sees it
  right away.
- On servers without MEX they still travel as hidden characters in the message,
  so older AsyncAO versions keep seeing them. Settings ▸ General has a switch to
  stop that; it is on for now.
- Where neither works, the Restyle box and the FX button say that others won't
  see it.

### Before you update
- Akashi and Nyathena need their newest builds for MEX. Until a server is
  updated, everything works as in rc.3.

## v2.3.0-rc.3 - 2026-12-15

The third test build for v2.3.0. Only players with **Include pre-releases**
switched on get this update. Popups can have windows of their own, and sound no
longer depends on how fast AsyncAO draws. Please report blips, music or sprites
that play at the wrong time.

### Before you update
- **Reactions, character profiles and the AFK / Busy status are gone**, and so is
  the mark for other AsyncAO users. They travelled as hidden characters in the
  chat, which other clients typed out with blips.
- Group Chat offers every player in your area now, as it can't tell who uses
  AsyncAO.
- The place of the old sprite preview window is forgotten once.

### Windows
- **Popups can open in windows of their own**, for example on a second monitor:
  the sprite preview, Sprite Style, Pair, favourite emotes, evidence, the timer,
  Mod / CM and Debug. They look the same there, without a system title bar, and
  their place and size are remembered. On Linux with Wayland the place is not.
- Settings ▸ General ▸ **Open popups in windows of their own** decides for all of
  them and is off by default. The arrow button on a popup switches only that one.
- The sprite preview in its own window stays open and follows the emotes you pick.

### Servers and commands
- **The + button can join a server you are already on again.** In rc.2 it
  could only go to the open tab.
- **Command suggestions in OOC can be switched off** under Settings ▸ Chat ▸
  Text & typing.
- Suggestions list the players in your own area first.
- Where a command takes several values, such as `4,7,12`, suggestions go on after
  each one. It needs a server that says so in its command list.

### Wardrobe
- Settings ▸ General ▸ Wardrobe ▸ **Spacing** sets the space between characters in
  the Grid view, from 0 to 48 px.

### Sound and drawing
- **Blips, emote sounds and music keep their time** when AsyncAO draws slowly, at a
  low frame rate cap or in the background. Blips no longer come in batches.
- Shouts are no longer cut off when many sounds play.
- **Messages type in AO2's rhythm**, with its pauses after punctuation.
- Sprites no longer run slow in busy rooms.
- **Memory no longer grows by gigabytes** while AsyncAO is minimized in a busy area.

## v2.3.0-rc.2 - 2026-12-14

The second test build for v2.3.0. Only players with **Include pre-releases**
switched on get this update. It brings a new server list, makes the Wardrobe the
character select, and adds windows for commands and server settings.

### Before you update
- **The Phone Book page is gone.** Your saved servers are in the server list
  itself now, and so is connecting by address.
- **Rehearsal mode is gone.**
- **The courtroom's Character button is gone.** The Wardrobe button, the hotkey
  and the Extras menu open the same window.

### Server list
- **Saved servers, public servers and connecting by address are in one list.**
  Settings ▸ General ▸ Server list chooses whether saved or public servers come
  first.
- A click shows a server's whole description. A second click or **Join** joins it,
  and pressing the button again while it connects stops that.
- Put saved servers in order by dragging them, or with Alt+Up and Alt+Down. Copy
  them as text to share them, and add servers from copied text.
- The search looks at names, descriptions and addresses.
- Servers AsyncAO cannot connect to are hidden until you ask for them.
- Servers you visited are remembered, and shown when the public list does not
  load.

### Characters
- **The Wardrobe is now the character select.** It lists the server's characters
  next to its iniswaps and your own folders. One click takes a free character; a
  double-click on a taken one wears it as an iniswap. Themes with their own
  character select keep it.
- Settings ▸ General ▸ Wardrobe ▸ Opens on chooses between the server's characters
  and your favourites.
- **Icons in the Wardrobe are 64 px now**, as in the old character select. Settings ▸
  General ▸ Wardrobe ▸ Icon size also has 40, 80 and 120, for both views.
- **Take off an iniswap with one click**, on the X of the courtroom's Wardrobe
  button or in the Wardrobe.

### Commands and settings
These windows are in the Extras menu and stay open beside the courtroom.

- **Quick commands**, on every server: your macros as buttons, with your favourite
  and last used commands. **New** lets you pick a command and keep it as a button.
  What you leave empty is asked for when you press it.
- **Export** copies your quick commands as text and **Import** adds them from text.
  Commands that may hold a password, and the keys, are left out.
- **Commands**: every command you may use, with a field for each thing it needs,
  and the server's answer. It needs a server that sends its command list, such as
  Akashi 2.1.0 or a recent Nyathena.
- **Server settings**: the settings of your area and of the server in one form, as
  far as you may see them. It needs Akashi 2.1.0.

## v2.3.0-rc.1 - 2026-12-14

A test build for v2.3.0. Only players with **Include pre-releases** switched on
get this update. It changes how windows, buttons and sliders react to the mouse,
so please report anything that no longer responds to a click.

### Windows
- **Clicks no longer go through a window.** With two windows over each other,
  such as Pair and Restyle, one click could press buttons in both. Now only the
  front one reacts.
- **Clicking a window brings it to the front**, and a newly opened window starts
  there.
- Esc closes the front window first.
- Windows behind the quit question can no longer be clicked.

### Buttons and sliders
- **A button only reacts if you pressed the mouse on it.** Letting go over a
  button after selecting text no longer presses it, and sliding off a button
  before letting go cancels the click. Checkboxes, dropdowns and list rows work
  the same way.
- Sliders and scrollbars no longer jump when you grab them near the edge of the
  handle, or when a drag from somewhere else passes over them.
- Buttons darken while held, and checkboxes light up under the mouse.
- The mouse cursor changes over text fields and over the edges and corners that
  resize something.

## v2.2.0 - 2026-12-13

Play several characters on one server over one connection, see and complete a
server's commands while you type, and hear music while it still downloads.
Servers with many missing files load much faster, and busy rooms need far less
memory.

### Before you update
- **Theater mode is gone**, with its menu entry, hotkey and toolbox button.
- **The Formats tab is gone from Settings.** AsyncAO works out by itself which
  file types a server has. What it learned can be cleared under Settings ▸
  Assets ▸ Cache, where **Fix stuck images** is too.
- **Exporting and importing learned formats is gone**, and so are the file type
  orders set by hand for a server. Formats learned by older versions are not
  taken over; they are learned again as you play.

### Commands and players
These two need a server that supports them, such as Akashi 2.1.0. On every other
server nothing changes.

- **Help while you type a command.** Type `/` in the OOC field to see every
  command you may use. Scroll with the mouse wheel or the Up and Down keys; Tab
  or a click takes one. After that it shows what the command expects and offers
  the players or choices that fit. The list follows your rights, so it grows when
  you log in. The command palette (Ctrl+Space) uses the same list.
- **Several characters over one connection.** **+ player** beside the tabs, or
  Servers ▸ Add a player on this server, opens another character in its own tab.
  Closing the first character's tab ends the others on that connection too.
  Tabs for other servers work as before.

### Music
- **Music starts playing while it downloads** instead of after the whole file has
  arrived, and tracks are no longer held whole in memory.
- A crossfade waits until the new song plays, so a slow download leaves no gap.

### Assets and memory
- **Fewer requests for missing files.** On servers that show their folder
  contents but have no `extensions.json`, AsyncAO reads a character's folder once
  and stops asking for files that aren't there. In our test a first visit took
  half the time.
- **What AsyncAO learns about a server is kept** between sessions, so the first
  messages after a restart load without searching again.
- **Busy rooms use much less memory.** In our test with 112 animated sprites the
  peak fell from about 950 MB to about 155 MB. Short animations no longer wait
  behind long ones.
- Files already in the disk cache are no longer downloaded again right after
  AsyncAO starts.
- Scene archives and exports find your own files in every format, such as a PNG
  character on a server that lists only WebP.

### Chat and player list
- OOC names the server uses are coloured differently from players' names, with
  the theme's own colours where it sets them.
- Long OOC lines use the full width instead of being indented.
- The player list shows each room's server ID.
- Links in a server's description can be clicked where they stand in the text.

### Fixes
- A pair no longer shows the same character twice while a sprite loads.
- A sprite that can't be read counts as missing at once, instead of holding the
  message for 10 seconds.
- Colours in the IC log land on the right letters, also with timestamps on.
- The last row of the IC log, the OOC logs and the notebook no longer disappears
  when the bottom edge cuts through it.
- The emote page arrows are hidden where there is no further page, as in AO2.
- The Wardrobe has square corners under the Sharp UI shape.
- The master list address is now in Settings ▸ General instead of Account.

## v2.1.1 - 2026-11-28

A bug-fix release for v2.1.0.

- A sprite saved as an animated WebP with a single frame shows again. Before,
  it never appeared, and with strict sequencing every message using it waited
  10 seconds.
- A message waiting on a missing file no longer sits out the whole 10 seconds
  when the missing-file notice gets lost; it asks again every second.
- Repeated blankposts from the same speaker show once in the IC log, as in AO2.
- The sprite preview uses the character's own scaling from the first frame, so
  pixel-art characters no longer preview blurry until they speak.
- Effect icons in the effects dropdown keep their shape instead of stretching.
- The SFX Browser opens in front of the Extras box instead of behind it.
- Each list's ⋮ menu shows only its own options: the player list no longer
  offers music fade and loop, and the music list no longer offers roster
  options.
- A theme without `courtroom_design.ini` no longer draws the drag hint over
  its notice in the theme fit preview.
- Fixed a crash when several servers sent their first packets at once.
- New Wardrobe setting in Settings ▸ General: **Click: Selects / Wears**. With
  Wears, one click wears a character. Off by default.

## v2.1.0 - 2026-11-14

AsyncAO moves from SDL2 to SDL3. It draws with Direct3D 11 on Windows and
Metal on macOS, falls back to a much faster CPU renderer when the graphics
driver can't be used, and brings a rebuilt Wardrobe, a reworked Assets tab and
an Updates tab.

### Before you update
- **Video export is gone.** The 🎥 Video button, its sound mixing and the
  subtitle files are removed with the ffmpeg dependency they needed. GIF, WebP
  and Comic exports stay and need no extra program.
- **Voice chat is gone.**
- **The Discord-free builds are gone.** Players on one are moved to the regular
  build. Rich Presence is on by default there; turn it off in Settings.
- **PAC and SOCKS5 proxies are no longer supported**, and the server list no
  longer pings each lobby. HTTP proxies still work for all traffic, including
  the proxy set in Windows or macOS.
- **Packed-room catch-up is now off by default**, and turned off once if it was
  on, so the courtroom plays every message in order like the original client.
- **Your asset folders no longer win over the server's cached copy.** A file
  AsyncAO already downloaded and keeps in its cache is used before the same
  file in your folders; clear the cache to make yours show for it. Files the
  cache doesn't hold still come from your folders first.
- **Your favourites are now shared by every server.** On first start, each
  server's saved characters merge into one list and their folders come along.
- **Gone from the Wardrobe:** the Backgrounds tab (the Background picker keeps
  your starred backgrounds), Quick-swap (Ctrl+J), character key binds, number
  keys for filing, the "From your base" list, the Iniswap chip in the menu bar,
  and cycling a character's emotes in the hover preview.
- **The server's iniswap list is now `iniswaps.ini`**, the name AO2 uses,
  instead of `iniswap.txt`. Server owners who published `iniswap.txt` should
  rename it.
- **Also gone:** the single-asset downloader and its download badges, predictive
  prefetch with **Preload a character's whole sprite set**, the connection ping
  chip, the missing-asset warnings chip (missing assets are still listed in
  Debug ▸ Log), **Loop preanimations** (preanimations play once, as in AO2),
  sprite thumbnails and disk cache compression. Files the compression stored
  are downloaded again the first time they're needed.
- **Clients from v1.95.1 or older can't update themselves to this.** They open
  the release page instead; download the bundle from there.

### Graphics
- **SDL3, drawing with Direct3D 11 on Windows and Metal on macOS.** If the
  graphics device resets, AsyncAO restarts and reopens your tabs.
- **When the graphics driver freezes**, AsyncAO notices after a few seconds and
  restarts drawing on the CPU instead of staying a black "Not responding"
  window. It remembers this; **Draw on the CPU (for graphics drivers that
  freeze)** in Settings ▸ Power user switches back after a driver update.
- **Drawing on the CPU is many times faster.** Sprites, backgrounds and desks
  are kept at their size on screen instead of being rescaled every frame. When
  only an animated background or a typing message changes, only that part of
  the window is redrawn. Text, icons and theme art no longer get slower the
  busier a room gets. In our measurements a busy room's frame went from over
  100 ms to a few milliseconds.
- File and folder pickers are the operating system's own dialogs, and you can
  add several asset folders at once where the dialog allows it.

### Wardrobe
- **Open it** from Extras ▸ Wardrobe… in the menu bar, the Wardrobe button in
  the courtroom or in Character Select, the Extras box, or Ctrl+6.
- **User / Server**: your own favourites, or the characters the server lists.
  **Grid or List** view.
- **Folders** on the left. A character can be in **several folders**. Hover a
  folder to rename it, delete it, or give it an icon, a colour or your own
  image (drop a PNG, WebP or GIF on it). Drag folders to reorder them.
- **Click selects, double-click wears**: it switches to the character when the
  slot is free and wears it as an iniswap otherwise, and tells you which.
  Iniswaps carry a small yellow tag. From Character Select, wearing a saved
  character takes the first free character and enters the courtroom wearing it.
- **Nicknames** show instead of a character's name, with the real name under
  it; only you see them.
- **Sort** by your own order (drag cards), name, last worn, or folder. Click the
  sort that's already on to reverse it; your own order is never changed.
- **Add** characters by typing their folder names, or tick them from the
  server's list. Character Select's ★ saves a character, and a second click
  removes it.
- **Settings ▸ General ▸ Wardrobe**: font, text size, icon size, highlight
  colour, and whether the name sits beside or above the icon.

### Assets
- **Asset source** is one list of everywhere AsyncAO looks, searched top to
  bottom: your folders and .zip packs, the packages folder, then the server and
  its mirrors. Move your folders up or down with ▲ ▼.
- **Use my folders and packs**, **Use packages** and **Stream from the web**
  replace the three old modes, and any of them can be on alone.
- Add a folder, a .zip or a mirror's https:// address in one field, use **Add
  folders…** and **Add packs…**, or drag a folder or .zip onto the Assets tab.
  Each folder is checked when added and shows what it holds, or says **Not an
  AO base** with a button for the right folder.
- Your folders and packs are read when a file in them is first needed, and edits
  to your files show by themselves when you switch back to AsyncAO.
- Assets load through a new media system that asks for file names in AO2's
  order, follows the server's `extensions.json`, and tries a server's extra
  asset hosts after its own.
- **Cache** lists each cache with what it holds, its Clear or Retry and its
  settings. **Pick where the disk cache lives** with **Change…**.
- **Missing sprites** can use your own image.

### Updates
- A new **Updates** tab in Settings shows the version you're running, the commit
  and the date it was built, and the newest version on offer. **Check for
  updates** checks again at any time.
- **Check for updates on launch** and **Include pre-releases** live there.
  Pre-releases reach only players who switch that on.
- The window title shows the version.

### Text, courtroom and more
- Every label falls back glyph by glyph to a font that has the character, so
  mixed scripts and symbols no longer turn into boxes, and colour emoji show in
  every label.
- A speaker's whole animation plays before their message starts.
- The Pos dropdown lists the positions the background defines, and moving
  between them slides across the panorama, as in AO2.
- The desk is the one that belongs to the background that actually loaded.
- Sprites sit where AO2 puts them at every window size.
- Streamed music picks up its loop points.
- Connecting runs in the background, so the window never freezes while a server
  answers.
- The Jukebox has its own window: Extras ▸ Jukebox… in the menu bar, the Extras
  box, or Ctrl+7.
- On Windows, notifications come from AsyncAO with its own name and icon.

### Troubleshooting
- **`-debug`** writes everything AsyncAO logs to `asyncao-debug.log` next to
  the program, so a report needs no console. Every 5 seconds it also logs how
  many recent frames redrew only part of the window and why the others redrew
  it all.
- **Debug ▸ Perf** (F8) shows the same redraw line. Keep the F3 overlay closed
  while you measure: it redraws every frame on purpose.
- **`-software-gpu`** starts AsyncAO drawing on the CPU, for testing or for a
  graphics driver that misbehaves.

## v2.0.2 - 2026-10-31

- Emoji and symbols fall back to a font that has them in more places.
- The desktop notification for a group invite is now opt-in, off by default.

## v2.0.1 - 2026-10-06

- Fixed the address of the Umineko master server list.

## v2.0.0 - 2026-10-06

AsyncAO 2.0. The headline this time is the wire: every packet now goes through
aolib-go, the canonical AO2 protocol library, so the client speaks both
FantaCode and JSON instead of hand-rolling FantaCode. That's the foundation the
rest of the release is built on — group pairing is the first feature to ride it.

### The JSON wire (aolib-go)
- Every packet now encodes and decodes through aolib-go, the same protocol
  library family LemmyAO uses. AsyncAO speaks both wires on the same connection
  and auto-detects which one a server wants, so it just works on classic AO2,
  Nyathena and JSON servers alike. The debug overlay shows which wire you're on.
- The old hand-rolled FantaCode framer is gone, and FantaCrypt stays dead — HI
  now goes out plain. Packets are a real typed schema instead of positional
  `HEADER#a#b#…#%` strings.
- Why it matters: it's the AO lib, just AO reimplemented cleaner. A real schema
  means validation, defaults and both wire forms for free, so adding a feature
  is "define the packet and register it" instead of counting `#` fields by
  hand. Group pairing below is the first thing built on it.
- Huge thanks to **OmniTroid**, who created aolib-go and the JSON wire protocol
  and gave a massive amount of help wiring it into AsyncAO. This release doesn't
  exist without them.

### Group pairing (/grouppair)
- Unbounded group pairing: any number of players form a group, and when one of
  them speaks everyone renders front-to-back behind the speaker. No size limit.
- It rides a custom GP packet plus an additional_chars field on each message,
  all over the JSON wire — a clean example of what the new protocol unlocks.
- For now it's Skrapegropen-only (that's the server with the matching server
  side), but it's the template for how much cleaner new features are going to be.

### Pair order
- Pair order is now wire-aware. Classic servers keep the `^0`/`^1` behaviour;
  JSON group rosters get a `/pairorder <uid> front|back` command plus a
  front-to-back roster with per-member up/down buttons.

### Message sequencing
- New "Default" loading mode (now the shipped default): a message waits for
  everything it presents — sprites, background, desk, chatbox, speedlines, SFX
  and blip — before it plays, one at a time, instead of fast-forwarding the
  backlog.
- A "Shouts" toggle (on by default) lets shouts queue instead of skipping, so a
  queued shout waits for its bubble art and cry.

### Controls
- All keyboard hotkeys are now opt-in and off by default, including the
  viewer-FX keybinds and the ambient-weather keybind. No more accidental snow or
  spotlight from a stray Ctrl chord — turn them on in Settings → Hotkeys.

### Multi-server list
- The lobby now polls both the classic and Umineko master lists
  (servers.aceattorneyonline.com and servers.umineko.online) and merges them,
  sorted by player count, so servers on either list show up.

### Fixes & polish
- Camera zoom keeps the scene inside the stage instead of spilling onto the UI.
- KFO community credit (Crystalwarrior + KFO) added to the About dialog.

### Thanks
- **OmniTroid** — aolib-go and the JSON wire, and an enormous amount of help
  getting AsyncAO onto it.
- **Crystalwarrior** and the whole **KFO** community — constant bug testing and
  pushing the client to its limits.
- Everyone who filed issue reports and feature ideas for this release (#136,
  #138 and more). The ideas are yours.
