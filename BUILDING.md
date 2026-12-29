# Building AsyncAO

## Requirements

- Qt 6.12 with Qt Image Formats, Qt Multimedia, Qt Shader Tools and Qt WebSockets
- For release builds on Windows: `fxc` from the Windows SDK in `PATH`. Without it, Direct3D compiles the shaders on
  the first start, which delays the first frame by about 130 ms.
- A C++23 compiler; the reference toolchain is llvm-mingw 22 (Qt's `llvm-mingw_64` kit)
- CMake 3.30 or newer, Ninja and Git
- On Linux: the development packages of OpenGL, xkbcommon and libsecret. CI installs them in
  `.github/actions/setup-build`, which is also the list of what a build needs.

## Layout

| Folder | Contents |
|---|---|
| `src/<module>` | One static library per module, `ao_<module>`, in namespace `ao::<module>` |
| `src/config` | `ao_config`: the settings and their file |
| `src/protocol` | `ao_protocol`: server frames to aolib's typed packets and back; no GUI |
| `src/network` | `ao_network`: the WebSocket connection to a server, on a thread of its own |
| `src/images` | `ao_images`: decodes pictures on a thread pool, frame by frame, and knows when a moving picture has to be drawn again |
| `src/courtroom` | `ao_courtroom`: one `ServerSession` per connection and one `PlayerSession` for each player on it, on the courtroom thread; what the files of characters and backgrounds say, and when everything in a message happens |
| `src/audio` | `ao_audio`: plays sounds at planned times, and music, with Qt Multimedia |
| `src/viewport` | `ao_viewport`: the courtroom scene, any number of moving pictures over each other, of which only the changed areas are drawn again |
| `src/stage` | `ao_stage`: plays messages one after the other, with their pictures, sounds and text |
| `src/presence` | `ao_presence`: shows on Discord what the player is doing, over the socket of the Discord app on this computer |
| `src/update` | `ao_update`: looks for a newer release on GitHub, downloads it, checks its SHA-256 and replaces the program's files; no GUI |
| `src/archive` | `ao_archive`: reads .zip files |
| `src/media` | `ao_media`: finds pictures, sounds and texts: in memory, on disk, in the player's folders and packs, and on the web |
| `src/wardrobe` | `ao_wardrobe`: the characters the player saved, and what the Wardrobe lists; no GUI |
| `src/demo` | `ao_demo`: visits to servers as .demo files, to read, write and change |
| `src/look` | `ao_look`: the styles of characters and text that the MEX packet carries |
| `src/passwords` | `ao_passwords`: passwords in the system's password store |
| `src/identity` | `ao_identity`: the hardware id that servers know a player by |
| `src/timing` | `ao_timing`: the time that moving things go by |
| `src/values` | `ao_values`: reading, checking and converting values, saving files, searching |
| `src/ui` | `ao_ui`: theme markup and CSS to elements on Qt Quick's scene graph, without QML; see [CSS.md](CSS.md) |
| `src/app` | The application's own code as `ao_app`: the window, the log, and `Connections` with one socket per tab where servers need that; and `main.cpp`, which builds and connects everything |
| `tests/<module>` | One QTest file per unit, `tst_<name>.cpp`; a test links its library, never the app |

A portable build (the default) keeps its data in `config-qt` next to the program, and looks there for the player's
`packages` and `fonts`. With `ASYNCAO_PORTABLE=OFF`, for Linux and macOS packages, all of it is in `AsyncAO-Qt` in the
user's data folder. The log of the current run is `asyncao.log`, the one before it `asyncao.previous.log`.
`QT_LOGGING_RULES="ao.*.debug=true"` turns on debug messages.

### Who is on which server

| Class | What it is |
|---|---|
| `app::Connection` | One socket to a server, with the network thread it runs on |
| `app::Server` | A server and its current connection, shared by all players on it; makes a new connection when one is lost |
| `app::Room` | One player on a server, and everything the server has told them |
| `app::Session` | One tab of the window: a `Room` with its `Courtroom`, panels and volumes |
| `courtroom::ServerSession` | Reads and answers the packets of one connection, on the courtroom thread |
| `courtroom::PlayerSession` | The part of that for one player |

## Build and test

Open `CMakeLists.txt` in Qt Creator with the Qt 6.12 `llvm-mingw_64` kit; the kit supplies Qt, the
compiler and Ninja. Tests run from Qt Creator's test panel or with `ctest` in the build folder.

CMake downloads [aolib](https://github.com/AO-Underground/aolib), the AO2 protocol library, QtKeychain, and libpng and
QtApng for animated PNG, and applies our patches to the last two. It stops when a patch is missing.

Options, set in the build settings' CMake variables or with `-D` on the command line:

| Variable | Effect |
|---|---|
| `ASYNCAO_PORTABLE` | `ON` (default): data next to the program. `OFF`: in the user's data folder |
| `ASYNCAO_QT_CHECKS` | `ON` stops at an index out of range in Qt's containers, which a Release build otherwise does not notice. For the build that runs the tests, not for packages |
| `ASYNCAO_SANITIZERS` | Sanitizers to build with, e.g. `address;undefined` (Debug builds) |
| `ASYNCAO_RELEASE_VERSION` | The version of a release, such as `3.0.0-rc.1`. Empty (default): a development build, which never updates itself |
| `ASYNCAO_CLANG_TIDY` | `ON` runs clang-tidy on every file as it compiles |
| `CMAKE_COMPILE_WARNING_AS_ERROR` | `ON` turns warnings into errors |

Building the `clazy` target runs clazy, Qt's static analyzer, on every source file. It is found next to the
compiler or in Qt Creator. The rules the checks enforce are in [RULES.md](RULES.md).

ThreadSanitizer does not exist for Windows targets; it runs in the Linux build.

`asyncao --exit-after-first-frame` prints the time from process start to the first frame on screen and quits.

## Packages

```sh
export CMAKE_PREFIX_PATH=<Qt kit>
scripts/package.sh build   # compile, and collect the program and its libraries in dist/stage
scripts/package.sh pack    # dist/assets/…
scripts/package.sh smoke   # start the package and wait for its first frame
```

It makes a zip on Windows (in Git Bash), an AppImage on Linux and a disk image on macOS, and CI uses it too.
`scripts/package.sh flatpak` makes a Flatpak out of the AppImage.

A Linux package brings all libraries along except for the ones listed in `scripts/check-linux-package.sh`: glibc, the
graphics driver and what the driver shares with the program. Build it on AlmaLinux 9, or it will not start on older
distributions; the script stops when a library is missing or needs a newer system than Qt.

With a version after `build`, such as `v3.0.0-rc.1`, the program looks for updates; without one it never does. Whoever
gets a package has to be able to get its source as well, for example with `git archive`.
