# C++ rules

## Ownership and pointers

- A raw pointer or reference never owns anything.
- A QObject is owned by its parent, or by a `std::unique_ptr` when it has none; never by both.
- Everything else is owned by `std::unique_ptr`; `std::shared_ptr` only when ownership really is shared.
- A weak reference to a QObject is a `QPointer`: it becomes null when the object is destroyed.
- No `QScopedPointer`, `QSharedPointer` or `QWeakPointer`: `std::unique_ptr`, `std::shared_ptr` and
  `std::weak_ptr` do the same. A `const std::unique_ptr` cannot be moved, like `QScopedPointer`.
- An object that lives on another thread is deleted with `deleteLater()`.
- Buffers are `std::span`, `std::array` or a container, never a pointer and a length.

## Checks

The compiler warnings, clang-tidy (`ASYNCAO_CLANG_TIDY=ON`) and clazy (the `clazy` target, or
Analyze > Clang-Tidy and Clazy in Qt Creator) enforce what they can of these; review covers the rest.
