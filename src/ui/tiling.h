// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "ui/background.h"
#include "ui/layout.h"

#include <QList>
#include <QRectF>
#include <QSizeF>

#include <optional>

namespace ao::ui {

// One layer of an element's background: the values of every list at its place.
struct BackgroundLayer
{
    const BackgroundImage *image = nullptr;
    BackgroundSize size;
    BackgroundPosition position;
    BackgroundRepeat repeat;
    BackgroundBox origin = BackgroundBox::PaddingBox;
    BackgroundBox clip = BackgroundBox::BorderBox;
};
// The layers from the nearest to the farthest, as written.
[[nodiscard]] QList<BackgroundLayer> backgroundLayersOf(const ComputedStyle &style);

// Where a layer's tiles are put and where they are cut off.
struct BackgroundAreas
{
    QRectF origin;
    QRectF clip;
    Corners<Radius> clipRadii{};
};
// For a box that is drawn with this size.
[[nodiscard]] BackgroundAreas backgroundAreasOf(const Box &box, const BackgroundLayer &layer, QSizeF size,
                                                double pixelRatio);

// The tiles of one layer. They lie in a grid, which starts at the origin and goes on in the directions that repeat.
struct Tiling
{
    // The part of the element that gets drawn.
    QRectF area;
    QPointF origin;
    QSizeF tile;
    // Empty space after each tile.
    QSizeF gap;
    bool repeatsX = false;
    bool repeatsY = false;
};

// Nothing when no tile is visible. Without a picture size, the tile is as large as the area it is placed in. With
// a pixel ratio, pictures lie on whole pixels of the screen.
[[nodiscard]] std::optional<Tiling> placeTiles(const BackgroundLayer &layer, const BackgroundAreas &areas,
                                               std::optional<QSizeF> pictureSize, double pixelRatio);

// What a border picture covers: the element, and as far around it as it reaches out. Only the element without one.
[[nodiscard]] QRectF borderImageAreaOf(const ComputedStyle &style, QSizeF size);

// One of the up to nine pieces of a border picture.
struct BorderSlice
{
    // The part of the picture that it shows, as shares of the whole.
    QRectF source;
    Tiling tiling;
};
// The pieces of the style's border picture around an element of this size, in the element's coordinates.
[[nodiscard]] QList<BorderSlice> sliceBorderImage(const ComputedStyle &style, QSizeF size, QSizeF pictureSize,
                                                  double pixelRatio);

} // namespace ao::ui
