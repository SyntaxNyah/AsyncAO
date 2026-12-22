#include "ui/elementitem.h"

#include "ui/boxnode.h"
#include "ui/shadernode.h"

#include <QQuickWindow>
#include <QSGImageNode>
#include <QSGSimpleRectNode>
#include <QSGTextNode>

#include <algorithm>
#include <private/qquickitem_p.h>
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

// Nothing but one opaque colour. Qt draws such rectangles first and skips whatever they hide.
bool isPlain(const ComputedStyle &style)
{
    return style.background.alphaF() == 1 && style.radius == ComputedStyle().radius
        && style.borderWidth == Sides<double>{} && style.shadows.isEmpty();
}

bool hasBox(const ComputedStyle &style)
{
    return style.background.alpha() > 0 || style.borderWidth != Sides<double>{} || !style.shadows.isEmpty();
}

// What the scene graph draws for one element. It deletes child nodes together with their parent.
class ElementNode : public QSGNode
{
public:
    void showBox(const ComputedStyle &style, QSizeF size)
    {
        const bool plain = isPlain(style);
        if (plain || !hasBox(style)) {
            delete std::exchange(m_box, nullptr);
        }
        if (!plain) {
            delete std::exchange(m_rectangle, nullptr);
        }

        if (plain) {
            if (m_rectangle == nullptr) {
                m_rectangle = new QSGSimpleRectNode;
                prependChildNode(m_rectangle);
            }
            m_rectangle->setRect(QRectF({0, 0}, size));
            m_rectangle->setColor(style.background);
        } else if (hasBox(style)) {
            if (m_box == nullptr) {
                m_box = new BoxNode;
                prependChildNode(m_box);
            }
            m_box->setBox(style, size);
        }
        showGradients(style, size);
    }

    void setImage(QSGImageNode *image) { replace(m_image, image); }
    void setText(QSGTextNode *text) { replace(m_text, text); }

private:
    void showGradients(const ComputedStyle &style, QSizeF size)
    {
        const auto count = static_cast<std::size_t>(style.backgroundImages.size());
        while (m_gradients.size() > count) {
            delete m_gradients.back();
            m_gradients.pop_back();
        }
        while (m_gradients.size() < count) {
            auto *node = new ShaderNode(Shader::Gradient);
            QSGNode *under = m_box != nullptr ? static_cast<QSGNode *>(m_box) : m_rectangle;
            if (under != nullptr) {
                insertChildNodeAfter(node, under);
            } else {
                prependChildNode(node);
            }
            m_gradients.push_back(node);
        }
        // Later nodes were put below earlier ones, and the first gradient in the list lies on top.
        const PaddingBox inside = paddingBoxOf(style, size);
        for (std::size_t i = 0; i < count; ++i) {
            const Gradient &gradient = style.backgroundImages.at(static_cast<qsizetype>(i));
            m_gradients.at(i)->setRect(inside.rect);
            m_gradients.at(i)->setValues(gradientValues(gradient, inside.rect.size(), inside.radii));
        }
    }

    template<typename Node> void replace(Node *&current, Node *next)
    {
        delete std::exchange(current, next);
        if (next != nullptr) {
            appendChildNode(next);
        }
    }

    QSGSimpleRectNode *m_rectangle = nullptr;
    BoxNode *m_box = nullptr;
    std::vector<ShaderNode *> m_gradients;
    QSGImageNode *m_image = nullptr;
    QSGTextNode *m_text = nullptr;
};

QSGImageNode *makeImageNode(QQuickWindow &window, const QImage &image, Fit fit, QSizeF size)
{
    QSGImageNode *node = window.createImageNode();
    // Pictures share one large texture where they can. Much smaller ones need their own, with smaller copies.
    const bool isShrunk = image.width() > 2 * size.width() || image.height() > 2 * size.height();
    const auto option = isShrunk ? QQuickWindow::TextureHasMipmaps : QQuickWindow::TextureCanUseAtlas;
    node->setTexture(window.createTextureFromImage(image, option));
    node->setOwnsTexture(true);
    node->setFiltering(QSGTexture::Linear);
    node->setMipmapFiltering(isShrunk ? QSGTexture::Linear : QSGTexture::None);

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

ElementItem::ElementItem(QQuickItem *parent) : StyledItem(parent) { }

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
    const std::size_t textStamp = textStampOf(box);
    m_textChanged = m_textChanged || textStamp != m_drawnText || m_usesOwnLetters != usesOwnLetters
        || style.color != m_drawnStyle.color || style.font != m_drawnStyle.font;
    m_imageChanged = m_imageChanged || (isResized && !m_image.isNull());
    m_box = &box;
    m_drawnStyle = style;
    m_drawnSize = box.rect.size();
    m_drawnText = textStamp;
    m_usesOwnLetters = usesOwnLetters;
    if (m_boxChanged || m_textChanged || m_imageChanged) {
        const bool hasText
            = std::ranges::any_of(box.children, [](const auto &child) { return child->text != nullptr; });
        // Many elements only arrange others; they need no node at all.
        setFlag(ItemHasContents, hasText || hasBox(style) || !style.backgroundImages.isEmpty() || !m_image.isNull());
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

void ElementItem::setCulled(bool isCulled)
{
    if (isCulled == m_isCulled) {
        return;
    }
    m_isCulled = isCulled;
    QQuickItemPrivate::get(this)->setCulled(isCulled);
    if (!isCulled) {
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
    if (m_isCulled) {
        return oldNode;
    }
    // Only this function makes nodes for this item, so the old one is always an ElementNode.
    auto *node = static_cast<ElementNode *>(oldNode);
    if (node == nullptr) {
        node = new ElementNode;
        m_boxChanged = true;
        m_textChanged = true;
        m_imageChanged = !m_image.isNull();
    }
    if (std::exchange(m_boxChanged, false)) {
        node->showBox(m_drawnStyle, size());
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
