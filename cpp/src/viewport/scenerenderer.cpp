#include "viewport/scenerenderer.h"

#include "viewport/viewport.h"

#include <QFile>

#include <array>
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

} // namespace

SceneRenderer::SceneRenderer() = default;
SceneRenderer::~SceneRenderer() = default;

void SceneRenderer::initialize(QRhiCommandBuffer * /*commands*/)
{
    if (m_rhi != rhi()) {
        m_quads.reset();
        m_solid.reset();
        m_blended.reset();
        m_target.reset();
        m_passDescriptor.reset();
        m_rhi = rhi();
        m_textures = std::make_unique<FrameTextures>(*m_rhi);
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
    }
    m_isTextureNew = true;
}

std::unique_ptr<QRhiGraphicsPipeline> SceneRenderer::makePipeline(bool isBlending) const
{
    std::unique_ptr<QRhiGraphicsPipeline> pipeline(m_rhi->newGraphicsPipeline());
    // Its defaults are those for colors that are multiplied by their alpha already.
    QRhiGraphicsPipeline::TargetBlend blend;
    blend.enable = isBlending;
    pipeline->setTargetBlends({blend});
    pipeline->setFlags(QRhiGraphicsPipeline::UsesScissor);
    pipeline->setShaderStages({{QRhiShaderStage::Vertex, loadShader(u"layer.vert.qsb"_s)},
                               {QRhiShaderStage::Fragment, loadShader(u"layer.frag.qsb"_s)}});
    QRhiVertexInputLayout layout;
    layout.setBindings({QRhiVertexInputBinding(sizeof(Vertex))});
    layout.setAttributes({{0, 0, QRhiVertexInputAttribute::Float2, offsetof(Vertex, x)},
                          {0, 1, QRhiVertexInputAttribute::Float2, offsetof(Vertex, u)}});
    pipeline->setVertexInputLayout(layout);
    pipeline->setShaderResourceBindings(&m_textures->black());
    pipeline->setRenderPassDescriptor(m_passDescriptor.get());
    pipeline->create();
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
    commands->beginPass(m_target.get(), Qt::black, {1.0F, 0}, updates);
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
        addQuad(vertices, layer.placeOf(keptPart(layer.picture, layer.frame)), layer.isMirrored, m_stage, isYUp);
    }
    const auto bytes = static_cast<quint32>(vertices.size() * sizeof(Vertex));
    if (m_quads == nullptr || m_quads->size() < bytes) {
        m_quads.reset(m_rhi->newBuffer(QRhiBuffer::Dynamic, QRhiBuffer::VertexBuffer, bytes));
        m_quads->create();
    }
    updates.updateDynamicBuffer(m_quads.get(), 0, bytes, vertices.data());
}

void SceneRenderer::drawArea(const Shown &layers, const QRect &area, QRhiCommandBuffer &commands) const
{
    const auto draw = [&](QRhiGraphicsPipeline &pipeline, QRhiShaderResourceBindings &bindings, qsizetype quad) {
        commands.setGraphicsPipeline(&pipeline);
        commands.setViewport({0, 0, static_cast<float>(m_stage.width()), static_cast<float>(m_stage.height())});
        // Counted from the bottom.
        commands.setScissor({area.x(), m_stage.height() - area.y() - area.height(), area.width(), area.height()});
        commands.setShaderResources(&bindings);
        const QRhiCommandBuffer::VertexInput vertices(m_quads.get(), 0);
        commands.setVertexInput(0, 1, &vertices);
        commands.draw(verticesPerQuad, 1, verticesPerQuad * static_cast<quint32>(quad));
    };
    const qsizetype hindmost = hindmostSeen(layers, area);
    if (hindmost < 0) {
        draw(*m_solid, m_textures->black(), 0);
    }
    for (qsizetype i = std::max(hindmost, qsizetype{0}); i < layers.size(); ++i) {
        const ShownLayer &layer = layers.at(i);
        const QRect part = keptPart(layer.picture, layer.frame);
        if (part.isEmpty() || !layer.placeOf(part).intersects(QRectF(area))) {
            continue;
        }
        if (QRhiShaderResourceBindings *bindings = m_textures->bindings(layer)) {
            draw(layer.image().hasAlphaChannel() ? *m_blended : *m_solid, *bindings, i + 1);
        }
    }
}

} // namespace ao::viewport
