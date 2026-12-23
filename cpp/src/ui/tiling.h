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
    Corners<double> clipRadii{};
};
[[nodiscard]] BackgroundAreas backgroundAreasOf(const Box &box, const BackgroundLayer &layer);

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

} // namespace ao::ui
