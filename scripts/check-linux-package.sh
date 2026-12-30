#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 SyntaxNyah
# SPDX-License-Identifier: GPL-3.0-or-later

# Whether a folder with a Linux program brings its libraries along: it may only need those listed here from the system,
# and no newer glibc or libstdc++ than Qt itself, which decide on which distributions it starts.
#
# Usage: scripts/check-linux-package.sh folder
set -euo pipefail

FOLDER="${1:?usage: check-linux-package.sh folder}"
READELF="${READELF:-readelf}"
NEWEST_GLIBC=2.34
NEWEST_LIBSTDCXX=3.4.29

# Part of every system with a desktop. A copy of ours would break the graphics driver, which is always the system's
# and loads the same libraries, or would not fit the system's settings (fontconfig).
FROM_THE_SYSTEM='
ld-linux-x86-64.so.2 libc.so.6 libm.so.6 libdl.so.2 libpthread.so.0 librt.so.1 libresolv.so.2 libutil.so.1
libstdc++.so.6 libgcc_s.so.1
libGL.so.1 libEGL.so.1 libGLX.so.0 libOpenGL.so.0 libGLdispatch.so.0 libdrm.so.2 libgbm.so.1
libX11.so.6 libX11-xcb.so.1 libxcb.so.1 libxcb-dri2.so.0 libxcb-dri3.so.0 libwayland-client.so.0
libICE.so.6 libSM.so.6 libuuid.so.1
libfontconfig.so.1 libfreetype.so.6 libharfbuzz.so.0 libexpat.so.1 libz.so.1
libasound.so.2 libcom_err.so.2 libgpg-error.so.0 libgmp.so.10
'

work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT

find "$FOLDER" -type f \( -name '*.so*' -o -path '*/bin/*' \) -print0 |
	xargs -0 "$READELF" -d -V 2>/dev/null >"$work/all" || true
if ! grep -q NEEDED "$work/all"; then
	echo "no programs or libraries in $FOLDER" >&2
	exit 1
fi

sed -n 's/.*NEEDED.*\[\(.*\)\].*/\1/p' "$work/all" | sort -u >"$work/needed"
{
	find "$FOLDER" -name '*.so*' -exec basename {} \;
	tr -s ' ' '\n' <<<"$FROM_THE_SYSTEM"
} | sort -u >"$work/there"

failed=0
missing="$(comm -23 "$work/needed" "$work/there")"
if [[ -n "$missing" ]]; then
	echo "not in the package:" >&2
	echo "$missing" >&2
	failed=1
fi

check_version() { # prefix newest
	local found
	found="$(grep -oE "\b$1_[0-9][0-9.]*" "$work/all" | sed "s/.*_//" | sort -uV | tail -1)"
	echo "$1 $found"
	if [[ "$(printf '%s\n' "$found" "$2" | sort -V | tail -1)" != "$2" ]]; then
		echo "$1 $found is newer than $2, which Qt needs" >&2
		failed=1
	fi
}
check_version GLIBC "$NEWEST_GLIBC"
check_version GLIBCXX "$NEWEST_LIBSTDCXX"
exit "$failed"
