// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "images/animation.h"

#include <QByteArray>
#include <QFuture>
#include <QString>

#include <expected>
#include <variant>

class QThreadPool;

namespace ao::images {

// What comes after the last frame: how often the picture plays, 0 for ever.
struct End
{
    int plays = 0;
};

// The text says what is wrong with the picture.
using Decoded = std::expected<std::variant<Frame, End>, QString>;

// Decodes PNG, APNG, GIF, WebP and JPEG on the pool. Every frame is a result of its own, so that the first can be shown
// while the others are still being decoded; the last result is the End or an error. Cancelling the future stops after
// the current frame. Pictures of a higher priority start before others that still wait.
[[nodiscard]] QFuture<Decoded> decode(QThreadPool &pool, const QByteArray &file, int priority = 0);

// The whole picture at once, on this thread.
[[nodiscard]] std::expected<Animation, QString> decodeNow(const QByteArray &file);

} // namespace ao::images
