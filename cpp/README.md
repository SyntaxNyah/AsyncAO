# AsyncAO in C++ and Qt

The C++/Qt 6 port of AsyncAO. The Go client in the repository root stays the reference until the port replaces it.

## Requirements

- Qt 6.12 with Qt Quick, Qt Multimedia, Qt Shader Tools and Qt WebSockets
- A C++23 compiler; the reference toolchain is llvm-mingw 22 (Qt's `llvm-mingw_64` kit)
- CMake 3.30 or newer and Ninja

## Build and test

`CMakePresets.json` holds the project's build configurations and no machine paths. Each machine adds an
untracked `CMakeUserPresets.json` that tells CMake where its Qt kit and compiler are, and builds with
presets that inherit both:

```json
{
    "version": 6,
    "configurePresets": [
        {
            "name": "machine",
            "hidden": true,
            "environment": { "PATH": "C:/Qt/Tools/Ninja;$penv{PATH}" },
            "cacheVariables": {
                "CMAKE_PREFIX_PATH": "C:/Qt/6.12.0/llvm-mingw_64",
                "CMAKE_CXX_COMPILER": "C:/Qt/Tools/llvm-mingw2217_64/bin/clang++.exe"
            }
        },
        { "name": "local-debug", "inherits": ["debug", "machine"] }
    ],
    "buildPresets": [{ "name": "local-debug", "configurePreset": "local-debug" }],
    "testPresets": [{ "name": "local-debug", "inherits": "debug", "configurePreset": "local-debug" }]
}
```

```bash
cmake --preset local-debug
cmake --build --preset local-debug
ctest --preset local-debug
```

Qt Creator passes the kit's Qt and compiler itself and needs no user presets.

| Preset | Use |
|---|---|
| `debug` | Day-to-day work |
| `release` | Measuring and shipping |
| `asan` | Debug with AddressSanitizer and UBSan |
| `ci` | Release, warnings as errors, clang-tidy on every file |

ThreadSanitizer does not exist for Windows targets; it runs in the Linux build.

`asyncao --exit-after-first-frame` prints the time from process start to the first frame on screen and quits.
