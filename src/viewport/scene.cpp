// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "viewport/scene.h"

#include <QSet>

#include <algorithm>

namespace ao::viewport {

namespace {

// Every pixel that a part of a layer's picture can have an effect on.
QRect touchedPixels(const ShownLayer &layer, const QRect &part, QSize stage)
{
    if (part.isEmpty()) {
        return {};
    }
    // Smoothing mixes a pixel of the picture with its neighbours, and smaller copies reach a few pixels of the stage.
    constexpr int usualNeighbours = 1;
    constexpr int pixelArtBlock = 6;
    const bool isPixelArt = layer.look && layer.look->filter == look::Filter::PixelArt;
    const int neighbours = isPixelArt ? pixelArtBlock : usualNeighbours;
    constexpr int reachOfSmallerCopies = 4;
    const QRectF grown = part.adjusted(-neighbours, -neighbours, neighbours, neighbours);
    QRect touched = layer.areaOf(grown).toAlignedRect();
    if (layer.isReduced()) {
        touched.adjust(-reachOfSmallerCopies, -reachOfSmallerCopies, reachOfSmallerCopies, reachOfSmallerCopies);
    }
    return touched.intersected(QRect(QPoint(), stage));
}

QRect visiblePixels(const ShownLayer &layer, QSize stage)
{
    return touchedPixels(layer, layer.picture.visible(layer.frame), stage);
}

// Whether both look the same outside of what changes between their frames.
bool differOnlyInFrame(const ShownLayer &a, const ShownLayer &b)
{
    if (a.picture.image(0).cacheKey() != b.picture.image(0).cacheKey() || a.place != b.place
        || a.isMirrored != b.isMirrored || a.hasHardPixels != b.hasHardPixels || a.look != b.look) {
        return false;
    }
    // The smaller copies of a picture come out differently when its edges are cut off at another place.
    return !a.isReduced() || keptPart(a.picture, a.frame) == keptPart(b.picture, b.frame);
}

// Joins it with those it overlaps, which can make it overlap others.
void addArea(QList<QRect> &areas, QRect area)
{
    if (area.isEmpty()) {
        return;
    }
    while (true) {
        const auto overlapping = std::ranges::find_if(
            std::as_const(areas), [&area](const QRect &changedArea) { return changedArea.intersects(area); });
        if (overlapping == areas.cend()) {
            areas.append(area);
            return;
        }
        area |= *overlapping;
        areas.erase(overlapping);
    }
}

} // namespace

QList<QRect> changedAreas(const Shown &before, const Shown &after, QSize stage)
{
    QList<QRect> areas;
    for (qsizetype i = 0; i < std::max(before.size(), after.size()); ++i) {
        if (i < before.size() && i < after.size() && differOnlyInFrame(before.at(i), after.at(i))) {
            const ShownLayer &layer = after.at(i);
            const qsizetype frameBefore = before.at(i).frame;
            addArea(areas, touchedPixels(layer, layer.picture.changedBetween(frameBefore, layer.frame), stage));
            continue;
        }
        if (i < before.size()) {
            addArea(areas, visiblePixels(before.at(i), stage));
        }
        if (i < after.size()) {
            addArea(areas, visiblePixels(after.at(i), stage));
        }
    }
    return areas;
}

qsizetype hindmostSeen(const Shown &layers, const QRect &area)
{
    for (qsizetype i = layers.size() - 1; i >= 0; --i) {
        if (!layers.at(i).look && !layers.at(i).image().hasAlphaChannel()
            && layers.at(i).place.contains(QRectF(area))) {
            return i;
        }
    }
    return -1;
}

QRect keptPart(const images::Animation &picture, qsizetype frame)
{
    const QRect visible = picture.visible(frame);
    return visible.isEmpty() ? QRect() : visible.adjusted(-1, -1, 1, 1).intersected(picture.image(frame).rect());
}

qint64 bytesOf(const WantedFrame &frame)
{
    constexpr qint64 bytesPerPixel = 4;
    const qint64 bytes = bytesPerPixel * frame.part.width() * frame.part.height();
    // Each smaller copy has a quarter of the pixels of the one before it, a third in all.
    constexpr qint64 shareOfCopies = 3;
    return frame.hasSmallerCopies ? bytes + (bytes / shareOfCopies) : bytes;
}

QList<WantedFrame> wantedFrames(const Shown &now, const Shown &next, qint64 mostBytes)
{
    QList<WantedFrame> wanted;
    QSet<std::pair<qint64, bool>> known;
    qint64 bytes = 0;
    const auto add = [&](const ShownLayer &layer, qsizetype frame) {
        const QImage &image = layer.picture.image(frame);
        const WantedFrame wantedFrame{
            .image = image, .part = keptPart(layer.picture, frame), .hasSmallerCopies = layer.isReduced()};
        const std::pair key(image.cacheKey(), wantedFrame.hasSmallerCopies);
        if (!wantedFrame.part.isEmpty() && !known.contains(key)) {
            known.insert(key);
            bytes += bytesOf(wantedFrame);
            wanted.append(wantedFrame);
        }
    };
    // The next frame of every layer before the one after it, as all of them play at once. False when it is full.
    const auto addFollowing = [&](const Shown &layers, qsizetype first) {
        qsizetype longest = 0;
        for (const ShownLayer &layer : layers) {
            longest = std::max(longest, layer.picture.size());
        }
        for (qsizetype step = first; step < longest; ++step) {
            for (const ShownLayer &layer : layers) {
                if (step < layer.picture.size()) {
                    add(layer, (layer.frame + step) % layer.picture.size());
                }
                if (bytes > mostBytes) {
                    wanted.removeLast();
                    return false;
                }
            }
        }
        return true;
    };
    for (const ShownLayer &layer : now) {
        add(layer, layer.frame);
    }
    if (bytes <= mostBytes && addFollowing(now, 1)) {
        addFollowing(next, 0);
    }
    return wanted;
}

} // namespace ao::viewport
