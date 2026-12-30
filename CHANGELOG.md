# AsyncAO — Changelog

What changed, newest first. The notes of a release are its section here.
Everything up to v2.3 is about AsyncAO 1 and 2, which were written in Go.

## v2.9.9-rc.2 - 2026-12-30

### ⚠️ Coming from AsyncAO 2? There is no way back
- **This is a different program and still a preview.** Once it is installed over AsyncAO 2, it will never offer you an
  older version again.
- **Your settings do not come along.** On Windows and macOS your old files are moved into the folder `asyncao-2` next to
  the program. Nothing is deleted.
- **Only want to try it? Do not press Update.** Download it from the release page and unpack it into a **new, empty
  folder**.

If you have v2.9.9-rc.1 already, just update.

### New
- **Style single words of a message.** Select them, and a popup offers bold, italic, colors, letter effects, speed,
  shaking, flashing and pauses. Codes are dimmed while you write. (#131)
- **Shaking, flashing, pauses and new lines at the cursor**, from the **+** next to the line or with a right click in
  it. (#131)
- **Hotkeys can have a button in the courtroom.** Give a hotkey a name and pull its button wherever you want it. (#164)
- **Scrolling over a dropdown** in the courtroom goes through its choices. (#60)
- **A window to log in**, as a moderator or to your account, on servers that support it. Its button is in the list of
  players.
- **AsyncAO can remember logins** in the password store of your system and, if you like, log you in when you join.
  Change or forget them under Settings ▸ Accounts, where you can also forget the password of the proxy.

### For themes
- **Every theme has `my/changes.css`** for your own changes. The guide says how to add it to a copy made with
  v2.9.9-rc.1.
- **`next-to` and `avoid`** put a small window next to an element or the selected words, without covering others.
- **`move`** is for buttons that players can pull to another place, and **`scroll-through`** for dropdowns that
  scrolling changes.
- **`missing-picture`** names a picture for characters whose own is missing. The themes that come with AsyncAO have none.
- **`players.total`** is the number of players on the server. (#145)
- **The guide** no longer speaks of files that are not there, and its night example works in every theme.

### Fixed
- The emotes could take nearly all of the side and squeeze the panels below them, for example when the judge's buttons
  came or went.

## v2.9.9-rc.1 - 2026-12-28

# ⚠️ WARNING: THERE IS NO WAY BACK ⚠️

**UPDATING TO THIS PRE-RELEASE IS A ONE-WAY STREET. DOWNGRADING IS NOT SUPPORTED.**

- **This is a different program**, written from scratch. It replaces AsyncAO 2 and will never offer you an older
  version again.
- **Your settings do not come along.** You start fresh: saved servers, favourites, macros, hotkeys and themes have to be
  set up again.
- **Your files are safe.** The first start on Windows and macOS moves AsyncAO 2 with your settings, themes, logs and
  recordings into the folder `asyncao-2` next to the program. Nothing is deleted, and on Windows the old version still
  starts from there.
- **It is a preview.** Features are missing, and there will be bugs.

**Only want to try it? Do not press Update.** Download it from the release page and unpack it into a **new, empty
folder**. Your AsyncAO 2 then stays as it is.

**Not sure? Stay on v2.3.0.**

### About this version
AsyncAO is now written in C++ with Qt instead of Go. The number 2.9.9 stands for the end of AsyncAO 2; the finished
version will be 3.0.

### What it brings
- **Themes are HTML and CSS.** They decide what everything looks like and which panels there are. Copy one under
  Settings ▸ Theme and change it: what you save shows at once. A guide with pictures comes with every copy.
- **Panels can be pulled to another size or into windows of their own**, and the layout can be locked.
- **Demos**: visits to servers are recorded if you like, and can be watched again, edited and saved as MP4 videos.
- **Make your own hotkeys**, each with one or several steps, such as an emote, a wait and a message. None are set at
  the start.
- **The Commands panel** and the help while you type show the commands of servers that list theirs.
- **Pair groups** can have a name, commentary from a corner of the scene, and a wide court.
- **An interface size** from 75 % to 200 %, and the font OpenDyslexic as a variant of the theme.
- **Passwords** of a proxy are kept in the password store of your system.
- **Linux** has a Flatpak next to the AppImage, which starts on Ubuntu 22.04, Debian 12 and newer.

### Different
- **Messages play as in AO2**, with its text speed and its pauses between messages.
- **Your data is in `config-qt`** next to the program on Windows. On Linux and macOS it is in the data folder of your
  user, under `AsyncAO-Qt`.
- **AsyncAO is under the GPL v3 or later** instead of the AGPL v3.

### Not there any more
- Themes for AsyncAO 2 and `.aotheme` files
- Group Chat
- Macros and quick commands; hotkeys with several steps do part of their work
- The scene maker, and exports as comics and GIFs
- The notebook, the Jukebox playlists, screenshots and favourite emotes
- Logging in to servers by itself, and case announcements
- Names of your own for tabs
- AVIF pictures

### What you need
- Windows 10 (1809 or newer) or 11, 64-bit
- macOS 14.4 or newer on Apple Silicon
- Linux as new as Ubuntu 22.04, Debian 12, Fedora 35 or RHEL 9

## v2.3.0 - 2026-12-27

A new server list, the Wardrobe as the character select, windows for a server's
commands and settings, and popups you can move to a second monitor. Restyles now
work with pairing, and sound keeps its time however fast AsyncAO draws.

### Before you update
- **AO2 themes no longer work.** Only AsyncAO themes, which have an
  `asyncao_theme.ini`, are listed and used. If you use an AO2 theme, AsyncAO says
  that it was not applied.
- **The theme editor is gone**, with making, copying and exporting themes and the
  gallery of presets. Importing an `.aotheme` file still works.
- **Friends are gone**: the friend lists, buttons, highlights, alerts and sounds.
  Group Chat and private messages stay, and Group Chat offers every player in
  your area.
- **Reactions, character profiles and the AFK / Busy status are gone**, and so is
  the mark for other AsyncAO users. Other clients typed them out with blips.
- **Do Not Disturb, Streamer mode and Rehearsal mode are gone.** Names and
  addresses in OOC are no longer masked.
- **The emoji picker button and the music history are gone.** You can still type
  emoji, and the Jukebox playlists and favourites stay.
- **The Phone Book page and the courtroom's Character button are gone.** The
  server list and the Wardrobe do their work now.
- **Some Power user settings are gone.** Shout length, preanim wait, the IC queue
  depth, the catch-up flash, slow-host patience, texture compression and the
  sprite limits are built in at their usual values.
- **Connections are always checked.** The option to skip WSS certificate checks
  is gone, and so are the Origin settings.
- **Characters are always looked up in lowercase folders**, so art on a server
  with capitalised folders may not load.
- **Mac builds need macOS 13 or newer.**

### Server list
- **Saved servers, public servers and connecting by address are in one list.**
  Settings ▸ General ▸ Server list chooses whether saved or public servers come
  first.
- A click shows a server's whole description. A second click or **Join** joins it,
  and pressing the button again while it connects stops that.
- Put saved servers in order by dragging them, or with Alt+Up and Alt+Down.
  **Export** copies them as text and **Import** adds them from text.
- The search looks at names, descriptions and addresses.
- Servers AsyncAO cannot connect to are hidden until you ask for them.
- Servers you visited are remembered, and shown when the public list does not
  load.

### Characters and Wardrobe
- **The Wardrobe is now the character select.** It lists the server's characters
  next to its iniswaps and your own folders. One click takes a free character; a
  double-click on a taken one wears it as an iniswap. Themes with their own
  character select keep it.
- **Take off an iniswap with one click**, on the X of the courtroom's Wardrobe
  button or in the Wardrobe.
- Settings ▸ General ▸ Wardrobe chooses what it opens on, the icon size (now
  64 px), and the space between and inside the cards.

### Commands and server settings
These windows are in the Extras menu and stay open beside the courtroom.

- **Quick commands**, on every server: your macros as buttons, with your favourite
  and last used commands. What you leave empty is asked for when you press one.
  **Export** and **Import** share them as text, without the keys and without
  commands that may hold a password.
- **Commands**: every command you may use, with a field for each thing it needs,
  and the server's answer. It needs a server that sends its command list, such as
  Akashi 2.1.0 or a recent Nyathena.
- **Server settings**: the settings of your area and of the server in one form, as
  far as you may see them. It needs Akashi 2.1.0.
- Command suggestions in OOC list the players in your own area first, and can be
  switched off under Settings ▸ Chat ▸ Text & typing.

### Restyle and pairing
- **Restyles now work with pairing.** Everyone sees your partner, or everyone in
  your pair group, in their own look while somebody else speaks. It needs a server
  with **MEX**, such as the newest Akashi or Nyathena.
- On those servers your look and Text FX no longer travel as hidden characters in
  your message, so other clients don't type them out and they don't use up its
  length. Elsewhere they still do; Settings ▸ General has a switch to stop that.
- Where neither works, the Restyle box and the FX button say that others won't
  see it.
- **Reset Position** in the Pair menu puts both offsets back at 0, and **each axis
  has a lock** that keeps it where it is while the other one moves.

### Windows and controls
- **Popups can open in windows of their own**, for example on a second monitor:
  the emote preview, Sprite Style, Pair, favourite emotes, evidence, the timer,
  Mod / CM and Debug. The arrow button on a popup switches that one; Settings ▸
  General ▸ **Open popups in windows of their own** switches all of them and is
  off by default. Their place and size are remembered, except the place on Linux
  with Wayland.
- **Clicks no longer go through a window** to the one behind it. Clicking a window
  brings it to the front, and Esc closes the front one first.
- **A button only reacts if you pressed the mouse on it**, so letting go over one
  after selecting text no longer presses it. Sliding off before letting go cancels
  the click.
- Sliders and scrollbars no longer jump when you grab them near the edge of the
  handle.
- Buttons and checkboxes show that they are held or under the mouse, and the
  cursor changes over text fields and edges that resize something.

### Tabs
- **Settings ▸ General ▸ Tab labels** chooses what a tab shows: the server name,
  the character and the area, in the order you like.
- **Shift+click a tab to rename it.** An empty name brings the automatic one back.
- Each tab keeps its own room and log, and coming back to one no longer resets
  your /pos.

### Sound and drawing
- **Blips, emote sounds and music keep their time** when AsyncAO draws slowly, at a
  low frame rate cap or in the background. Blips no longer come in batches.
- **Messages type in AO2's rhythm**, with its pauses after punctuation.
- Shouts are no longer cut off when many sounds play.
- Sprites no longer run slow in busy rooms.
- **Memory no longer grows by gigabytes** while AsyncAO is minimized in a busy area.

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
