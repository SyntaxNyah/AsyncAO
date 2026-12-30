// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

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
    // The ground is what is behind all layers.
    explicit SceneRenderer(const QColor &ground);
    ~SceneRenderer() override;
    Q_DISABLE_COPY_MOVE(SceneRenderer)

protected:
    void initialize(QRhiCommandBuffer *commands) override;
    void synchronize(QQuickRhiItem *item) override;
    void render(QRhiCommandBuffer *commands) override;

private:
    // What pipelines have in common.
    void finish(QRhiGraphicsPipeline &pipeline, const QString &shader, bool isBlending) const;
    [[nodiscard]] std::unique_ptr<QRhiGraphicsPipeline> makePipeline(bool isBlending) const;
    // The one for layers with a look.
    [[nodiscard]] std::unique_ptr<QRhiGraphicsPipeline> makeLookPipeline() const;
    // A quad for the empty stage, then one for each layer.
    void writeQuads(const Shown &layers, QRhiResourceUpdateBatch &updates);
    // A quad for each copy of those with a look.
    void writeCopies(const Shown &layers, QRhiResourceUpdateBatch &updates);
    void write(std::unique_ptr<QRhiBuffer> &buffer, const void *vertices, std::size_t bytes,
               QRhiResourceUpdateBatch &updates) const;
    void drawArea(const Shown &layers, const QRect &area, QRhiCommandBuffer &commands) const;

    QRhi *m_rhi = nullptr;
    // Everything below belongs to that QRhi.
    QColor m_ground;
    std::unique_ptr<FrameTextures> m_textures;
    std::unique_ptr<QRhiTextureRenderTarget> m_target;
    std::unique_ptr<QRhiRenderPassDescriptor> m_passDescriptor;
    std::unique_ptr<QRhiGraphicsPipeline> m_solid;
    std::unique_ptr<QRhiGraphicsPipeline> m_blended;
    std::unique_ptr<QRhiGraphicsPipeline> m_withLook;
    std::unique_ptr<QRhiBuffer> m_quads;
    std::unique_ptr<QRhiBuffer> m_copies;

    // A copy of the viewport's layers.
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
