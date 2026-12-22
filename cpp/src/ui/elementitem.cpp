#include "ui/elementitem.h"

#include "ui/boxmesh.h"

#include <QQuickWindow>
#include <QSGGeometryNode>
#include <QSGImageNode>
#include <QSGTextNode>
#include <QSGVertexColorMaterial>

#include <algorithm>
#include <utility>

namespace ao::ui {

// Gives an item any matrix.
class MatrixTransform : public QQuickTransform
{
    Q_OBJECT

public:
    explicit MatrixTransform(QQuickItem *item) : QQuickTransform(item) { appendToItem(item); }

    void setMatrix(const QMatrix4x4 &matrix)
    {
        if (matrix != m_matrix) {
            m_matrix = matrix;
            update();
        }
    }

    void applyTo(QMatrix4x4 *matrix) const override { *matrix *= m_matrix; }

private:
    QMatrix4x4 m_matrix;
};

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
    // Items are flat: depth from a 3D transform must not move them out of the screen's plane.
    QMatrix4x4 flatten;
    flatten(2, 2) = 0;
    return flatten * origin * toMatrix(steps, size) * origin.inverted();
}

bool isOnlyMoved(QMatrix4x4 matrix)
{
    QMatrix4x4 moved;
    constexpr int moveColumn = 3;
    moved.setColumn(moveColumn, matrix.column(moveColumn));
    moved(2, 2) = matrix(2, 2);
    return qFuzzyCompare(matrix, moved);
}

bool looksDifferent(const ComputedStyle &a, const ComputedStyle &b)
{
    return a.background != b.background || a.backgroundImages != b.backgroundImages || a.borderWidth != b.borderWidth
        || a.borderColor != b.borderColor || a.radius != b.radius || a.shadows != b.shadows;
}

QRectF centered(QSizeF size, const QRectF &space)
{
    QRectF rect({0, 0}, size);
    rect.moveCenter(space.center());
    return rect;
}

// What the scene graph draws for one element. It deletes child nodes together with their parent.
class ElementNode : public QSGNode
{
public:
    void setMesh(const Mesh &mesh)
    {
        if (mesh.indices.empty()) {
            delete std::exchange(m_box, nullptr);
            return;
        }
        if (m_box == nullptr) {
            m_box = new QSGGeometryNode;
            m_box->setMaterial(new QSGVertexColorMaterial);
            m_box->material()->setFlag(QSGMaterial::Blending);
            m_box->setFlags(QSGNode::OwnsMaterial | QSGNode::OwnsGeometry);
            prependChildNode(m_box);
        }
        auto *geometry = new QSGGeometry(QSGGeometry::defaultAttributes_ColoredPoint2D(),
                                         static_cast<int>(mesh.vertices.size()), static_cast<int>(mesh.indices.size()));
        geometry->setDrawingMode(QSGGeometry::DrawTriangles);
        std::ranges::copy(mesh.vertices, geometry->vertexDataAsColoredPoint2D());
        std::ranges::copy(mesh.indices, geometry->indexDataAsUShort());
        m_box->setGeometry(geometry);
    }

    void setImage(QSGImageNode *image) { replace(m_image, image); }
    void setText(QSGTextNode *text) { replace(m_text, text); }

private:
    template<typename Node> void replace(Node *&current, Node *next)
    {
        delete std::exchange(current, next);
        if (next != nullptr) {
            appendChildNode(next);
        }
    }

    QSGGeometryNode *m_box = nullptr;
    QSGImageNode *m_image = nullptr;
    QSGTextNode *m_text = nullptr;
};

QSGImageNode *makeImageNode(QQuickWindow &window, const QImage &image, Fit fit, QSizeF size)
{
    QSGImageNode *node = window.createImageNode();
    node->setTexture(window.createTextureFromImage(image, QQuickWindow::TextureHasMipmaps));
    node->setOwnsTexture(true);
    node->setFiltering(QSGTexture::Linear);
    node->setMipmapFiltering(QSGTexture::Linear);

    const QSizeF picture = image.size();
    const QRectF space({0, 0}, size);
    node->setRect(fit == Fit::Contain ? centered(picture.scaled(size, Qt::KeepAspectRatio), space) : space);
    if (fit == Fit::Cover) {
        node->setSourceRect(centered(size.scaled(picture, Qt::KeepAspectRatio), QRectF({0, 0}, picture)));
    }
    return node;
}

