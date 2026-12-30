// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "viewport/scenerenderer.h"

#include "viewport/viewport.h"

#include <QFile>
#include <QTransform>

#include <algorithm>
#include <array>
#include <cstddef>
#include <rhi/qrhi.h>
#include <vector>

namespace ao::viewport {

using namespace Qt::StringLiterals;

namespace {

struct Vertex
{
    float x = 0;
    float y = 0;
    float u = 0;
    float v = 0;
};
constexpr quint32 verticesPerQuad = 6;

struct LookVertex
{
    Vertex place;
    QVector4D color;
    // A color and a row of the picture.
    QVector4D upper;
    QVector4D lower;
    QVector4D part;
    float kind = 0;
    float filter = 0;
};

QShader loadShader(const QString &name)
{
    QFile file(u":/viewport/shaders/"_s + name);
    if (!file.open(QIODevice::ReadOnly)) {
        qFatal().noquote() << "The program was built without the shader" << name;
    }
    return QShader::fromSerialized(file.readAll());
}

Shown shownAt(const QList<Layer> &layers, images::Time time, QSize stage)
{
    Shown shown;
    for (const Layer &layer : layers) {
        // One that is still being decoded has no frame yet.
        if (!layer.picture.isEmpty()) {
            shown.append(shownAt(layer, time, stage));
        }
    }
    return shown;
}

void addQuad(std::vector<Vertex> &vertices, const QRectF &place, bool isMirrored, QSize stage, bool isYUp)
{
    const auto across = [&](double x) { return static_cast<float>((2 * x / stage.width()) - 1); };
    const auto down = [&](double y) {
        const double fromMiddle = 1 - (2 * y / stage.height());
        return static_cast<float>(isYUp ? fromMiddle : -fromMiddle);
    };
    const float start = isMirrored ? 1 : 0;
    const float end = 1 - start;
    const Vertex topLeft{.x = across(place.left()), .y = down(place.top()), .u = start, .v = 0};
    const Vertex topRight{.x = across(place.right()), .y = down(place.top()), .u = end, .v = 0};
    const Vertex bottomLeft{.x = across(place.left()), .y = down(place.bottom()), .u = start, .v = 1};
    const Vertex bottomRight{.x = across(place.right()), .y = down(place.bottom()), .u = end, .v = 1};
    vertices.insert(vertices.end(), {topLeft, topRight, bottomLeft, bottomLeft, topRight, bottomRight});
}

// The part of a copy that is in the kept part of the picture; both in pixels of the picture.
QRectF bandOf(const Copy &copy, const QRect &part, int height)
{
    return QRectF(part).intersected(
        QRectF(part.left(), copy.top * height, part.width(), (copy.bottom - copy.top) * height));
}

void addCopy(std::vector<LookVertex> &vertices, const ShownLayer &layer, const ShownLook &look, const Copy &copy,
             QSize stage, bool isYUp)
{
    const QRect part = keptPart(layer.picture, layer.frame);
    const QRectF band = bandOf(copy, part, layer.image().height());
    std::vector<Vertex> corners;
    addQuad(corners, layer.unturnedAreaOf(band), layer.isMirrored, stage, isYUp);

    LookVertex vertex{.place = {},
                      .color = copy.color,
                      .upper = {0, 0, 0, -1},
                      .lower = {},
                      .part = {static_cast<float>(part.x()), static_cast<float>(part.y()),
                               static_cast<float>(part.width()), static_cast<float>(part.height())},
                      .kind = static_cast<float>(copy.kind),
                      .filter = static_cast<float>(look.filter)};
    if (const auto &paint = look.paint) {
        constexpr int softShares = 32;
        constexpr int leastSoft = 2;
        const int height = layer.image().height();
        vertex.upper = {paint->upper.redF(), paint->upper.greenF(), paint->upper.blueF(),
                        static_cast<float>(paint->split * height)};
        vertex.lower = {paint->lower.redF(), paint->lower.greenF(), paint->lower.blueF(),
                        static_cast<float>(std::max(height / softShares, leastSoft))};
    }
    // Around the middle of the stage's square pixels, and back.
    const QTransform turn = QTransform().rotate(look.angle);
    const QSizeF half = QSizeF(stage) / 2;
    const double upwards = isYUp ? -1 : 1;
    const QPointF center = layer.place.center();
    for (const Vertex &corner : corners) {
        const QPointF place((corner.x + 1) * half.width(), ((upwards * corner.y) + 1) * half.height());
        const QPointF turned = turn.map(place - center) + center + copy.moved;
        vertex.place
            = {.x = static_cast<float>((turned.x() / half.width()) - 1),
               .y = static_cast<float>(upwards * ((turned.y() / half.height()) - 1)),
               .u = corner.u,
               .v = static_cast<float>((band.top() + (corner.v * band.height()) - part.top()) / part.height())};
        vertices.push_back(vertex);
    }
}

} // namespace

SceneRenderer::SceneRenderer(const QColor &ground) : m_ground(ground) { }
SceneRenderer::~SceneRenderer() = default;

void SceneRenderer::initialize(QRhiCommandBuffer * /*commands*/)
{
    if (m_rhi != rhi()) {
        m_quads.reset();
        m_copies.reset();
        m_withLook.reset();
        m_solid.reset();
        m_blended.reset();
        m_target.reset();
        m_passDescriptor.reset();
        m_rhi = rhi();
        m_textures = std::make_unique<FrameTextures>(*m_rhi, m_ground);
    }
    // Qt calls this before every draw, whatever its documentation says.
    const quint64 texture = colorTexture()->nativeTexture().object;
    if (m_target != nullptr && texture == m_nativeTexture && colorTexture()->pixelSize() == m_stage) {
        return;
    }
    m_nativeTexture = texture;
    m_stage = colorTexture()->pixelSize();
    m_target.reset(
        m_rhi->newTextureRenderTarget(QRhiTextureRenderTargetDescription(QRhiColorAttachment(colorTexture())),
                                      QRhiTextureRenderTarget::PreserveColorContents));
    if (m_passDescriptor == nullptr) {
        m_passDescriptor.reset(m_target->newCompatibleRenderPassDescriptor());
    }
    m_target->setRenderPassDescriptor(m_passDescriptor.get());
    m_target->create();
    if (m_solid == nullptr) {
        m_solid = makePipeline(false);
        m_blended = makePipeline(true);
        m_withLook = makeLookPipeline();
    }
    m_isTextureNew = true;
}

void SceneRenderer::finish(QRhiGraphicsPipeline &pipeline, const QString &shader, bool isBlending) const
{
    // Its defaults are those for colors that are multiplied by their alpha already.
    QRhiGraphicsPipeline::TargetBlend blend;
    blend.enable = isBlending;
    pipeline.setTargetBlends({blend});
    pipeline.setFlags(QRhiGraphicsPipeline::UsesScissor);
    pipeline.setShaderStages({{QRhiShaderStage::Vertex, loadShader(shader + u".vert.qsb"_s)},
                              {QRhiShaderStage::Fragment, loadShader(shader + u".frag.qsb"_s)}});
    pipeline.setShaderResourceBindings(&m_textures->ground());
    pipeline.setRenderPassDescriptor(m_passDescriptor.get());
    pipeline.create();
}

std::unique_ptr<QRhiGraphicsPipeline> SceneRenderer::makePipeline(bool isBlending) const
{
    std::unique_ptr<QRhiGraphicsPipeline> pipeline(m_rhi->newGraphicsPipeline());
    QRhiVertexInputLayout layout;
    layout.setBindings({QRhiVertexInputBinding(sizeof(Vertex))});
    layout.setAttributes({{0, 0, QRhiVertexInputAttribute::Float2, offsetof(Vertex, x)},
                          {0, 1, QRhiVertexInputAttribute::Float2, offsetof(Vertex, u)}});
    pipeline->setVertexInputLayout(layout);
    finish(*pipeline, u"layer"_s, isBlending);
    return pipeline;
}

std::unique_ptr<QRhiGraphicsPipeline> SceneRenderer::makeLookPipeline() const
{
    using enum QRhiVertexInputAttribute::Format;
    std::unique_ptr<QRhiGraphicsPipeline> pipeline(m_rhi->newGraphicsPipeline());
    QRhiVertexInputLayout layout;
    layout.setBindings({QRhiVertexInputBinding(sizeof(LookVertex))});
    quint32 location = 0;
    QList<QRhiVertexInputAttribute> attributes;
    for (const auto &[format, offset] :
         {std::pair{Float2, offsetof(LookVertex, place)},
          std::pair{Float2, offsetof(LookVertex, place) + offsetof(Vertex, u)},
          std::pair{Float4, offsetof(LookVertex, color)}, std::pair{Float4, offsetof(LookVertex, upper)},
          std::pair{Float4, offsetof(LookVertex, lower)}, std::pair{Float4, offsetof(LookVertex, part)},
          std::pair{Float2, offsetof(LookVertex, kind)}}) {
        attributes.append(
            QRhiVertexInputAttribute(0, static_cast<int>(location++), format, static_cast<quint32>(offset)));
    }
    layout.setAttributes(attributes.begin(), attributes.end());
    pipeline->setVertexInputLayout(layout);
    finish(*pipeline, u"look"_s, true);
    return pipeline;
}

void SceneRenderer::synchronize(QQuickRhiItem *item)
{
    const auto *viewport = qobject_cast<const Viewport *>(item);
    m_layers = viewport->layers();
    m_next = viewport->nextLayers();
    m_time = viewport->shownTime();
}

void SceneRenderer::render(QRhiCommandBuffer *commands)
{
    const Shown shown = shownAt(m_layers, m_time, m_stage);
    const Shown next = shownAt(m_next, images::Time(0), m_stage);

    QRhiResourceUpdateBatch *updates = m_rhi->nextResourceUpdateBatch();
    if (m_textures->copy(wantedFrames(shown, next, FrameTextures::mostBytes), shown.size(), *updates)) {
        update();
    }
    const QList<QRect> areas = m_isTextureNew ? QList{QRect(QPoint(), m_stage)} : changedAreas(m_drawn, shown, m_stage);
    m_drawn = shown;
    m_isTextureNew = false;
    if (areas.isEmpty()) {
        commands->resourceUpdate(updates);
        return;
    }
    writeQuads(shown, *updates);
    writeCopies(shown, *updates);
    commands->beginPass(m_target.get(), m_ground, {1.0F, 0}, updates);
    for (const QRect &area : areas) {
        drawArea(shown, area, *commands);
    }
    commands->endPass();
}

void SceneRenderer::writeQuads(const Shown &layers, QRhiResourceUpdateBatch &updates)
{
    std::vector<Vertex> vertices;
    vertices.reserve(verticesPerQuad * (static_cast<std::size_t>(layers.size()) + 1));
    const bool isYUp = m_rhi->isYUpInNDC();
    addQuad(vertices, QRectF(QPointF(), m_stage), false, m_stage, isYUp);
    for (const ShownLayer &layer : layers) {
        addQuad(vertices, layer.unturnedAreaOf(keptPart(layer.picture, layer.frame)), layer.isMirrored, m_stage, isYUp);
    }
    write(m_quads, vertices.data(), vertices.size() * sizeof(Vertex), updates);
}

void SceneRenderer::writeCopies(const Shown &layers, QRhiResourceUpdateBatch &updates)
{
    std::vector<LookVertex> vertices;
    for (const ShownLayer &layer : layers) {
        if (layer.look) {
            const ShownLook &look = *layer.look;
            for (const Copy &copy : look.copies) {
                addCopy(vertices, layer, look, copy, m_stage, m_rhi->isYUpInNDC());
            }
        }
    }
    if (!vertices.empty()) {
        write(m_copies, vertices.data(), vertices.size() * sizeof(LookVertex), updates);
    }
}

void SceneRenderer::write(std::unique_ptr<QRhiBuffer> &buffer, const void *vertices, std::size_t bytes,
                          QRhiResourceUpdateBatch &updates) const
{
    const auto size = static_cast<quint32>(bytes);
    if (buffer == nullptr || buffer->size() < size) {
        buffer.reset(m_rhi->newBuffer(QRhiBuffer::Dynamic, QRhiBuffer::VertexBuffer, size));
        buffer->create();
    }
    updates.updateDynamicBuffer(buffer.get(), 0, size, vertices);
}

void SceneRenderer::drawArea(const Shown &layers, const QRect &area, QRhiCommandBuffer &commands) const
{
    const auto draw = [&](QRhiGraphicsPipeline &pipeline, QRhiShaderResourceBindings &bindings, QRhiBuffer &quads,
                          qsizetype first, qsizetype count) {
        commands.setGraphicsPipeline(&pipeline);
        commands.setViewport({0, 0, static_cast<float>(m_stage.width()), static_cast<float>(m_stage.height())});
        // Counted from the bottom.
        commands.setScissor({area.x(), m_stage.height() - area.y() - area.height(), area.width(), area.height()});
        commands.setShaderResources(&bindings);
        const QRhiCommandBuffer::VertexInput vertices(&quads, 0);
        commands.setVertexInput(0, 1, &vertices);
        commands.draw(verticesPerQuad * static_cast<quint32>(count), 1, verticesPerQuad * static_cast<quint32>(first));
    };
    const qsizetype hindmost = hindmostSeen(layers, area);
    if (hindmost < 0) {
        draw(*m_solid, m_textures->ground(), *m_quads, 0, 1);
    }
    qsizetype copiesBefore = 0;
    for (qsizetype i = 0; i < layers.size(); ++i) {
        const ShownLayer &layer = layers.at(i);
        const qsizetype firstCopy = copiesBefore;
        const qsizetype copies = layer.look ? layer.look->copies.size() : 0;
        copiesBefore += copies;
        if (i < hindmost) {
            continue;
        }
        const QRect part = keptPart(layer.picture, layer.frame);
        if (part.isEmpty() || !layer.areaOf(part).intersects(QRectF(area))) {
            continue;
        }
        if (QRhiShaderResourceBindings *bindings = m_textures->bindings(layer)) {
            if (layer.look) {
                draw(*m_withLook, *bindings, *m_copies, firstCopy, copies);
            } else {
                draw(layer.image().hasAlphaChannel() ? *m_blended : *m_solid, *bindings, *m_quads, i + 1, 1);
            }
        }
    }
}

} // namespace ao::viewport
