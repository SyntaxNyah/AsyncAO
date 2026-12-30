// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include <QImage>
#include <QObject>
#include <QQuickItem>
#include <QQuickRenderControl>
#include <QQuickRenderTarget>
#include <QQuickWindow>

#include <memory>
#include <rhi/qrhi.h>

// A window that is drawn into a texture by the graphics card, or by Windows without one. It is never shown, so nothing
// depends on a screen, and a frame is only drawn when the test says so.
class TextureWindow
{
public:
    explicit TextureWindow(QSize size) : m_window(&m_control)
    {
        m_window.setGeometry(QRect({0, 0}, size));
        m_window.contentItem()->setSize(size);
        const auto want = [this] { m_isFrameWanted = m_isFrameWanted || !m_isPreparing; };
        QObject::connect(&m_control, &QQuickRenderControl::renderRequested, &m_window, want);
        QObject::connect(&m_control, &QQuickRenderControl::sceneChanged, &m_window, want);
        if (!m_control.initialize()) {
            // Without any graphics interface Qt Quick draws into an image. Items with shaders stay empty.
            m_image = QImage(size, QImage::Format_ARGB32_Premultiplied);
            m_window.setRenderTarget(QQuickRenderTarget::fromPaintDevice(&m_image));
            return;
        }
        QRhi *rhi = m_control.rhi();
        m_texture.reset(rhi->newTexture(QRhiTexture::RGBA8, size, 1,
                                        QRhiTexture::RenderTarget | QRhiTexture::UsedAsTransferSource));
        m_depth.reset(rhi->newRenderBuffer(QRhiRenderBuffer::DepthStencil, size));
        m_target.reset(rhi->newTextureRenderTarget({QRhiColorAttachment(m_texture.get()), m_depth.get()}));
        if (!m_texture->create() || !m_depth->create()) {
            qFatal("no texture to draw into");
        }
        m_pass.reset(m_target->newCompatibleRenderPassDescriptor());
        m_target->setRenderPassDescriptor(m_pass.get());
        if (!m_target->create()) {
            qFatal("the texture cannot be drawn into");
        }
        m_window.setRenderTarget(QQuickRenderTarget::fromRhiRenderTarget(m_target.get()));
    }

    Q_DISABLE_COPY_MOVE(TextureWindow)
    ~TextureWindow() = default;

    [[nodiscard]] QQuickWindow &window() { return m_window; }
    [[nodiscard]] QQuickItem *contentItem() const { return m_window.contentItem(); }

    // Whether something asked for a frame since the last one.
    [[nodiscard]] bool isFrameWanted() const { return m_isFrameWanted; }

    // Everything that happens for one frame, until the graphics card has it.
    void drawFrame() { draw(nullptr); }

    // A new frame.
    [[nodiscard]] QImage picture()
    {
        if (!m_texture) {
            drawFrame();
            return m_image;
        }
        QRhiReadbackResult result;
        draw(&result);
        const QImage read(reinterpret_cast<const uchar *>(result.data.constData()), // NOLINT(*-reinterpret-cast)
                          result.pixelSize.width(), result.pixelSize.height(), QImage::Format_RGBA8888_Premultiplied);
        return m_control.rhi()->isYUpInFramebuffer() ? read.flipped() : read.copy();
    }

private:
    void draw(QRhiReadbackResult *result)
    {
        // What moves asks for the next frame from here on.
        m_isFrameWanted = false;
        Q_EMIT m_window.afterAnimating();
        // What asks while Qt collects the changes of this frame is still a part of it.
        m_isPreparing = true;
        m_control.polishItems();
        m_control.beginFrame();
        m_control.sync();
        m_isPreparing = false;
        m_control.render();
        if (result != nullptr) {
            QRhiResourceUpdateBatch *batch = m_control.rhi()->nextResourceUpdateBatch();
            batch->readBackTexture(QRhiReadbackDescription(m_texture.get()), result);
            m_control.commandBuffer()->resourceUpdate(batch);
        }
        // Waits until the picture is there.
        m_control.endFrame();
    }

    // The window needs the control to the end, and the textures belong to the graphics interface of the control.
    QQuickRenderControl m_control;
    QQuickWindow m_window;
    QImage m_image;
    std::unique_ptr<QRhiTexture> m_texture;
    std::unique_ptr<QRhiRenderBuffer> m_depth;
    std::unique_ptr<QRhiRenderPassDescriptor> m_pass;
    std::unique_ptr<QRhiTextureRenderTarget> m_target;
    bool m_isFrameWanted = false;
    bool m_isPreparing = false;
};
