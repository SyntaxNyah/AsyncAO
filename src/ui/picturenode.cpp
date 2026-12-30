// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "ui/picturenode.h"

#include "ui/boxshape.h"
#include "ui/quads.h"
#include "ui/shadernode.h"

#include <QSGMaterial>
#include <QSGMaterialShader>
#include <QVector2D>
#include <QVector4D>

#include <algorithm>
#include <array>
#include <rhi/qrhi.h>

namespace ao::ui {

using namespace Qt::StringLiterals;

namespace {

constexpr int textureBinding = 1;
// The textures that are gone from the list are only looked for when it has doubled since the last time.
constexpr std::size_t firstSweepSize = 64;

// What picture.vert reads for every corner of a quad.
struct Vertex
{
    QVector2D position;
    QVector4D grid;
    QVector4D tile;
    QVector4D part;
    QVector4D shape;
    QVector4D radii;
    QVector4D bounds;
    QVector4D radiiDown;
};

const QSGGeometry::AttributeSet &vertexLayout()
{
    using Geometry = QSGGeometry;
    static const std::array attributes{
        cornerPosition(0), fourFloats(1), fourFloats(2), fourFloats(3),
        fourFloats(4),     fourFloats(5), fourFloats(6), fourFloats(7),
    };
    static const Geometry::AttributeSet layout{
        .count = static_cast<int>(attributes.size()), .stride = sizeof(Vertex), .attributes = attributes.data()};
    return layout;
}

class PictureShader : public QSGMaterialShader
{
public:
    PictureShader()
    {
        setShaderFileName(VertexStage, u":/shaders/picture.vert.qsb"_s);
        setShaderFileName(FragmentStage, u":/shaders/picture.frag.qsb"_s);
    }

    bool updateUniformData(RenderState &state, QSGMaterial * /*newMaterial*/, QSGMaterial * /*oldMaterial*/) override
    {
        return writeMatrixAndOpacity(state);
    }

    void updateSampledImage(RenderState &state, int binding, QSGTexture **texture, QSGMaterial *newMaterial,
                            QSGMaterial * /*oldMaterial*/) override;
};

class PictureMaterial : public QSGMaterial
{
public:
    PictureMaterial() { setFlag(Blending); }

    [[nodiscard]] QSGMaterialType *type() const override
    {
        static QSGMaterialType type;
        return &type;
    }
    [[nodiscard]] QSGMaterialShader *createShader(QSGRendererInterface::RenderMode /*mode*/) const override
    {
        return new PictureShader;
    }
    // Nodes with the same texture are equal, which is what lets the scene graph draw them together.
    [[nodiscard]] int compare(const QSGMaterial *other) const override
    {
        const QSGTexture *otherTexture = static_cast<const PictureMaterial *>(other)->texture;
        if (texture == otherTexture) {
            return 0;
        }
        const qint64 key = texture->comparisonKey();
        const qint64 otherKey = otherTexture->comparisonKey();
        return key == otherKey ? 0 : (key < otherKey ? -1 : 1);
    }

