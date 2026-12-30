// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include <QImage>
#include <QQuickItem>

namespace ao::app {

// Shows the pictures of a video while it is made, as large as they fit.
class VideoPreview : public QQuickItem
{
    Q_OBJECT

public:
    explicit VideoPreview(QQuickItem *parent = nullptr);
    Q_DISABLE_COPY_MOVE(VideoPreview)
    ~VideoPreview() override;

    // A null one shows nothing.
    void show(const QImage &picture);
    [[nodiscard]] const QImage &picture() const { return m_picture; }

protected:
    QSGNode *updatePaintNode(QSGNode *before, UpdatePaintNodeData *data) override;

private:
    QImage m_picture;
    bool m_isNew = false;
};

} // namespace ao::app
