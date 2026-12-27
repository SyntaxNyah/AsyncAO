#!/usr/bin/env bash
# The one way to a package, for CI, releases and at home. The platform is the one this runs on.
#
# Usage: scripts/package.sh build [version] | pack | smoke
#   build  compile the program and install it with Qt's libraries into dist/stage; signing comes after this
#   pack   write the package to dist/assets
#   smoke  start the packed program and wait for its first frame
#
# CMake has to find Qt and a compiler: CMAKE_PREFIX_PATH, CXX and CC. On Windows, run it in Git Bash.
# The names of the packages are in packaging/release-assets.txt.
set -euo pipefail

cd "$(dirname "${BASH_SOURCE[0]}")/.."

COMMAND="${1:?usage: package.sh build [version] | pack | smoke}"
VERSION="${2:-dev}"

BUILD=build/package
STAGE=dist/stage
ASSETS=dist/assets
SMOKE=dist/smoke
TOOLS=dist/tools

case "$(uname -s)" in
MINGW* | MSYS* | CYGWIN*) PLATFORM=windows ;;
Linux) PLATFORM=linux ;;
Darwin) PLATFORM=macos ;;
*)
	echo "unsupported platform: $(uname -s)" >&2
	exit 2
	;;
esac

root="$PWD"
prefix="$STAGE"
options=()
case "$PLATFORM" in
windows)
	root="$(cygpath -m "$PWD")"
	options+=(-DCMAKE_INSTALL_BINDIR=.)
	;;
linux)
	prefix="$STAGE/usr"
	options+=(-DASYNCAO_PORTABLE=OFF)
	;;
macos)
	options+=(-DASYNCAO_PORTABLE=OFF)
	;;
esac

build() {
	local release="${VERSION#v}"
	if [[ "$VERSION" == dev ]]; then
		release=""
	fi
	rm -rf "$STAGE" "$ASSETS"
	mkdir -p "$STAGE" "$ASSETS"
	# The last flag keeps the folders of this computer out of the program.
	cmake -S . -B "$BUILD" -G Ninja -DCMAKE_BUILD_TYPE=Release -DASYNCAO_RELEASE_VERSION="$release" \
		-DCMAKE_INSTALL_PREFIX="$root/$prefix" -DCMAKE_CXX_FLAGS="-ffile-prefix-map=$root/=" "${options[@]}"
	cmake --build "$BUILD" --target asyncao
	cmake --install "$BUILD" --strip
}

pack_windows() {
	# The updater expects the program at the top of the archive.
	(cd "$STAGE" && cmake -E tar cf "$root/$ASSETS/AsyncAO-Qt-windows-x86_64.zip" --format=zip -- *)
}

fetch() { # url sha256 file
	if [[ ! -f "$3" ]]; then
		# GitHub's downloads answer 504 for minutes at a time.
		curl -fsSL --retry 6 --retry-delay 15 --retry-all-errors "$1" -o "$3.download"
		echo "$2  $3.download" | sha256sum -c -
		mv "$3.download" "$3"
		chmod +x "$3"
	fi
}

pack_linux() {
	mkdir -p "$TOOLS"
	fetch https://github.com/linuxdeploy/linuxdeploy/releases/download/1-alpha-20251107-1/linuxdeploy-x86_64.AppImage \
		c20cd71e3a4e3b80c3483cef793cda3f4e990aca14014d23c544ca3ce1270b4d "$TOOLS/linuxdeploy"
	fetch https://github.com/linuxdeploy/linuxdeploy-plugin-appimage/releases/download/1-alpha-20250213-1/linuxdeploy-plugin-appimage-x86_64.AppImage \
		992d502a248e14ab185448ddf6f6e7d25558cb84d4623c354c3af350c25fccb3 "$TOOLS/linuxdeploy-plugin-appimage"
	mkdir -p "$TOOLS/icon"
	cp src/app/themes/default/images/mayo.png "$TOOLS/icon/asyncao.png"
	# CMake has brought Qt along; this adds the system's libraries that Qt's plugins need and not every Linux has.
	# Not with go-appimage, as AO2-Client does: it stops because Qt 6.12 has no "qt_prfxpath", and leaves out the
	# multimedia plugins of Qt 6.
	# The runners have no FUSE, so the tools unpack themselves.
	PATH="$PWD/$TOOLS:$PATH" APPIMAGE_EXTRACT_AND_RUN=1 NO_STRIP=1 \
		LDAI_OUTPUT="$ASSETS/AsyncAO-Qt-linux-x86_64.AppImage" \
		"$TOOLS/linuxdeploy" --appdir "$STAGE" \
		--deploy-deps-only "$STAGE/usr/bin" --deploy-deps-only "$STAGE/usr/plugins/platforms" \
		--desktop-file packaging/asyncao.desktop --icon-file "$TOOLS/icon/asyncao.png" --output appimage
}

pack_macos() {
	ln -s /Applications "$STAGE/Applications"
	hdiutil create -volname AsyncAO -srcfolder "$STAGE" -format UDZO -ov "$ASSETS/AsyncAO-Qt-macos-arm64.dmg"
}

# The start screen would load the public server lists.
first_frame=(--exit-after-first-frame --screen settings)

# With only the system's own folders in PATH, so that a missing library is noticed.
smoke_windows() {
	(cd "$SMOKE" && cmake -E tar xf "$root/$ASSETS/AsyncAO-Qt-windows-x86_64.zip")
	PATH="$(cygpath -u "$SYSTEMROOT")/System32" "$SMOKE/asyncao.exe" "${first_frame[@]}"
}

smoke_linux() {
	env -u LD_LIBRARY_PATH APPIMAGE_EXTRACT_AND_RUN=1 XDG_DATA_HOME="$PWD/$SMOKE" \
		xvfb-run -a "$ASSETS/AsyncAO-Qt-linux-x86_64.AppImage" "${first_frame[@]}"
}

smoke_macos() {
	hdiutil attach "$ASSETS/AsyncAO-Qt-macos-arm64.dmg" -mountpoint "$SMOKE" -nobrowse -readonly
	"$SMOKE/asyncao.app/Contents/MacOS/asyncao" "${first_frame[@]}"
	hdiutil detach "$SMOKE"
}

case "$COMMAND" in
build)
	build
	;;
pack)
	"pack_$PLATFORM"
	ls -l "$ASSETS"
	;;
smoke)
	rm -rf "$SMOKE"
	mkdir -p "$SMOKE"
	"smoke_$PLATFORM"
	;;
*)
	echo "unknown command: $COMMAND" >&2
	exit 2
	;;
esac
