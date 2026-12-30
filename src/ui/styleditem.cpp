// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "ui/styleditem.h"

#include <QQuickWindow>

#include <algorithm>

namespace ao::ui {

namespace {

QMatrix4x4 matrixOf(const ComputedStyle &style, QSizeF size)
{
    const Transform steps = style.translate + style.rotate + style.scale + style.transform;
    if (steps.isEmpty()) {
        return {};
    }
    constexpr double half = 50;
    const Transform middle{TransformStep{.kind = TransformStep::Kind::Translate,
                                         .x{.isAuto = false, .percent = half},
                                         .y{.isAuto = false, .percent = half},
                                         .numbers = {0}}};
    const QMatrix4x4 origin = toMatrix(style.transformOrigin.isEmpty() ? middle : style.transformOrigin, size);
    QMatrix4x4 matrix = origin * toMatrix(steps, size) * origin.inverted();
    // Items are flat: whatever a 3D transform moves towards the viewer stays in the screen's plane.
    constexpr int depth = 2;
    const QVector4D onlyDepth(0, 0, 1, 0);
    matrix.setRow(depth, onlyDepth);
    matrix.setColumn(depth, onlyDepth);
    return matrix;
}

bool isOnlyMoved(const QMatrix4x4 &matrix)
{
    QMatrix4x4 moved;
    constexpr int moveColumn = 3;
    moved.setColumn(moveColumn, matrix.column(moveColumn));
    return qFuzzyCompare(matrix, moved);
}

} // namespace

MatrixTransform::MatrixTransform(QQuickItem *item) : QQuickTransform(item)
{
    appendToItem(item);
}

void MatrixTransform::setMatrix(const QMatrix4x4 &matrix)
{
    if (matrix != m_matrix) {
        m_matrix = matrix;
        update();
    }
}

void MatrixTransform::applyTo(QMatrix4x4 *matrix) const
{
    *matrix *= m_matrix;
}

double pixelRatioOf(const QQuickItem &item)
{
    return item.window() != nullptr ? item.window()->effectiveDevicePixelRatio() : 1;
}

StyledItem::StyledItem(QQuickItem *parent) : QQuickItem(parent) { }

void StyledItem::place(const Box &box, const QRectF &drawn)
{
    const ComputedStyle &style = box.style;
    setPosition(drawn.topLeft());
    setSize(drawn.size());
    setOpacity(std::clamp(style.opacity, 0.0, 1.0));
    setVisible(style.isVisible && style.display != Display::None);

    m_matrix = matrixOf(style, box.rect.size());
    m_isDistorted = !isOnlyMoved(m_matrix);
    if (m_transform == nullptr && !m_matrix.isIdentity()) {
        m_transform = new MatrixTransform(this);
    }
    if (m_transform != nullptr) {
        m_transform->setMatrix(m_matrix);
    }

    // CSS paints these above their plain siblings, as if they had z-index 0.
    const bool isRaised = !m_matrix.isIdentity() || style.opacity < 1 || style.position != Position::Static;
    constexpr double abovePlainSiblings = 0.5;
    setZ(style.zIndex + (isRaised ? abovePlainSiblings : 0));
}

} // namespace ao::ui

#include "moc_styleditem.cpp"
