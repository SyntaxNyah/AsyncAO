// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "images/animation.h"

#include <algorithm>
#include <cmath>

namespace ao::images {

void Animation::append(const Frame &frame)
{
    const Time start = isEmpty() ? Time(0) : length();
    m_frames.append(frame);
    m_ends.append(start + frame.duration);
}

void Animation::finish(int plays)
{
    m_plays = plays;
    m_isComplete = true;
}

Animation Animation::playing(int plays) const
{
    Animation animation = *this;
    animation.m_plays = plays;
    return animation;
}

Animation Animation::atStart() const
{
    Animation animation;
    if (!isEmpty()) {
        animation.append(m_frames.constFirst());
    }
    animation.finish(1);
    return animation;
}

Animation Animation::withFramesUpTo(Time longest) const
{
    Animation animation;
    for (Frame frame : m_frames) {
        frame.duration = std::min(frame.duration, longest);
        animation.append(frame);
    }
    animation.m_plays = m_plays;
    animation.m_isComplete = m_isComplete;
    return animation;
}

QRect Animation::changedBetween(qsizetype one, qsizetype other) const
{
    QRect changed;
    for (qsizetype frame = std::min(one, other) + 1; frame <= std::max(one, other); ++frame) {
        changed |= m_frames.at(frame).changed;
    }
    return changed;
}

qsizetype Animation::frameAt(Time time) const
{
    const qsizetype last = size() - 1;
    if (last <= 0 || length() <= Time(0)) {
        return 0;
    }
    const bool isOver = m_isComplete ? m_plays > 0 && time >= length() * m_plays : time >= length();
    if (isOver) {
        return last;
    }
    const Time inPlay(std::fmod(time.count(), length().count()));
    return std::min(std::ranges::upper_bound(m_ends, inPlay) - m_ends.cbegin(), last);
}

std::optional<Time> Animation::nextStartOf(qsizetype frame, Time from) const
{
    if (frame < 0 || frame >= size()) {
        return std::nullopt;
    }
    const Time first = frame == 0 ? Time(0) : m_ends.at(frame - 1);
    if (from <= first) {
        return first;
    }
    if (!m_isComplete || size() < 2 || length() <= Time(0)) {
        return std::nullopt;
    }
    const double play = std::ceil((from - first) / length());
    return m_plays > 0 && play >= m_plays ? std::nullopt : std::optional(first + (length() * play));
}

std::optional<Time> Animation::nextChangeAfter(Time time) const
{
    if (size() < 2 || length() <= Time(0)) {
        return std::nullopt;
    }
    const qsizetype shown = frameAt(time);
    const qint64 shownKey = image(shown).cacheKey();
    // From the remainder, as frameAt() takes it: a quotient can be rounded into the next play.
    double play = std::round((time.count() - std::fmod(time.count(), length().count())) / length().count());
    if ((!m_isComplete && play > 0) || (m_plays > 0 && play >= m_plays)) {
        return std::nullopt;
    }
    // Once round at most: when no other image comes until then, none ever does.
    qsizetype frame = shown;
    for (qsizetype step = 0; step < size(); ++step) {
        const Time end = (length() * play) + m_ends.at(frame);
        if (++frame == size()) {
            frame = 0;
            ++play;
            if (!m_isComplete || (m_plays > 0 && play >= m_plays)) {
                return std::nullopt;
            }
        }
        if (image(frame).cacheKey() != shownKey) {
            return end;
        }
    }
    return std::nullopt;
}

} // namespace ao::images
