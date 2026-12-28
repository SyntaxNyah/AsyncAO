#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 SyntaxNyah
# SPDX-License-Identifier: GPL-3.0-or-later

# Prints a version's release notes: its CHANGELOG section, which the
# program shows when it offers the update, else the tag annotation, else a bare title.
# Usage: scripts/release-notes.sh <version>
set -euo pipefail

VERSION="${1:?usage: release-notes.sh <version>}"
CHANGELOG="$(dirname "${BASH_SOURCE[0]}")/../CHANGELOG.md"

notes="$(awk -v ver="$VERSION" '
	$1 == "##" && $2 == ver { grab = 1; next }
	grab && /^## / { exit }
	grab { print }
' "$CHANGELOG" | sed '/./,$!d')"

if [[ -z "$notes" ]]; then
	notes="$(git tag -l --format='%(contents)' "$VERSION")"
fi
echo "${notes:-AsyncAO $VERSION}"
