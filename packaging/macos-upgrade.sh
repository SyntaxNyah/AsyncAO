#!/bin/sh
# SPDX-FileCopyrightText: 2026 SyntaxNyah
# SPDX-License-Identifier: GPL-3.0-or-later

# AsyncAO 2 installs this over its own program and starts it. It unpacks the app next to itself and opens that.
set -eu

cd "$(dirname "$0")"
archive=lib/asyncao.app.tar

if [ "$(sw_vers -productVersion | cut -d. -f1)" -lt 14 ]; then
	osascript -e 'display alert "This version of AsyncAO needs macOS 14.4 or newer." message "Version 2.3.0 on the release page of AsyncAO still runs on this Mac."' >/dev/null
	exit 1
fi

if [ -f "$archive" ]; then
	rm -rf .asyncao-unpack
	mkdir .asyncao-unpack
	tar -xf "$archive" -C .asyncao-unpack
	rm -rf asyncao.app
	mv .asyncao-unpack/asyncao.app .
	rmdir .asyncao-unpack
	rm "$archive"
	rmdir lib 2>/dev/null || true
fi

# The smoke test starts the app itself.
if [ "${ASYNCAO_OPEN:-yes}" = yes ]; then
	exec open asyncao.app
fi
