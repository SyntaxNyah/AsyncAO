# C++ rules

## Ownership and pointers

- A raw pointer or reference never owns anything.
- A QObject is owned by its parent, or by a `std::unique_ptr` when it has none; never by both.
- Everything else is owned by `std::unique_ptr`; `std::shared_ptr` only when ownership really is shared.
- A weak reference to a QObject is a `QPointer`: it becomes null when the object is destroyed.
- No `QScopedPointer`, `QSharedPointer` or `QWeakPointer`: `std::unique_ptr`, `std::shared_ptr` and
  `std::weak_ptr` do the same. A `const std::unique_ptr` cannot be moved, like `QScopedPointer`.
- An object that lives on another thread is deleted with `deleteLater()`.
- A class that holds a resource states its copy and move operations (`= delete` or `= default`).

## Lifetimes

- Views (`QStringView`, `QByteArrayView`, `QLatin1StringView`, `std::string_view`, `std::span`) are
  function parameters only, never members or return values.
- A lambda that is stored, connected or run later captures by value or through `QPointer` /
  `std::weak_ptr`; never `[&]`, never a bare `[=]` that captures `this`.
- Queued signals carry values, never raw pointers or references.
- No reference or iterator into a container is kept across a change to it; with Qt containers a
  write after a copy reallocates.
- No `QByteArray::fromRawData` and no `QImage` over a buffer we do not own, unless that buffer
  outlives the object.

## Bounds and numbers

- Buffers are `std::span`, `std::array` or a container, never a pointer and a length; no C arrays,
  no pointer arithmetic, no C string or memory functions, no C varargs, no unions (`std::variant`).
- A size or offset read from the network or a file is checked with `qAddOverflow` / `qMulOverflow`
  before it is used.
- A QObject is downcast with `qobject_cast`, never `static_cast`.

## Input from outside

- Every download and received message has a size limit taken from the protocol or the asset type.
- Image decoding has an allocation limit (`QImageReader::setAllocationLimit`) taken from what can be shown.
- A recursive parser has a depth limit taken from its thread's stack size.
- Every parser of outside data has a fuzz test.

## Threads

- Only GUI work runs on the GUI thread; anything else runs there only when moving it would cost performance or
  stability.
- Each connection to a server has a network thread of its own for everything it sends and receives, packet parsing
  included.
- Media has one thread for its tables and all downloads; reading files and decoding pictures runs on a thread pool
  through QtConcurrent. The GUI thread never waits for either.
- Each piece of data has one owning thread. A QObject is used only on its own thread; others reach it
  through signals connected to its slots with `Qt::QueuedConnection`, never through `QMetaObject::invokeMethod`.
- Data shared between threads is constant after creation, atomic, or behind one named mutex.

## Errors and interfaces

- No exception crosses a Qt signal, slot or event handler; errors are returned as `std::expected`.
- A function that returns an error or hands over ownership is `[[nodiscard]]`.
- A constructor that takes one argument is `explicit`.

## Names and comments

- A function is named after what it does: `connect…` connects signals, `on…` reacts to a signal, `update…` brings
  something up to date, `indexOf…` returns an index and `areaOf…` a rectangle. No `follow`, `take` or `handle` alone.
- One word has one meaning. An `index` counts in a list, a `position` is where a character stands or a point on the
  screen, an `area` is a rectangle.
- A variable is a noun that says what it holds: `ownPlayer`, `found`, `distance`. Not `own`, `known`, `one`, `all`, `way`
  or `most` alone. `i`, `x`, `y` and `id` are fine where their meaning is usual.
- Two classes do not share a name, also not in different namespaces. A nested type can have a short name such as `Kind`,
  because its class stands before it. A file is named after its class.
- A comment names what it is about and can be read alone: "The clock that playback uses", not "What it goes by".
- A function that does several things calls one function for each of them.

## Themes

- What is a panel, and what is in it, is up to the theme. C++ only gives it values and runs its actions, and both work
  wherever the theme uses them.
- C++ has the behaviour, HTML the items and their layout, CSS the styling. No item has its appearance or design in C++:
  no colors, sizes, spacing, opacity, fonts or pictures.
- No window comes with an item that a theme cannot remove, move or change. A page works without any element that the
  program looks for by its id, and never blocks the player because one is missing.
- A page ties the names of a theme's actions and values to functions with `Handlers`. The log warns about names in a
  theme that no page knows.
- A theme gets nothing that the player types, and gives nothing to the program that it has put together. Typed texts go
  into `Model::fields`, those of a search into `Model::searches`, never into `texts` or `lists`. An action or a value that
  takes the value of an entry says from which list (`Handlers`, `ui::AllowedList`); without that it is refused. What is sent as
  a message is an `onMessage`.
- A theme is whole: what it leaves out is not there, and nothing comes from another theme. For a missing screen or a
  mistake the program shows the notice in `src/app/themes/notice`, with the last version that worked behind it.
- `src/app/themes/default` is the only full copy. `square` and `starter` have the files in which they differ; the build
  adds the others (`asyncao_theme` in `src/app/CMakeLists.txt`). `--theme <name or folder>` tries one out.
- `src/app/themes/guide/README.md` is for those who make themes and comes with each of them. `guide_pictures` draws its
  pictures: build and run it when the guide or the looks change. New names of values,
  actions and lists belong in it, and in the default theme; a test compares the two.
- In long lists, give each entry `lazy="yes"` and a height in CSS. Far from the view it then only has its place and its
  style, and an animation of the entry starts when it comes close again.
- The test `speed` does everything that can happen to a list with each kind of element. Run it with
  `ASYNCAO_SPEED_ENTRIES=15000` after a change to layout, styles or drawing; no time may grow faster than the list.
- A part that the program adds to an element, such as `::thumb` or `::scrollbar`, is a generated box that CSS styles.
  Its defaults are in the base styles in `src/ui/theme.cpp`, which are CSS too.
- What the program draws itself inside an element takes its looks from that element's style and CSS variables.

## Checks

The compiler warnings, clang-tidy (`ASYNCAO_CLANG_TIDY=ON`) and clazy (the `clazy` target, or
Analyze > Clang-Tidy and Clazy in Qt Creator) enforce what they can of these; review covers the rest.
The build that runs the tests has `ASYNCAO_QT_CHECKS=ON`; packages do not.
Tests also run in a Debug build with `ASYNCAO_SANITIZERS=address;undefined`, where Qt's own asserts are on.
