#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 SyntaxNyah
# SPDX-License-Identifier: GPL-3.0-or-later

# Signs the app with a Developer ID and has Apple notarize it. Without a certificate it gets the signature that ARM
# Macs need to start it at all. Fails if a certificate exists and signing breaks. See docs/CODE-SIGNING.md.
set -euo pipefail

APP=dist/stage/asyncao.app

if [[ -z "${APPLE_P12_BASE64:-}" ]]; then
	codesign --force --deep --sign - "$APP"
	echo "::notice::No APPLE_CODESIGN_P12_BASE64 secret: shipping an ad-hoc-signed, unnotarized macOS build."
	exit 0
fi

keychain="$RUNNER_TEMP/asyncao.keychain-db"
keychain_password="$(uuidgen)"
trap 'security delete-keychain "$keychain" || true; rm -f "$RUNNER_TEMP/cert.p12"' EXIT
security create-keychain -p "$keychain_password" "$keychain"
security set-keychain-settings -lut 21600 "$keychain"
security unlock-keychain -p "$keychain_password" "$keychain"
base64 --decode <<<"$APPLE_P12_BASE64" >"$RUNNER_TEMP/cert.p12"
security import "$RUNNER_TEMP/cert.p12" -k "$keychain" -P "$APPLE_P12_PASSWORD" -T /usr/bin/codesign
security set-key-partition-list -S apple-tool:,apple: -k "$keychain_password" "$keychain"
# shellcheck disable=SC2046 # one word per keychain
security list-keychains -d user -s "$keychain" $(security list-keychains -d user | tr -d '"')

sign() {
	codesign --force --options runtime --timestamp --sign "$APPLE_IDENTITY" "$1"
}

# Notarization requires nested code to be signed before the code that loads it.
find "$APP/Contents" -name '*.dylib' -type f | while read -r library; do
	sign "$library"
done
for framework in "$APP"/Contents/Frameworks/*.framework; do
	sign "$framework"
done
sign "$APP"
codesign --verify --deep --strict --verbose=2 "$APP"

if [[ -z "${APPLE_ID:-}" || -z "${APPLE_ID_PASSWORD:-}" || -z "${APPLE_TEAM_ID:-}" ]]; then
	echo "::notice::Codesigned but not notarized: no APPLE_NOTARY_* secrets."
	exit 0
fi
ditto -c -k --keepParent "$APP" "$RUNNER_TEMP/notarize.zip"
xcrun notarytool submit "$RUNNER_TEMP/notarize.zip" \
	--apple-id "$APPLE_ID" --password "$APPLE_ID_PASSWORD" --team-id "$APPLE_TEAM_ID" --wait
# With this the app also starts on a Mac that is offline.
xcrun stapler staple "$APP"
