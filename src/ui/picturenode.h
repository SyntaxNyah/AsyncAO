// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "ui/tiling.h"

#include <QImage>
#include <QObject>
#include <QQuickWindow>
#include <QSGGeometryNode>
#include <QSGTexture>

#include <memory>
#include <unordered_map>

namespace ao::ui {

// How a picture is read when it is shown in another size.
enum class Sampling {
    Smooth,
    // For a picture that is shown much smaller than it is.
    WithSmallerCopies,
    // Every pixel keeps its edges.
    Pixelated,
};

// The textures that pictures are drawn with. Pictures that are the same share one texture for as long as any
// element draws it. It belongs to a window, because textures do.
class PictureTextures : public QObject
{
    Q_OBJECT

public:
    // On the GUI thread.
    static PictureTextures &of(QQuickWindow &window);

    // On the render thread; nothing when the picture is too large for the graphics card to take at all.
    [[nodiscard]] std::shared_ptr<QSGTexture> get(QQuickWindow &window, const QImage &image, Sampling sampling);

    // How many textures were made so far.
    [[nodiscard]] std::size_t made() const { return m_made; }

private:
    explicit PictureTextures(QQuickWindow &window) : QObject(&window) { }

    struct Key
    {
        qint64 image = 0;
        Sampling sampling = Sampling::Smooth;
        bool operator==(const Key &) const = default;
    };
    struct KeyHash
    {
        std::size_t operator()(const Key &key) const { return qHashMulti(0, key.image, key.sampling); }
    };

    void forgetGone();

    std::unordered_map<Key, std::weak_ptr<QSGTexture>, KeyHash> m_textures;
    std::size_t m_nextSweep = 0;
    std::size_t m_made = 0;
};

// One tiled picture, ready to be drawn. All coordinates are those of the layer.
struct PictureQuad
{
    Tiling tiling;
    // The part of the picture that a tile shows, as shares of the whole.
    QRectF source{0, 0, 1, 1};
    // What cuts the picture off, and how round its corners are.
    QRectF clip;
    Corners<Radius> radii{};
    std::shared_ptr<QSGTexture> texture;
};

// Draws the tiles of any number of pictures that share one texture, all at once.
class PictureNode : public QSGGeometryNode
{
public:
    PictureNode();
    ~PictureNode() override;
    Q_DISABLE_COPY_MOVE(PictureNode)

    void clear();
    [[nodiscard]] bool hasRoomFor(std::size_t quads) const;
    // Later ones lie on earlier ones. They all use the texture of the first.
    void add(const PictureQuad &quad);
    void finish();

private:
    struct Content;
    std::unique_ptr<Content> m_content;
};

} // namespace ao::ui
