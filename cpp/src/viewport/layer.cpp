#include "viewport/layer.h"

#include <QTransform>

namespace ao::viewport {

namespace {

QRectF placeFor(const Layer &layer, QSizeF picture, QSizeF stage)
{
    const QSizeF size = layer.fit == Fit::Stretch
        ? stage
        : QSizeF(picture.width() * stage.height() / picture.height(), stage.height());
    return {QPointF(((stage.width() - size.width()) / 2) + (layer.offset.x() * stage.width()),
                    layer.offset.y() * stage.height()),
            size};
}

} // namespace

bool ShownLayer::isReduced() const
{
    return !hasHardPixels && (place.width() < image().width() || place.height() < image().height());
}

QRectF ShownLayer::placeOf(const QRectF &part) const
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
        return placeOf(part);
    }
    QTransform turn;
    turn.translate(place.center().x(), place.center().y());
    turn.rotate(look->angle);
    turn.translate(-place.center().x(), -place.center().y());
    const QRectF turned = turn.mapRect(placeOf(part));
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
                     .place = placeFor(layer, size, stage),
                     .isMirrored = layer.isMirrored != layer.look.isMirrored,
                     .hasHardPixels
                     = layer.scaling == Scaling::Pixels || (layer.scaling == Scaling::Automatic && growsByAo2Rules),
                     .look = std::nullopt};
    if (!layer.look.isUsual()) {
        // On the viewport's clock, so that nothing jumps when the character begins to speak.
        shown.look = lookAt(layer.look, time, stage);
        shown.place = placeWith(layer.look, shown.place, time, stage);
    }
    return shown;
}

} // namespace ao::viewport
