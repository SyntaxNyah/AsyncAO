# CLAUDE.md — AsyncAO

Guidance for Claude (and humans) working in this repository. Read this before touching anything.

## What this is

AsyncAO is an **Attorney Online 2 client in C++23 with Qt 6.12**: Qt Quick's scene graph without QML, and an HTML/CSS
theme engine of its own. It follows AsyncAO 1 and 2, which were written in Go and live on in the `v2.*` tags; that
code is no longer here.

It connects over WebSocket only. **Legacy raw-TCP AO servers are deliberately unsupported.** Never add TCP framing back.

- [BUILDING.md](BUILDING.md): requirements, modules, build options, packages
- [RULES.md](RULES.md): the C++ rules, including those for themes. They are binding.
- [CSS.md](CSS.md): the CSS of the theme engine
- [docs/PROTOCOL.md](docs/PROTOCOL.md): the protocol as implemented
- [docs/RELEASING.md](docs/RELEASING.md): CI and releases

## Hard rules

1. **No push, no PRs from automation.** Local commits only; the user pushes.
2. **The GUI thread never waits** for disk or network. See "Threads" in RULES.md.
3. **Everything has a limit**: caches, queues, downloads, pictures, recursion. Each limit is a named constant.
4. **A file that a server does not have is not asked for again and again.** Requests for the same file are one.
5. **No magic numbers**, in production and test code alike (`readability-magic-numbers` in `.clang-tidy`).
6. **Tests prove behaviour through the public API**, never by reading source files. They must not need a window: CI has
   none.
7. **Keep it simple.** One implementation per concept, one owner per piece of state. Look for a Qt class before writing
   one. A base class only for things that behave alike.
8. **Common names only.** Identifiers, comments, commit messages and docs use the plain words a developer new to the
   project would expect: no invented jargon, no metaphors.
9. **Wired in, or not there.** New code has a production caller in the same commit, and what it replaces goes.
10. **The hardware id never changes** (`src/identity`): bans and moderator notes depend on it. It is made for each
    server's address, so that servers cannot compare players.

## Build and test

```sh
cmake -S . -B build/dev -G Ninja -DCMAKE_BUILD_TYPE=RelWithDebInfo -DCMAKE_PREFIX_PATH=C:/Qt/6.12.0/llvm-mingw_64
cmake --build build/dev
ctest --test-dir build/dev -j 4 --output-on-failure
```

On Windows, Qt's `bin` and that of `C:/Qt/Tools/llvm-mingw2217_64` have to be in `PATH`. Before a commit: the tests,
`clang-format` (version 22), and a build with `-DASYNCAO_CLANG_TIDY=ON -DCMAKE_COMPILE_WARNING_AS_ERROR=ON`.

The code also has to compile with libstdc++ 14 (Linux) and Apple's libc++ (macOS). Both lack parts of C++23 that
llvm-mingw has, such as `append_range`, `std::jthread` and `std::views::zip`.

## Reference repositories (read-only, sibling directories)

- `../AO2-Client` — **the canonical protocol and courtroom semantics. It wins every conflict.** Key files:
  `src/datatypes.h` (CHAT_MESSAGE enum), `src/courtroom.cpp` (pairing, emote modifiers, queue),
  `src/packet_distribution.cpp` (handshake), `src/network/websocketconnection.cpp` (framing).
- `../webAO` — asset URL conventions.

Things in the protocol that look wrong and are right. Don't "fix" them:
- Pair order `^0` = **speaker in front**, `^1` = speaker behind.
- Outgoing MS is **asymmetric** to incoming: the client never sends other_name, other_emote, other_offset or other_flip.
- Fields from 15 on count only with the `cccc_ic_support` feature.
- `#%$&` are written `<num>`, `<percent>`, `<dollar>`, `<and>`, and undone after the split at `#`; SC and LE entries are
  undone once more after the split at `&`. A literal `&` in evidence text cannot survive that.
- The server only sends SI in reply to our `askchaa`. Without it every server hangs at the handshake.
- Sprites have two spellings, `(a)X`/`(b)X` and `X`.
- MS evidence ids are one higher on the wire (0 = none).
- `extensions.json` of a server says which formats it has, and in which order. `.webp.static` and `.webp.animated` in it
  mean `.webp`.
- Evidence pictures have their ending in their name; no other format is tried.
- Shouts of the player's character come from `[Shouts]` in its char.ini.

## Conventions

- Comments are the exception: none when the code says it, one line otherwise, more only for a real trap. Keep what code
  cannot show: an invariant, a reason, a quirk of a system or library, the place in AO2-Client. How it got here belongs
  in the commit message.
- Changes to aolib belong into https://github.com/AO-Underground/aolib, never into the downloaded files. A new release needs its
  version and SHA-256 in `CMakeLists.txt`.
- New dependencies need a reason, and a line in `docs/THIRD-PARTY-LICENSES.md`.
- What players notice goes into `CHANGELOG.md`.
- New names of values, actions and lists for themes belong in the theme guide (`src/app/themes/guide/README.md`).
- Commits are the size of a milestone.
- Names are as long as their scope is wide.
- devkitPro's MSYS2 at `C:\devkitPro\msys2` belongs to other projects; never touch it.
- Never send source files through PowerShell 5.1 pipes (`Get-Content | Set-Content`): it breaks UTF-8.
