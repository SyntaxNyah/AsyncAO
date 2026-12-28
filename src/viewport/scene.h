// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "viewport/layer.h"

#include <QList>
#include <QRect>
#include <QSize>

namespace ao::viewport {

// Layers of one moment, those in front last.
using Shown = QList<ShownLayer>;

// The areas of the stage, in pixels, that have to be drawn again to get from one moment to the other. They do not
// overlap.
[[nodiscard]] QList<QRect> changedAreas(const Shown &before, const Shown &after, QSize stage);

// The hindmost layer that can be seen in an area; -1 when the empty stage shows through all of them.
[[nodiscard]] qsizetype hindmostSeen(const Shown &layers, const QRect &area);

// The part of a frame that is kept on the graphics card and drawn: what can be seen, and a pixel around it, so that its
// edges fade out as those of the whole picture do.
[[nodiscard]] QRect keptPart(const images::Animation &picture, qsizetype frame);

// A frame that is, or soon will be, needed on the graphics card.
struct WantedFrame
{
    QImage image;
    QRect part;
    bool hasSmallerCopies = false;
};

// The frames to have on the graphics card, the most urgent first: those that show now, then those that follow, then
// those of the layers that come next. No more than fit into a number of bytes, except for those that show now.
[[nodiscard]] QList<WantedFrame> wantedFrames(const Shown &now, const Shown &next, qint64 mostBytes);
// What one takes on the graphics card.
[[nodiscard]] qint64 bytesOf(const WantedFrame &frame);

} // namespace ao::viewport
