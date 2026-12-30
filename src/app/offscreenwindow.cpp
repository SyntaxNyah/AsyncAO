// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/offscreenwindow.h"

#include <QQuickItem>
#include <QQuickRenderTarget>
#include <QSpan>

#include <algorithm>
#include <rhi/qrhi.h>

namespace ao::app {

OffscreenWindow::OffscreenWindow(const QSize &pixels, double pixelRatio)
{
    m_window.setColor(Qt::black);
    const QSizeF size = QSizeF(pixels) / pixelRatio;
    m_window.setGeometry(QRect(QPoint(), size.toSize()));
    // Otherwise it only gets one when the window is shown.
    m_window.contentItem()->setSize(size);
    if (m_control.initialize() && m_control.rhi() != nullptr) {
        makeTarget(pixels, pixelRatio);
    }
}

OffscreenWindow::~OffscreenWindow()
{
    // While what it draws with is still there.
    m_control.invalidate();
    m_target.reset();
    m_pass.reset();
    m_depth.reset();
    m_texture.reset();
}

void OffscreenWindow::makeTarget(const QSize &pixels, double pixelRatio)
{
    QRhi &rhi = *m_control.rhi();
    m_texture.reset(
        rhi.newTexture(QRhiTexture::RGBA8, pixels, 1, QRhiTexture::RenderTarget | QRhiTexture::UsedAsTransferSource));
    m_depth.reset(rhi.newRenderBuffer(QRhiRenderBuffer::DepthStencil, pixels));
    if (!m_texture->create() || !m_depth->create()) {
        return;
    }
    const QRhiColorAttachment color(m_texture.get());
    std::unique_ptr<QRhiTextureRenderTarget> target(
        rhi.newTextureRenderTarget(QRhiTextureRenderTargetDescription(color, m_depth.get())));
    m_pass.reset(target->newCompatibleRenderPassDescriptor());
    target->setRenderPassDescriptor(m_pass.get());
    if (!target->create()) {
        return;
    }
    m_target = std::move(target);
    QQuickRenderTarget shown = QQuickRenderTarget::fromRhiRenderTarget(m_target.get());
    shown.setDevicePixelRatio(pixelRatio);
    // The picture is read from its first line on.
    shown.setMirrorVertically(rhi.isYUpInFramebuffer());
    m_window.setRenderTarget(shown);
}

QImage OffscreenWindow::draw()
{
    if (!isValid()) {
        return {};
    }
    m_control.polishItems();
    m_control.beginFrame();
    m_control.sync();
    m_control.render();
    QRhiReadbackResult read;
    QRhiResourceUpdateBatch *updates = m_control.rhi()->nextResourceUpdateBatch();
    updates->readBackTexture(QRhiReadbackDescription(m_texture.get()), &read);
    m_control.commandBuffer()->resourceUpdate(updates);
    // Waits for the graphics card, so what was read is there after it.
    m_control.endFrame();
    QImage picture(read.pixelSize, QImage::Format_RGBX8888);
    if (read.data.isEmpty() || read.data.size() != picture.sizeInBytes()) {
        return {};
    }
    std::ranges::copy(read.data, QSpan(picture.bits(), picture.sizeInBytes()).begin());
    return picture;
}

} // namespace ao::app
