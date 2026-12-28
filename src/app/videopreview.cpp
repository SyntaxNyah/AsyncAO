// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/videopreview.h"

#include <QQuickWindow>
#include <QSGImageNode>

#include <utility>

namespace ao::app {

VideoPreview::VideoPreview(QQuickItem *parent) : QQuickItem(parent)
{
    setFlag(ItemHasContents);
}

VideoPreview::~VideoPreview() = default;

void VideoPreview::show(const QImage &picture)
{
    m_picture = picture;
    m_isNew = true;
    update();
}

QSGNode *VideoPreview::updatePaintNode(QSGNode *before, UpdatePaintNodeData * /*data*/)
{
    auto *node = static_cast<QSGImageNode *>(before);
    if (m_picture.isNull()) {
        delete node;
        return nullptr;
    }
    if (node == nullptr) {
        node = window()->createImageNode();
        node->setOwnsTexture(true);
        node->setFiltering(QSGTexture::Linear);
        m_isNew = true;
    }
    if (std::exchange(m_isNew, false)) {
        node->setTexture(window()->createTextureFromImage(m_picture, QQuickWindow::TextureIsOpaque));
    }
    QRectF place({}, QSizeF(m_picture.size()).scaled(size(), Qt::KeepAspectRatio));
    place.moveCenter(boundingRect().center());
    node->setRect(place);
    return node;
}

} // namespace ao::app

#include "moc_videopreview.cpp"
