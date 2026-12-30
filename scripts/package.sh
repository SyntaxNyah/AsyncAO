#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 SyntaxNyah
# SPDX-License-Identifier: GPL-3.0-or-later

# The one way to a package, for CI, releases and at home. The platform is the one this runs on.
#
# Usage: scripts/package.sh build [version] | pack | smoke | flatpak
#   build  compile the program and install it with Qt's libraries into dist/stage; signing comes after this
#   pack   write the package to dist/assets
#   smoke  start the packed program and wait for its first frame
#   flatpak  make a Flatpak out of the AppImage in dist/assets
#
# CMake has to find Qt and a compiler: CMAKE_PREFIX_PATH, CXX and CC. On Windows, run it in Git Bash.
# On Linux, build on AlmaLinux 9: its glibc and libstdc++ are the oldest that Qt works with, and a package needs at least
# those it was built with. The names of the packages are in packaging/release-assets.txt.
set -euo pipefail

cd "$(dirname "${BASH_SOURCE[0]}")/.."

COMMAND="${1:?usage: package.sh build [version] | pack | smoke | flatpak}"
VERSION="${2:-dev}"

BUILD=build/package
STAGE=dist/stage
ASSETS=dist/assets
SMOKE=dist/smoke
TOOLS=dist/tools
APPIMAGE=AsyncAO-linux-x86_64.AppImage
ZIP=asyncao-windows-x86_64-bundle.zip
TARBALL=asyncao-macos-bundle-arm64.tar.gz
DMG=AsyncAO-macos.dmg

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
	# The updater of AsyncAO 2 refuses an archive with folders, so the program unpacks them at its first start.
	(
		cd "$STAGE"
		rm -f asyncao.files
		cmake -E tar cf asyncao.files --format=zip -- */
		find . -maxdepth 1 -type f -printf '%P\n' | LC_ALL=C sort >"$root/dist/files.txt"
		cmake -E tar cf "$root/$ASSETS/$ZIP" --format=zip --files-from="$root/dist/files.txt"
	)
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

	# It would bring all of GTK along. The portal gives every desktop's own file dialog and needs only D-Bus.
	rm -f "$STAGE/usr/plugins/platformthemes/libqgtk3.so"
	mkdir -p "$STAGE/apprun-hooks"
	echo 'export QT_QPA_PLATFORMTHEME=xdgdesktopportal' >"$STAGE/apprun-hooks/dialogs.sh"

	# CMake has brought Qt along. This adds what Qt needs, except for what check-linux-package.sh lists.
	# Not with go-appimage, as AO2-Client does: it stops because Qt 6.12 has no "qt_prfxpath", and leaves out the
	# multimedia plugins of Qt 6.
	local dependencies=()
	for folder in "$STAGE"/usr/plugins/*/; do
		dependencies+=(--deploy-deps-only "$folder")
	done
	# Qt opens OpenSSL by name, so nothing shows that it is needed.
	for library in libssl.so.3 libcrypto.so.3; do
		dependencies+=(--library "$(ldconfig -p | awk -v name="$library" '$1 == name && /x86-64/ { print $NF; exit }')")
	done
	# The build machines have no FUSE, so the tools unpack themselves.
	export PATH="$PWD/$TOOLS:$PATH" APPIMAGE_EXTRACT_AND_RUN=1 NO_STRIP=1
	"$TOOLS/linuxdeploy" --appdir "$STAGE" "${dependencies[@]}" \
		--desktop-file packaging/asyncao.desktop --icon-file "$TOOLS/icon/asyncao.png"
	bash scripts/check-linux-package.sh "$STAGE/usr"
	# The licences of the libraries that came from the system, and those that AlmaLinux leaves out.
	local package licenses="$STAGE/usr/share/doc/asyncao"
	cp packaging/licenses-linux/*.txt "$licenses/"
	for library in "$STAGE"/usr/lib/*.so*; do
		package="$(rpm -qf --queryformat '%{NAME}\n' "/usr/lib64/$(basename "$library")" 2>/dev/null | head -1)" || continue
		for file in "/usr/share/licenses/$package"/* "/usr/share/doc/$package"/{COPYING,LICENSE}*; do
			if [[ -f "$file" ]]; then
				install -D -m 644 "$file" "$licenses/$package/$(basename "$file")"
			fi
		done
	done
	LDAI_OUTPUT="$ASSETS/$APPIMAGE" "$TOOLS/linuxdeploy-plugin-appimage" --appdir "$STAGE"
}

# The same files as in the AppImage, so that there is one set of libraries to look after. What an AppImage takes from the
# system comes from the runtime here.
flatpak_linux() {
	local id=io.github.SyntaxNyah.AsyncAO.Qt runtime=25.08
	local work=dist/flatpak image="$PWD/$ASSETS/$APPIMAGE"
	rm -rf "$work"
	mkdir -p "$work"
	chmod +x "$image"
	(cd "$work" && "$image" --appimage-extract >/dev/null)

	flatpak --user remote-add --if-not-exists flathub https://flathub.org/repo/flathub.flatpakrepo
	flatpak --user install -y --noninteractive flathub \
		"org.freedesktop.Platform//$runtime" "org.freedesktop.Sdk//$runtime"
	flatpak build-init "$work/app" "$id" org.freedesktop.Sdk org.freedesktop.Platform "$runtime"
	cp -a "$work/squashfs-root/usr/." "$work/app/files/"
	rm -rf "$work/app/files/share/applications" "$work/app/files/share/icons"
	mkdir -p "$work/app/files/share/applications" "$work/app/files/share/metainfo"
	sed "s/^Icon=.*/Icon=$id/" packaging/asyncao.desktop >"$work/app/files/share/applications/$id.desktop"
	cp "packaging/flatpak/$id.metainfo.xml" "$work/app/files/share/metainfo/"
	install -D -m 644 src/app/themes/default/images/mayo.png \
		"$work/app/files/share/icons/hicolor/512x512/apps/$id.png"
	# Files of the player come through the file dialog, which needs no permission. The others are for passwords and
	# Discord.
	flatpak build-finish "$work/app" --command=asyncao \
		--share=ipc --share=network --socket=wayland --socket=fallback-x11 --socket=pulseaudio --device=dri \
		--talk-name=org.freedesktop.secrets --talk-name=org.freedesktop.Notifications \
		--filesystem=xdg-run/discord-ipc-0
	flatpak build-export "$work/repo" "$work/app"
	flatpak build-bundle "$work/repo" "$ASSETS/AsyncAO-linux-x86_64.flatpak" "$id" \
		--runtime-repo=https://flathub.org/repo/flathub.flatpakrepo
}

