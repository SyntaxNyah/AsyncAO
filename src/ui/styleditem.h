// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "ui/layout.h"

#include <QMatrix4x4>
#include <QQuickItem>

namespace ao::ui {

// Gives an item any matrix.
class MatrixTransform : public QQuickTransform
{
    Q_OBJECT

public:
    explicit MatrixTransform(QQuickItem *item);

    void setMatrix(const QMatrix4x4 &matrix);
    void applyTo(QMatrix4x4 *matrix) const override;

private:
    QMatrix4x4 m_matrix;
};

// How many pixels of the screen one of ours has; 1 outside of a window.
[[nodiscard]] double pixelRatioOf(const QQuickItem &item);

// An item whose place, size, opacity and transform follow the style of an element.
class StyledItem : public QQuickItem
{
    Q_OBJECT

public:
    explicit StyledItem(QQuickItem *parent = nullptr);

    // From the element's own coordinates to where its transform puts them.
    [[nodiscard]] const QMatrix4x4 &matrix() const { return m_matrix; }
    // Whether the element is turned, stretched or slanted, not only moved.
    [[nodiscard]] bool isDistorted() const { return m_isDistorted; }

protected:
    void place(const Box &box, const QRectF &drawn);

private:
    MatrixTransform *m_transform = nullptr;
    QMatrix4x4 m_matrix;
    bool m_isDistorted = false;
};

} // namespace ao::ui
