#pragma once

#include "viewport/frametextures.h"
#include "viewport/layer.h"
#include "viewport/scene.h"

#include <QList>
#include <QQuickRhiItemRenderer>
#include <QSize>

#include <memory>

class QRhiBuffer;
class QRhiCommandBuffer;
class QRhiGraphicsPipeline;
class QRhiRenderPassDescriptor;
class QRhiTextureRenderTarget;

namespace ao::viewport {

// Draws the scene into the texture of a Viewport, which keeps it. Only areas that look different from what the texture
// already holds are drawn again. Lives on the render thread.
class SceneRenderer : public QQuickRhiItemRenderer
{
public:
    SceneRenderer();
    ~SceneRenderer() override;
    Q_DISABLE_COPY_MOVE(SceneRenderer)

protected:
    void initialize(QRhiCommandBuffer *commands) override;
    void synchronize(QQuickRhiItem *item) override;
    void render(QRhiCommandBuffer *commands) override;

private:
    [[nodiscard]] std::unique_ptr<QRhiGraphicsPipeline> makePipeline(bool isBlending) const;
    // A quad for the empty stage, then one for each layer.
    void writeQuads(const Shown &layers, QRhiResourceUpdateBatch &updates);
    void drawArea(const Shown &layers, const QRect &area, QRhiCommandBuffer &commands) const;

    QRhi *m_rhi = nullptr;
    // Everything below belongs to that QRhi.
    std::unique_ptr<FrameTextures> m_textures;
    std::unique_ptr<QRhiTextureRenderTarget> m_target;
    std::unique_ptr<QRhiRenderPassDescriptor> m_passDescriptor;
    std::unique_ptr<QRhiGraphicsPipeline> m_solid;
    std::unique_ptr<QRhiGraphicsPipeline> m_blended;
    std::unique_ptr<QRhiBuffer> m_quads;

    // From the viewport.
    QList<Layer> m_layers;
    QList<Layer> m_next;
    images::Time m_time{0};

    // The texture that is drawn into, and what it holds.
    quint64 m_nativeTexture = 0;
    QSize m_stage;
    Shown m_drawn;
    bool m_isTextureNew = true;
};

} // namespace ao::viewport