pack_macos() {
	# For the updater of AsyncAO 2, which knows a program and a folder lib and drops the links that Qt needs.
	local upgrade=dist/upgrade
	rm -rf "$upgrade"
	mkdir -p "$upgrade/lib"
	tar -cf "$upgrade/lib/asyncao.app.tar" -C "$STAGE" asyncao.app
	install -m 755 packaging/macos-upgrade.sh "$upgrade/asyncao-macos-arm64"
	tar -czf "$ASSETS/$TARBALL" -C "$upgrade" asyncao-macos-arm64 lib/asyncao.app.tar

	ln -s /Applications "$STAGE/Applications"
	hdiutil create -volname AsyncAO -srcfolder "$STAGE" -format UDZO -ov "$ASSETS/$DMG"
}

# The start screen would load the public server lists.
first_frame=(--exit-after-first-frame --screen settings)

# With only the system's own folders in PATH, so that a missing library is noticed.
smoke_windows() {
	(cd "$SMOKE" && cmake -E tar xf "$root/$ASSETS/$ZIP")
	PATH="$(cygpath -u "$SYSTEMROOT")/System32" "$SMOKE/asyncao.exe" "${first_frame[@]}"
}

smoke_linux() {
	chmod +x "$ASSETS/$APPIMAGE"
	env -u LD_LIBRARY_PATH APPIMAGE_EXTRACT_AND_RUN=1 XDG_DATA_HOME="$PWD/$SMOKE" \
		xvfb-run -a "$ASSETS/$APPIMAGE" "${first_frame[@]}"
}

smoke_macos() {
	hdiutil attach "$ASSETS/$DMG" -mountpoint "$SMOKE" -nobrowse -readonly
	"$SMOKE/asyncao.app/Contents/MacOS/asyncao" "${first_frame[@]}"
	hdiutil detach "$SMOKE"

	tar -xzf "$ASSETS/$TARBALL" -C "$SMOKE"
	ASYNCAO_OPEN=no "$SMOKE/asyncao-macos-arm64"
	"$SMOKE/asyncao.app/Contents/MacOS/asyncao" "${first_frame[@]}"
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
flatpak)
	"flatpak_$PLATFORM"
	;;
*)
	echo "unknown command: $COMMAND" >&2
	exit 2
	;;
esac
