#include "ui/elementitem.h"

#include "ui/boxmesh.h"
#include "ui/shadernode.h"

#include <QQuickWindow>
#include <QSGGeometryNode>
#include <QSGImageNode>
#include <QSGTextNode>
#include <QSGVertexColorMaterial>

#include <algorithm>
#include <utility>
#include <vector>

namespace ao::ui {

namespace {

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

    // The first one in the list lies on top.
    void setGradients(const ComputedStyle &style, QSizeF size)
    {
        for (const ShaderNode *gradient : std::as_const(m_gradients)) {
            delete gradient;
        }
        m_gradients.clear();
        const PaddingBox inside = paddingBoxOf(style, size);
        for (const Gradient &gradient : style.backgroundImages) {
            auto *node = new ShaderNode(Shader::Gradient);
            node->setRect(inside.rect);
            node->setValues(gradientValues(gradient, inside.rect.size(), inside.radii));
            if (m_box != nullptr) {
                insertChildNodeAfter(node, m_box);
            } else {
                prependChildNode(node);
            }
            m_gradients.push_back(node);
        }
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
    std::vector<ShaderNode *> m_gradients;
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

QSGTextNode *makeTextNode(QQuickWindow &window, const Box &box, bool usesOwnLetters)
{
    QSGTextNode *node = nullptr;
    for (const auto &child : box.children) {
        if (!child->text) {
            continue;
        }
        if (node == nullptr) {
            node = window.createTextNode();
            node->setColor(box.style.color);
            // The system draws the sharpest letters, but only upright and on an opaque background.
            node->setRenderType(usesOwnLetters ? QSGTextNode::CurveRendering : QSGTextNode::NativeRendering);
        }
        node->addTextLayout(child->rect.topLeft(), child->text.get());
    }
    return node;
}

} // namespace

ElementItem::ElementItem(QQuickItem *parent) : StyledItem(parent)
{
    setFlag(ItemHasContents);
}

void ElementItem::show(const Box &box, QPointF position)
{
    place(box, position);
    setClip(box.style.overflow == Overflow::Scroll);
    updateLook(box);
}

void ElementItem::showOwnBox(const Box &box, QPointF position)
{
    setPosition(position);
    setSize(box.rect.size());
    updateLook(box);
}

void ElementItem::updateLook(const Box &box)
{
    const ComputedStyle &style = box.style;
    const bool isResized = m_drawnSize != box.rect.size();
    const bool usesOwnLetters = m_isCaptured || isDistorted();
    m_boxChanged = m_boxChanged || isResized || looksDifferent(style, m_drawnStyle);
    m_textChanged = m_textChanged || isResized || m_usesOwnLetters != usesOwnLetters
        || style.color != m_drawnStyle.color || style.font != m_drawnStyle.font;
    m_imageChanged = m_imageChanged || (isResized && !m_image.isNull());
    m_box = &box;
    m_drawnStyle = style;
    m_drawnSize = box.rect.size();
    m_usesOwnLetters = usesOwnLetters;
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

void ElementItem::setCaptured(bool isCaptured)
{
    if (m_isCaptured != isCaptured) {
        m_isCaptured = isCaptured;
        m_usesOwnLetters = isCaptured || isDistorted();
        m_textChanged = true;
        update();
    }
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
        node->setGradients(m_drawnStyle, size());
    }
    if (std::exchange(m_imageChanged, false)) {
        node->setImage(makeImageNode(*window(), m_image, m_drawnStyle.fit, size()));
    }
    if (std::exchange(m_textChanged, false) && m_box != nullptr) {
        node->setText(makeTextNode(*window(), *m_box, m_usesOwnLetters));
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

#include "moc_elementitem.cpp"
