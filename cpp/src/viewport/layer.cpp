#include "viewport/layer.h"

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

ShownLayer shownAt(const Layer &layer, images::Time time, QSizeF stage)
{
    const qsizetype frame = layer.picture.frameAt(time - layer.start);
    const QSizeF size = layer.picture.image(frame).size();
    const bool growsByAo2Rules = layer.fit == Fit::Height && size.height() < stage.height();
    return {.picture = layer.picture,
            .frame = frame,
            .place = placeFor(layer, size, stage),
            .isMirrored = layer.isMirrored,
            .hasHardPixels
            = layer.scaling == Scaling::Pixels || (layer.scaling == Scaling::Automatic && growsByAo2Rules)};
}

} // namespace ao::viewport
