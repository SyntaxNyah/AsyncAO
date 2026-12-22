# AsyncAO in C++ and Qt

The C++/Qt 6 port of AsyncAO. The Go client in the repository root stays the reference until the port replaces it.

## Requirements

- Qt 6.12 with Qt Quick, Qt Multimedia, Qt Shader Tools and Qt WebSockets
- A C++23 compiler; the reference toolchain is llvm-mingw 22 (Qt's `llvm-mingw_64` kit)
- CMake 3.30 or newer

## Build and test

Open `cpp/CMakeLists.txt` in Qt Creator with the Qt 6.12 `llvm-mingw_64` kit; the kit supplies Qt, the
compiler and Ninja. Tests run from Qt Creator's test panel or with `ctest` in the build folder.

Options, set in the build settings' CMake variables or with `-D` on the command line:

| Variable | Effect |
|---|---|
| `ASYNCAO_SANITIZERS` | Sanitizers to build with, e.g. `address;undefined` (Debug builds) |
| `ASYNCAO_CLANG_TIDY` | `ON` runs clang-tidy on every file as it compiles |
| `CMAKE_COMPILE_WARNING_AS_ERROR` | `ON` turns warnings into errors |

Building the `clazy` target runs clazy, Qt's static analyzer, on every source file. It is found next to the
compiler or in Qt Creator. The rules the checks enforce are in [RULES.md](RULES.md).

ThreadSanitizer does not exist for Windows targets; it runs in the Linux build.

`asyncao --exit-after-first-frame` prints the time from process start to the first frame on screen and quits.
