# AsyncAO

**A fast Attorney Online 2 client, written in C++ with Qt 6.** It streams the characters, backgrounds and
sounds of a server while you play, so there is nothing to download first.

Made by **SyntaxNyah**, because people shouldn't have to download 20 gigabytes of files to play.

<p align="center">
  <img src="src/app/themes/default/images/mayo.png" alt="Mayo — the AsyncAO mascot and app icon" width="220"><br>
  <sub><b>Mayo</b> — the AsyncAO mascot &amp; app icon, by <a href="https://www.instagram.com/hlenbchan2">hlenbchan</a> (see <a href="#mayo--the-mascot--app-icon">Credits</a>)</sub>
</p>

> **This is a preview.** The released versions 1 and 2 of AsyncAO were written in Go; this is the client that
> follows them. The two share no settings. The code of version 2 is in the
> [`v2.*` tags](https://github.com/SyntaxNyah/AsyncAO/tags).

## Highlights

- **Streaming.** Art, sounds and music load while you play, and songs play while they download. Your own AO2
  folders and packages are used first.
- **Themes in HTML and CSS.** A theme decides what the client looks like and which panels there are. Copy one and
  change it: what you save shows at once. The guide comes with every theme and is
  [here](src/app/themes/guide/README.md) as well.
- **Several servers and characters at once**, each in a tab of its own.
- **Pairing**, and on servers that have them groups of more than two, with commentary and a wide court.
- **Wardrobe**: favourite characters with folders and nicknames, together with character select.
- **Logs and demos**: search what was said, watch a visit again and save it as a video.
- **Character styles and animated text** that other AsyncAO players see.
- **Evidence, judge controls, areas, player list and moderation**, and help with the commands of servers that
  list theirs.
- **Discord presence**, if you turn it on. See [docs/DISCORD.md](docs/DISCORD.md).

AsyncAO speaks both wire formats of AO2, the classic one and JSON. It connects over WebSocket only (`ws://` and
`wss://`); the server list says which servers are too old for that.

## Install

Packages are on the [release page](https://github.com/SyntaxNyah/AsyncAO/releases). Those of this client have
version 2.9.9 or higher; 2.9.9 is the preview of version 3.

| System | File | How |
|---|---|---|
| Windows 10 (1809 or newer) and 11 | `asyncao-windows-x86_64-bundle.zip` | Unpack the whole folder, start `asyncao.exe` |
| Linux: Ubuntu 22.04, Debian 12, Fedora 35, RHEL 9 or newer | `AsyncAO-linux-x86_64.AppImage` | `chmod +x`, then start it |
| Any Linux with Flatpak | `AsyncAO-linux-x86_64.flatpak` | `flatpak install --user` with the file |
| macOS 14.4 or newer, Apple Silicon | `AsyncAO-macos.dmg` | Drag it to Applications. The first time, macOS may ask you to allow it under Privacy & Security |

On Windows and as an AppImage AsyncAO updates itself. For macOS and Flatpak, download the new version.

AsyncAO 2 updates to this client on Windows and macOS like to any other version. **There is no way back**, and your
settings do not come along. To only try it, unpack it into a new folder. What happens to its files is in
[Where your data is](docs/user/config-location.md#after-asyncao-2). `asyncao-macos-bundle-arm64.tar.gz` is only for that.

To build it yourself, see [BUILDING.md](BUILDING.md).

## Documentation

| For players | |
|---|---|
| [Server list and characters](docs/user/lobby.md) | Joining, saved servers, connecting by address, character select |
| [Your own files](docs/user/local-assets.md) | Folders, packages and extra asset hosts |
| [Pairing](docs/user/pairing.md) | Pairs and groups |
| [Music](docs/user/music.md) | Fades and loop points |
| [Where your data is](docs/user/config-location.md) | Settings, logs and cache |
| [Making a theme](src/app/themes/guide/README.md) | The guide, with pictures |

| For developers | |
|---|---|
| [BUILDING.md](BUILDING.md) | Building, options, modules and packages |
| [RULES.md](RULES.md) | The C++ rules |
| [CSS.md](CSS.md) | The CSS that themes can use |
| [docs/PROTOCOL.md](docs/PROTOCOL.md) | The AO2 protocol as implemented |
| [docs/RELEASING.md](docs/RELEASING.md) | CI and releases |

## Credits

All credit to the original Attorney Online developers — AsyncAO exists because
of their work and follows their protocol and conventions:

- **FanatSors** — creator of the original Attorney Online. 
- **OmniTroid** — creator of the Attorney Online 2 client.
- **The [AttorneyOnline](https://github.com/AttorneyOnline) organization** and
  every **[AO2-Client](https://github.com/AttorneyOnline/AO2-Client)**
  contributor — the canonical client whose protocol semantics AsyncAO mirrors
- **[webAO](https://github.com/AttorneyOnline/webAO)** — the asset-URL
  conventions over HTTP come from their work
- **[AO-SDL](https://github.com/AttorneyOnline/AO-SDL)** — the rendering model of
  AsyncAO 1 and 2 followed theirs
- **[KFO](https://github.com/Killing-Fever-Online)** — [Crystalwarrior](https://github.com/Crystalwarrior) and the entire KFO community for helping direct updates, extensive bug testing and pushing the client to it's limits.
- The whole AO community at [aceattorneyonline.com](https://aceattorneyonline.com)
- **[aolib](https://github.com/AO-Underground/aolib)** — the AO2 wire-protocol
  library (FantaCode **and** JSON) that AsyncAO uses for every packet. Created by
  **OmniTroid**, co-authored with **SyntaxNyah**.

### Beta testers

Thank you to everyone who tested AsyncAO while it was closed source — finding
bugs, requesting features, and giving the feedback that shaped it:
**Cocoa Bean, Lala, Nightingale, Peen, Emerald, Extra7, Poki, Xocfti, Dag, CherriPop**.

Special thanks to Nightingale - an enormous share of the v1.0.x quality-of-life polish came straight from their relentless, detailed playtesting. Go show them some love.

**v1.1.0** was driven by **Crystalwarrior** and **ZeitHeld** — the IC-bar rework, the
floating evidence window and the audio fixes all came from their suggestions, feedback
and detailed issue reports. The ideas are theirs.

A special thank-you to **Northgate** — who backed the project, including
financially, and gave the inspiration to keep going. Without that support
AsyncAO wouldn't have come this far this fast.

### Mayo — the mascot & app icon

Meet **Mayo** (shown at the top), AsyncAO's mascot and app icon. The client was
almost called **"MayAO"** (Maya + AO), but became **AsyncAO** — we wanted more
Maya representation, since the AO2 client only ever showed Phoenix and Edgeworth.
So the mascot is Mayo: inspired by **Maya Fey** from *Ace Attorney*, with the
**Go gopher's** blue palette (AsyncAO was first written in Go).

Art **commissioned by Nyah** and illustrated by
**[hlenbchan](https://www.instagram.com/hlenbchan2)** (Instagram
**[@hlenbchan2](https://www.instagram.com/hlenbchan2)**) — all credit for the
icon goes to them, please go support their work!

Thank you everyone for spending the time to read this.

## Contributing

**Pull requests, bug fixes and feature requests are welcome!**
→ [github.com/SyntaxNyah/AsyncAO](https://github.com/SyntaxNyah/AsyncAO)

## License & free software

AsyncAO is **free software**, licensed under the **[GNU GPL v3](LICENSE) or later**. Every library it uses is open source
under a licence that fits the GPL v3: Qt and FFmpeg (LGPL), aolib (MIT), QtKeychain, QtApng, libwebp and PCRE2
(BSD), LLVM's libc++ (Apache-2.0 with the LLVM exception), and FreeType, HarfBuzz, libpng, zlib and libjpeg-turbo
under their own. The fonts Inter and OpenDyslexic are under the SIL OFL 1.1.
**The full list: [docs/THIRD-PARTY-LICENSES.md](docs/THIRD-PARTY-LICENSES.md).**

The protocol follows the GPLv3 [AO2-Client](https://github.com/AttorneyOnline/AO2-Client).

**Copyright © 2026 SyntaxNyah.** You may redistribute AsyncAO, also as a binary, under
the GPL v3. Include the licence notices of the libraries and a link to this source; the packages have them already.
See [NOTICE](NOTICE) for the short version.
