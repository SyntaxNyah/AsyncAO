# Copies of other projects

`aolib` is the Qt part of https://github.com/AO-Underground/aolib (`qt/`, without its tests) and its `conformance/`
vectors, at the local commit fd8e15c (branch `qt-codegen`). It is only here until aolib releases these changes; then
`CMakeLists.txt` downloads the release again and this folder goes. Changes belong into aolib itself, never into the copy.
