# aolib-qt

The Attorney Online protocol for programs that use Qt. It needs only Qt6::Core
(6.5 or newer, C++23), no JSON library and no schema validator, and its interface
has no exceptions. The sources under `include/ao2/packets.h` and `src/generated/`
are written by `cpp/aolib-gen` from `spec/`; building this folder does not need
the generator.

```cmake
add_subdirectory(aolib/qt)
target_link_libraries(app PRIVATE aolib::qt)
```

```cpp
#include <ao2/codec.h>

const auto packet = ao2::readPacketToClient(frame); // text or JSON, by its first character
if (!packet) {
    qWarning() << packet.error().header << packet.error().reason;
    return;
}
if (const auto *ms = std::get_if<ao2::MSToClient>(&*packet))
    show(ms->character, ms->message);

const auto wire = ao2::writePacket(ao2::PacketToServer(ao2::HI{.hdid = u"abc"_s}), ao2::WireFormat::Text);
```

- Every packet is a plain struct in namespace `ao2`, one per direction where the
  directions differ (`MSToClient`, `MSToServer`). Enums are `enum class` with
  `Q_ENUM_NS`, the names are the spec's. A field that is neither required nor
  defaulted is a `std::optional`. Fields the spec does not know come back in
  `extras` and are written again after the known ones.
- `PacketToClient` and `PacketToServer` are `std::variant`s of the packets each
  side can receive. `ParseError::kind` tells an unknown header from a damaged
  packet; an unknown header is not a failure of the frame, just a packet this
  version does not know.
- `readHeader` reads the header alone. `splitPlayerMark` and `addPlayerMark` handle
  the `@3#` mark of several players on one connection.
- Reading follows the C++ binding (`cpp/`), with these differences: a JSON number
  must be whole and fit an `int` (the C++ binding truncates), schema defaults of
  text fields apply, and a text with the separator of its object or list cannot be
  written. The length of a frame is not limited here; whoever receives the frames
  limits them, as Qt's WebSocket does.

## Tests

```
cmake -S qt -B build -DAOLIB_QT_BUILD_TESTS=ON
cmake --build build && ctest --test-dir build --output-on-failure
```

The tests read every vector of `conformance/` in both formats and directions.

## Regenerating

```
cmake -S cpp -B build-gen && cmake --build build-gen --target aolib-gen
cd cpp && ../build-gen/aolib-gen -meta ../spec -out . -qt-out ../qt
```
