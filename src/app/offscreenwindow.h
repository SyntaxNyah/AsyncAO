// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include <QImage>
#include <QQuickRenderControl>
#include <QQuickWindow>

#include <memory>

class QRhiRenderBuffer;
class QRhiRenderPassDescriptor;
class QRhiTexture;
class QRhiTextureRenderTarget;

namespace ao::app {

// A window that nobody sees, whose picture is drawn when it is asked for.
class OffscreenWindow
{
public:
    // How many pixels there are, and how many of them each unit of its items has.
    OffscreenWindow(const QSize &pixels, double pixelRatio);
    Q_DISABLE_COPY_MOVE(OffscreenWindow)
    ~OffscreenWindow();

    // It cannot be where nothing is drawn by a graphics card, or by something that stands in for one.
    [[nodiscard]] bool isValid() const { return m_target != nullptr; }
    [[nodiscard]] QQuickItem *contentItem() const { return m_window.contentItem(); }
    // As its items are right now. Null when it could not be drawn.
    [[nodiscard]] QImage draw();

private:
    void makeTarget(const QSize &pixels, double pixelRatio);

    QQuickRenderControl m_control;
    QQuickWindow m_window{&m_control};
    std::unique_ptr<QRhiTexture> m_texture;
    std::unique_ptr<QRhiRenderBuffer> m_depth;
    std::unique_ptr<QRhiRenderPassDescriptor> m_pass;
    std::unique_ptr<QRhiTextureRenderTarget> m_target;
};

} // namespace ao::app
