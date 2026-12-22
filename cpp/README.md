# AsyncAO in C++ and Qt

The C++/Qt 6 port of AsyncAO. The Go client in the repository root stays the reference until the port replaces it.

## Requirements

Installed under `C:\Qt` (the Qt installer or aqtinstall):

- Qt 6.12.0, kit `llvm-mingw_64`, with Qt Multimedia, Qt Shader Tools and Qt WebSockets
- Tools: llvm-mingw 22 (`llvm-mingw2217_64`), CMake, Ninja

Other install paths go in a `CMakeUserPresets.json` that inherits the presets and sets `QT_KIT` and `LLVM_MINGW`.

## Build and test

```bash
cmake --preset debug
cmake --build --preset debug
ctest --preset debug
```

| Preset | Use |
|---|---|
| `debug` | Day-to-day work |
| `release` | Measuring and shipping |
| `asan` | Debug with AddressSanitizer and UBSan |
| `ci` | Release, warnings as errors, clang-tidy on every file |

ThreadSanitizer does not exist for Windows targets; it runs in the Linux build.

`asyncao --exit-after-first-frame` prints the time from process start to the first frame on screen and quits.