QSGTextNode *makeTextNode(QQuickWindow &window, const Box &box, bool isTurned)
{
    QSGTextNode *node = nullptr;
    for (const auto &child : box.children) {
        if (!child->text) {
            continue;
        }
        if (node == nullptr) {
            node = window.createTextNode();
            node->setColor(box.style.color);
            // The system draws the sharpest letters, but only upright ones; Qt's own can be turned.
            node->setRenderType(isTurned ? QSGTextNode::QtRendering : QSGTextNode::NativeRendering);
        }
        node->addTextLayout(child->rect.topLeft(), child->text.get());
    }
    return node;
}

} // namespace

ElementItem::ElementItem(QQuickItem *parent) : QQuickItem(parent)
{
    setFlag(ItemHasContents);
}

void ElementItem::show(const Box &box, QPointF offset)
{
    const ComputedStyle &style = box.style;
    const bool isResized = size() != box.rect.size();
    m_boxChanged = m_boxChanged || isResized || looksDifferent(style, m_drawnStyle);
    m_textChanged = m_textChanged || isResized || style.color != m_drawnStyle.color || style.font != m_drawnStyle.font;
    m_imageChanged = m_imageChanged || (isResized && !m_image.isNull());
    m_box = &box;
    m_drawnStyle = style;

    setPosition(box.rect.topLeft() + offset);
    setSize(box.rect.size());
    setOpacity(std::clamp(style.opacity, 0.0, 1.0));
    setVisible(style.isVisible && style.display != Display::None);
    setClip(style.overflow == Overflow::Scroll);
    const QMatrix4x4 matrix = matrixOf(style, box.rect.size());
    const bool isTurned = !isOnlyMoved(matrix);
    m_textChanged = m_textChanged || isTurned != m_isTurned;
    m_isTurned = isTurned;
    if (m_transform == nullptr && !matrix.isIdentity()) {
        m_transform = new MatrixTransform(this);
    }
    if (m_transform != nullptr) {
        m_transform->setMatrix(matrix);
    }
    // CSS paints these above their plain siblings, as if they had z-index 0.
    const bool isRaised = m_transform != nullptr || style.opacity < 1 || style.position != Position::Static;
    constexpr double abovePlainSiblings = 0.5;
    setZ(style.zIndex + (isRaised ? abovePlainSiblings : 0));
    if (m_boxChanged || m_textChanged || m_imageChanged) {
        update();
    }
}

void ElementItem::setImage(const QImage &image)
{
    m_image = image;
    m_imageChanged = true;
    update();
}

void ElementItem::setInteractive(bool reactsToState, bool isClickable)
{
    setAcceptHoverEvents(reactsToState);
    setAcceptedMouseButtons(isClickable ? Qt::LeftButton : Qt::NoButton);
    if (isClickable) {
        setCursor(Qt::PointingHandCursor);
    }
}

QSGNode *ElementItem::updatePaintNode(QSGNode *oldNode, UpdatePaintNodeData * /*data*/)
{
    // Only this function makes nodes for this item, so the old one is always an ElementNode.
    auto *node = static_cast<ElementNode *>(oldNode);
    if (node == nullptr) {
        node = new ElementNode;
        m_boxChanged = true;
        m_textChanged = true;
        m_imageChanged = !m_image.isNull();
    }
    if (std::exchange(m_boxChanged, false)) {
        node->setMesh(makeBoxMesh(m_drawnStyle, size()));
    }
    if (std::exchange(m_imageChanged, false)) {
        node->setImage(makeImageNode(*window(), m_image, m_drawnStyle.fit, size()));
    }
    if (std::exchange(m_textChanged, false) && m_box != nullptr) {
        node->setText(makeTextNode(*window(), *m_box, m_isTurned));
    }
    return node;
}

void ElementItem::setState(State state, bool isOn)
{
    if (m_states.testFlag(state) != isOn) {
        m_states.setFlag(state, isOn);
        Q_EMIT statesChanged(m_states);
    }
}

void ElementItem::hoverEnterEvent(QHoverEvent * /*event*/)
{
    setState(State::Hover, true);
}

void ElementItem::hoverLeaveEvent(QHoverEvent * /*event*/)
{
    setState(State::Hover, false);
}

void ElementItem::mousePressEvent(QMouseEvent * /*event*/)
{
    setState(State::Active, true);
}

void ElementItem::mouseReleaseEvent(QMouseEvent *event)
{
    setState(State::Active, false);
    if (contains(event->position())) {
        Q_EMIT clicked();
    }
}

void ElementItem::mouseUngrabEvent()
{
    setState(State::Active, false);
}

} // namespace ao::ui

#include "elementitem.moc"
#include "moc_elementitem.cpp"
