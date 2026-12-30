// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include <QImage>
#include <QList>
#include <QRect>

#include <chrono>
#include <optional>

namespace ao::images {

using Time = std::chrono::duration<double, std::milli>;

// One frame of a picture, ready for the graphics card. Frames that look the same share one image, so whoever shows them
// sees by its cacheKey() that there is nothing to draw.
struct Frame
{
    QImage image;
    Time duration{0};
    // The part outside of which nothing can be seen.
    QRect visible{}; // NOLINT(readability-redundant-member-init)
    // The part outside of which it looks like the frame before it.
    QRect changed{}; // NOLINT(readability-redundant-member-init)
};

// A picture that may move, as far as it is decoded. Times count from the moment it started to play.
class Animation
{
public:
    // The next frame, in the order in which they play.
    void append(const Frame &frame);
    // No more frames follow. It plays this often and stays on its last frame; 0 is for ever.
    void finish(int plays);

    // The same picture, played this often; 0 is for ever.
    [[nodiscard]] Animation playing(int plays) const;
    // Only the first frame, which stays.
    [[nodiscard]] Animation atStart() const;
    // No frame stays longer than this.
    [[nodiscard]] Animation withFramesUpTo(Time longest) const;
    // The length of playing it once. There must be at least one frame.
    [[nodiscard]] Time length() const { return m_ends.constLast(); }

    [[nodiscard]] bool isEmpty() const { return m_frames.isEmpty(); }
    [[nodiscard]] qsizetype size() const { return m_frames.size(); }
    [[nodiscard]] const QImage &image(qsizetype frame) const { return m_frames.at(frame).image; }
    [[nodiscard]] QRect visible(qsizetype frame) const { return m_frames.at(frame).visible; }
    // The part outside of which two frames look the same, whichever of them comes first.
    [[nodiscard]] QRect changedBetween(qsizetype one, qsizetype other) const;

    // While frames are still missing, the last one stays until the next has come.
    [[nodiscard]] qsizetype frameAt(Time time) const;
    // The first moment from then on at which this frame begins to show; nothing when that is never or not known yet.
    [[nodiscard]] std::optional<Time> nextStartOf(qsizetype frame, Time from) const;
    // When another image has to be drawn; nothing when it stays as it is, or until another frame has come.
    [[nodiscard]] std::optional<Time> nextChangeAfter(Time time) const;

private:
    QList<Frame> m_frames;
    // When each frame ends, counted from the start of a play.
    QList<Time> m_ends;
    int m_plays = 0;
    bool m_isComplete = false;
};

} // namespace ao::images
