# aolib-cpp

The Attorney Online 2 protocol in C++, the C++ counterpart to
[`aolib-ts`](../ts) and [`aolib-go`](../go), generated from the canonical
[`spec/`](../spec) schemas so the three libraries stay in lockstep.

It decodes and encodes AO2 packets in both wire forms:

- **FantaCode**: the classic `#`-delimited positional format. Enums carry their
  legacy integer (via `x-wire-ints`).
- **JSON**: the meta envelope: named fields plus a `$header` const. Enums are
  their string values (`"shown"`, `"def"`), `offset` is an `{x,y}` object.

aolib-cpp models only the canonical meta protocol. Nonstandard behavior (server
extensions, extra packets) is not baked in; servers layer it on themselves via
`RegisterPacket` / `SendCustom` / `OnCustom`.

## Using it

Fetch it straight from GitHub inside your CMake project (CMake 3.16+;
everything is vendored, nothing else to install):

```cmake
include(FetchContent)
FetchContent_Declare(aolib
    URL https://github.com/AO-Underground/aolib/archive/refs/tags/v2.6.8.tar.gz
    SOURCE_SUBDIR cpp)
FetchContent_MakeAvailable(aolib)
target_link_libraries(your_app PRIVATE aolib-cpp)
```

Or install it as a proper CMake package and use `find_package`:

```sh
cmake -S cpp -B build -DCMAKE_BUILD_TYPE=Release
cmake --build build
cmake --install build --prefix /path/to/prefix
```

```cmake
find_package(aolib CONFIG REQUIRED)
target_link_libraries(your_app PRIVATE aolib::aolib)
```

The installed package is relocatable and carries its vendored header-only
deps. CPM.cmake works the same way (`CPMAddPackage` with `SOURCE_SUBDIR cpp`).

## Building

Requires CMake 3.16+ and a C++17 compiler. Vendored dependencies live under
`third_party/` (nlohmann/json, pboettch/json-schema-validator, doctest).

```sh
cmake -S . -B build -G Ninja -DCMAKE_BUILD_TYPE=Release
cmake --build build
ctest --test-dir build
```

The code generator is deterministic and guarded in CI:

```sh
cmake --build build --target aolib-gen
./build/aolib-gen -meta ../spec -out .
```

## Overview

```cpp
#include "aolib/aolib.hpp"

// Encode / decode / validate any typed packet.
auto fanta = aolib::encode(aolib::MSToClient{...}, aolib::WireMode::fanta);
std::any pkt = aolib::decode_to_client(fanta, aolib::WireMode::fanta);
aolib::validate_packet(pkt);

// Sessions are named for the remote party.
aolib::ServerSession server(cfg);   // client-side code: Send* ships C2S, On* handles S2C
aolib::ClientSession client(cfg);   // server-side code: Send* ships S2C, On* handles C2S

server.OnMS([](const aolib::MSToClient& m) { /* ... */ });
client.SendMS(aolib::MSToClient{...});

// Akashi several_players: split `@12#MC#...#%` into player 12 and the packet,
// or put a mark in front of an encoded packet.
aolib::MarkedFrame f = aolib::split_player_mark(frame);
std::string marked = aolib::add_player_mark(12, fanta);
```

Every packet struct default-constructs to its spec defaults (like the Go
`New*` constructors): `aolib::MSToClient{}` pairs with character `-1`, reports
`paired_order` 0, and so on.

A position (`Side`) is free text: a struct holding `value`, with the known
positions as constants (`Side::def`) that compare equal to the same text. A
property that is neither required nor defaulted (`BN` `position`) is a
`std::optional`, empty when the packet leaves it out.

A packet with `x-json-only` (GP) has no FantaCode form: encoding it as FantaCode
throws, and a FantaCode frame with its header decodes as an unknown header.

## Layout

```
aolib-gen/   code generator (reads ../spec, emits the typed surface)
include/aolib/   public headers (hand-written + generated)
src/         implementations (hand-written + generated)
tests/       conformance, coverage, encode/decode, session, char.ini
third_party/ vendored nlohmann/json, pboettch/json-schema-validator, doctest
```

Generated files (`*_gen.hpp` / `*_gen.cpp`) are committed and must equal a fresh
generation from `spec/` (guarded in CI).

## Extending

Extra fields on spec packets (`Extras`) and custom packets (`RegisterPacket`):
see [EXTENDING.md](EXTENDING.md).

## License

MIT, matching the rest of the `aolib` family. See [`../ts/LICENSE`](../ts/LICENSE).
