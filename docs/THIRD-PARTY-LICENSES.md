# Third-party licences — AsyncAO is free software, top to bottom

**Copyright © 2026 SyntaxNyah and the AsyncAO contributors. Licensed under the
[GNU AGPL v3](../LICENSE).** This document lists
every dependency and its licence, and explains why the whole stack is compatible
with the AGPL v3 — i.e. AsyncAO is *genuinely* free/libre software with no
proprietary or licence-incompatible pieces.

> This is a good-faith summary maintained by the project, not legal advice. Each
> linked project's own licence text is authoritative.

## Why it's AGPL-v3-compatible

The AGPL v3 lets you combine in:

- **Permissive licences** — MIT, BSD (2-/3-clause), ISC, zlib, the libpng and
  FreeType licences. One-way compatible: permissive code can be included in an
  AGPL work.
- **GNU family** — (L)GPL v3 and AGPL v3 code, and **LGPL** libraries (an AGPL
  program may use LGPL libraries freely).
- **Apache 2.0** — compatible with version 3 of the GNU licences.

Nothing AsyncAO ships is under a proprietary or AGPL-incompatible licence.

## Libraries

| Library | Role | Licence |
|---|---|---|
| [Qt 6](https://www.qt.io) (Core, Gui, Network, Concurrent, Multimedia, Qml, Quick, Svg, WebSockets) | windows, text, images, sound, networking, scene graph | LGPL-3.0 |
| [AO-Underground/aolib](https://github.com/AO-Underground/aolib) | AO2 wire protocol codec (FantaCode + JSON) | MIT |
| [FFmpeg](https://ffmpeg.org) | decodes sound and music for Qt Multimedia, in the build that comes with Qt | LGPL-2.1 |
| [QtKeychain](https://github.com/frankosterfeld/qtkeychain) | passwords in the system's password store | BSD-3-Clause |
| [LLVM libc++](https://libcxx.llvm.org) | C++ standard library (Windows) | Apache-2.0 **with LLVM exception** |
| [FreeType](https://freetype.org), [HarfBuzz](https://harfbuzz.github.io) | font rasterizer and text shaping, in Qt | FreeType License / MIT |
| [libwebp](https://chromium.googlesource.com/webm/libwebp) | WebP codec, in Qt | BSD-3-Clause |
| [QtApng](https://github.com/jurplel/QtApng) | animated PNG for Qt, with our patch | BSD-3-Clause |
| [OpenDyslexic](https://opendyslexic.org) by Abbie Gonzalez | the font of a variant of the themes; the licence is next to it in `src/app/themes/default/fonts` | SIL OFL 1.1 |
| [Inter](https://rsms.me/inter/) by the Inter Project Authors | the text of the themes; the licence is next to the fonts in `src/app/themes/default/fonts` | SIL OFL 1.1 |
| [libpng](https://www.libpng.org) with the [APNG patch](https://sourceforge.net/projects/apng/) | animated PNG | libpng |
| [libpng](https://www.libpng.org), [zlib](https://zlib.net) | PNG & deflate, in Qt | libpng / zlib |
| [libjpeg-turbo](https://libjpeg-turbo.org) | JPEG codec, in Qt | IJG / BSD-3-Clause |
| [PCRE2](https://www.pcre.org) | regular expressions, in Qt | BSD-3-Clause |

The Linux packages also bring libraries of AlmaLinux 9 that Qt needs, such as OpenSSL, GLib, D-Bus, PulseAudio, Kerberos
and those for X11 and Wayland. Their licences are in the package, in `usr/share/doc/asyncao`, one folder for each.

## Embedded assets

- **Mayo** — the mascot / app-icon art (`src/app/themes/default/images/mayo.png`),
  commissioned by Nyah and illustrated by **hlenbchan** (Instagram @hlenbchan2).
  Used with permission; please credit the artist if you reuse it.

## Reference projects (no code is copied)

AsyncAO mirrors Attorney Online's *protocol and courtroom semantics*, which are
not themselves copyrightable, as a **clean-room reimplementation** — it does
not copy source from these projects:

- **[AO2-Client](https://github.com/AttorneyOnline/AO2-Client)** — GPL v3, the
  canonical protocol reference. (Even if any GPLv3 material were involved, GPL v3
  is upward-compatible with AGPL v3.)
- **[webAO](https://github.com/AttorneyOnline/webAO)** — asset-URL conventions.

## Compliance notes

- The full text of each permissive/LGPL licence is available from the linked
  upstream projects; binary distributions should include those notices alongside
  the bundled libraries (the AGPL does not override their attribution requirements).
- When you distribute AsyncAO (modified or not), provide the corresponding
  source under the AGPL v3 — for unmodified builds, a link to
  <https://github.com/SyntaxNyah/AsyncAO> suffices.
