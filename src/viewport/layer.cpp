// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "viewport/layer.h"

#include <QTransform>

#include <algorithm>

namespace ao::viewport {

namespace {

// How often something that moves is drawn.
constexpr images::Time movementStep{16};

QRectF areaFor(const Layer &layer, images::Time time, QSizeF picture, QSizeF stage)
{
    const QPointF offset = layer.slide ? slidTo(*layer.slide, layer.offset, time) : layer.offset;
    const QPointF jolt = layer.shake ? joltAt(*layer.shake, time) * stage.height() : QPointF();
    const QSizeF size = layer.fit == Fit::Stretch
        ? stage
        : QSizeF(picture.width() * stage.height() / picture.height(), stage.height());
    const QPointF place(((stage.width() - size.width()) / 2) + (offset.x() * stage.width()),
                        offset.y() * stage.height());
    return {place + jolt, size};
}

} // namespace

std::optional<images::Time> nextMovementAfter(const Layer &layer, images::Time time)
{
    std::optional<images::Time> next;
    const auto moves = [&next, time](images::Time start, images::Time length) {
        if (time < start + length) {
            const images::Time moment = std::max(start, time + movementStep);
            next = std::min(next.value_or(moment), moment);
        }
    };
    if (layer.look.moves()) {
        next = time + movementStep;
    }
    if (layer.slide) {
        moves(layer.slide->start, layer.slide->length);
    }
    if (layer.shake) {
        moves(layer.shake->start, lengthOf(*layer.shake));
    }
    return next;
}

bool ShownLayer::isReduced() const
{
    return !hasHardPixels && (place.width() < image().width() || place.height() < image().height());
}

QRectF ShownLayer::unturnedAreaOf(const QRectF &part) const
{
    const double scaleX = place.width() / image().width();
    const double scaleY = place.height() / image().height();
    const double fromLeft = isMirrored ? image().width() - part.right() : part.left();
    return {place.left() + (fromLeft * scaleX), place.top() + (part.top() * scaleY), part.width() * scaleX,
            part.height() * scaleY};
}

QRectF ShownLayer::areaOf(const QRectF &part) const
{
    if (!look) {
        return unturnedAreaOf(part);
    }
    QTransform turn;
    turn.translate(place.center().x(), place.center().y());
    turn.rotate(look->angle);
    turn.translate(-place.center().x(), -place.center().y());
    const QRectF turned = turn.mapRect(unturnedAreaOf(part));
    QRectF area;
    for (const Copy &copy : look->copies) {
        area |= turned.translated(copy.moved);
    }
    return area;
}

ShownLayer shownAt(const Layer &layer, images::Time time, QSizeF stage)
{
    const qsizetype frame = layer.picture.frameAt(time - layer.start);
    const QSizeF size = layer.picture.image(frame).size();
    const bool growsByAo2Rules = layer.fit == Fit::Height && size.height() < stage.height();
    ShownLayer shown{.picture = layer.picture,
                     .frame = frame,
                     .place = areaFor(layer, time, size, stage),
                     .isMirrored = layer.isMirrored != layer.look.isMirrored,
                     .hasHardPixels
                     = layer.scaling == Scaling::Pixels || (layer.scaling == Scaling::Automatic && growsByAo2Rules),
                     .look = std::nullopt};
    if (!layer.look.isUsual()) {
        // On the viewport's clock, so that nothing jumps when the character begins to speak.
        shown.look = lookAt(layer.look, time, stage);
        shown.place = areaWithLook(layer.look, shown.place, time, stage);
    }
    return shown;
}

} // namespace ao::viewport