    QSGTexture *texture = nullptr;
};

void PictureShader::updateSampledImage(RenderState &state, int binding, QSGTexture **texture, QSGMaterial *newMaterial,
                                       QSGMaterial * /*oldMaterial*/)
{
    if (binding != textureBinding) {
        return;
    }
    QSGTexture *wanted = static_cast<PictureMaterial *>(newMaterial)->texture;
    wanted->commitTextureOperations(state.rhi(), state.resourceUpdateBatch());
    *texture = wanted;
}

} // namespace

PictureTextures &PictureTextures::of(QQuickWindow &window)
{
    auto *textures = window.findChild<PictureTextures *>(Qt::FindDirectChildrenOnly);
    // Not a constructor of its own, because only this function should make one.
    return textures != nullptr ? *textures : *new PictureTextures(window);
}

std::shared_ptr<QSGTexture> PictureTextures::get(QQuickWindow &window, const QImage &image, Sampling sampling)
{
    const Key key{.image = image.cacheKey(), .sampling = sampling};
    if (const auto found = m_textures.find(key); found != m_textures.end()) {
        if (auto texture = found->second.lock()) {
            return texture;
        }
    }
    QImage source = image;
    if (const QRhi *rhi = window.rhi()) {
        const int largest = rhi->resourceLimit(QRhi::TextureSizeMax);
        if (source.width() > largest || source.height() > largest) {
            source = source.scaled(largest, largest, Qt::KeepAspectRatio, Qt::SmoothTransformation);
        }
    }
    // Pictures share one large texture where they can. Those that are made smaller need their own, with smaller copies,
    // and so do pixelated ones, because one texture is read in one way.
    QQuickWindow::CreateTextureOptions options;
    options.setFlag(QQuickWindow::TextureHasMipmaps, sampling == Sampling::WithSmallerCopies);
    options.setFlag(QQuickWindow::TextureCanUseAtlas, sampling == Sampling::Smooth);
    QSGTexture *made = window.createTextureFromImage(source, options);
    if (made == nullptr) {
        return nullptr;
    }
    made->setFiltering(sampling == Sampling::Pixelated ? QSGTexture::Nearest : QSGTexture::Linear);
    made->setMipmapFiltering(sampling == Sampling::WithSmallerCopies ? QSGTexture::Linear : QSGTexture::None);
    std::shared_ptr<QSGTexture> texture(made);
    ++m_made;
    m_textures.insert_or_assign(key, texture);
    forgetGone();
    return texture;
}

void PictureTextures::forgetGone()
{
    if (m_textures.size() < std::max(m_nextSweep, firstSweepSize)) {
        return;
    }
    std::erase_if(m_textures, [](const auto &entry) { return entry.second.expired(); });
    m_nextSweep = m_textures.size() * 2;
}

struct PictureNode::Content
{
    Quads<Vertex> quads;
    std::shared_ptr<QSGTexture> texture;
};

PictureNode::PictureNode() : m_content(std::make_unique<Content>())
{
    setGeometry(Quads<Vertex>::newGeometry(vertexLayout()));
    setMaterial(new PictureMaterial);
    setFlags(OwnsGeometry | OwnsMaterial);
}

PictureNode::~PictureNode() = default;

void PictureNode::clear()
{
    m_content->quads.clear();
}

bool PictureNode::hasRoomFor(std::size_t quads) const
{
    return m_content->quads.hasRoomFor(quads);
}

void PictureNode::add(const PictureQuad &quad)
{
    if (m_content->quads.isEmpty()) {
        m_content->texture = quad.texture;
        static_cast<PictureMaterial *>(material())->texture = quad.texture.get();
    }
    const Tiling &tiling = quad.tiling;
    const QRectF whole = quad.texture->normalizedTextureSubRect();
    const QRectF &source = quad.source;
    const QRectF sub(whole.x() + (source.x() * whole.width()), whole.y() + (source.y() * whole.height()),
                     source.width() * whole.width(), source.height() * whole.height());
    // A piece of a picture must not be mixed with the pixels next to it, so it is read no nearer than half a pixel.
    const bool isPiece = source != QRectF(0, 0, 1, 1);
    const double halfX = isPiece ? whole.width() / quad.texture->textureSize().width() / 2 : 0;
    const double halfY = isPiece ? whole.height() / quad.texture->textureSize().height() / 2 : 0;
    const QRectF bounds = sub.adjusted(halfX, halfY, -halfX, -halfY);
    const QPointF clipCenter = quad.clip.center();
    const Corners<Radius> &radii = quad.radii;
    m_content->quads.add(tiling.area, [&](QPointF corner) {
        const QPointF inTiling = corner - tiling.origin;
        const QPointF fromMiddle = corner - clipCenter;
        return Vertex{.position = QVector2D(corner),
                      .grid = toVector(inTiling.x(), inTiling.y(), tiling.repeatsX ? 1 : 0, tiling.repeatsY ? 1 : 0),
                      .tile
                      = toVector(tiling.tile.width(), tiling.tile.height(), tiling.gap.width(), tiling.gap.height()),
                      .part = toVector(sub.x(), sub.y(), sub.width(), sub.height()),
                      .shape = toVector(fromMiddle.x(), fromMiddle.y(), quad.clip.width() / 2, quad.clip.height() / 2),
                      .radii = acrossOf(radii),
                      .bounds = toVector(bounds.left(), bounds.top(), bounds.right(), bounds.bottom()),
                      .radiiDown = downOf(radii)};
    });
}

void PictureNode::finish()
{
    m_content->quads.copyTo(*geometry());
    markDirty(DirtyGeometry | DirtyMaterial);
}

} // namespace ao::ui

#include "moc_picturenode.cpp"
