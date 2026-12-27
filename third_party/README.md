# Copies of other projects

`aolib` is the Qt part of https://github.com/AO-Underground/aolib (`qt/`, without its tests) and its `conformance/`
vectors, at the local commit 526ae23 (branch `qt-codegen`). It is only here until aolib releases these changes; then
`CMakeLists.txt` downloads the release again and this folder goes. Changes belong into aolib itself, never into the copy.

`apng` builds animated PNG support from two downloads and holds the patches for them:

- `libpng-apng.patch` is the APNG patch for libpng 1.6.59 from https://sourceforge.net/projects/apng/, unchanged. A newer
  libpng needs the patch made for it.
- `qtapng.patch` changes https://github.com/jurplel/QtApng 1.3.0: it checks the size of a picture before it reserves
  memory, reads a delay over 0 as hundredths of a second, counts repeats as Qt does, stops after an error, and copies and
  blends whole frames through `QPainter`, which is about four times as fast. It goes once QtApng has these changes.
