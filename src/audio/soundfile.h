// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "audio/frame.h"

#include <QByteArray>
#include <QString>

#include <expected>

namespace ao::audio {

// Decodes a short sound to the mixer's rate. What is longer than two minutes is cut off. Waits until it is done, so it
// belongs on a thread pool.
[[nodiscard]] std::expected<SoundPointer, QString> decodeSound(const QByteArray &file);

} // namespace ao::audio
