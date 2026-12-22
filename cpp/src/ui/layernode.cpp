#include "ui/layernode.h"

#include "ui/boxnode.h"
#include "ui/shadernode.h"

#include <QSGImageNode>
#include <QSGSimpleRectNode>
#include <QSGTextNode>
#include <QSGTransformNode>

#include <algorithm>
#include <span>
#include <tuple>
#include <utility>

namespace ao::ui {

namespace {

// In the order in which they are drawn within one level.
enum class Kind {
    Rectangle,
    Box,
    Gradient,
    Image,
    Text,
};

// Something to draw: a node, or a box that is drawn together with others.
struct Part
{
    Kind kind = Kind::Box;
    QRectF area;
    QSGNode *node = nullptr;
    const Painted *element = nullptr;
    // Text with the same font and colour has the same number.
    std::size_t look = 0;
    std::size_t level = 0;
};

QRectF centered(QSizeF size, const QRectF &space)
{
    QRectF rect({0, 0}, size);
    rect.moveCenter(space.center());
    return rect;
}

QSGImageNode *makeImageNode(QQuickWindow &window, const QImage &image, QSizeF size)
{
    QSGImageNode *node = window.createImageNode();
    // Pictures share one large texture where they can. Much smaller ones need their own, with smaller copies.
    const bool isShrunk = image.width() > 2 * size.width() || image.height() > 2 * size.height();
    const auto option = isShrunk ? QQuickWindow::TextureHasMipmaps : QQuickWindow::TextureCanUseAtlas;
    node->setTexture(window.createTextureFromImage(image, option));
    node->setOwnsTexture(true);
    node->setFiltering(QSGTexture::Linear);
    node->setMipmapFiltering(isShrunk ? QSGTexture::Linear : QSGTexture::None);
    return node;
}

void placeImage(QSGImageNode &node, const QImage &image, Fit fit, const QRectF &space)
{
    const QSizeF picture = image.size();
    const QRectF whole({0, 0}, picture);
    node.setRect(fit == Fit::Contain ? centered(picture.scaled(space.size(), Qt::KeepAspectRatio), space) : space);
    node.setSourceRect(fit == Fit::Cover ? centered(space.size().scaled(picture, Qt::KeepAspectRatio), whole) : whole);
}

QSGTextNode *makeTextNode(QQuickWindow &window, const Box &box, bool usesOwnLetters)
{
    QSGTextNode *node = window.createTextNode();
    node->setColor(box.style.color);
    node->setRenderType(usesOwnLetters ? QSGTextNode::CurveRendering : QSGTextNode::NativeRendering);
    for (const auto &child : box.children) {
        if (child->text) {
            node->addTextLayout(child->rect.topLeft(), child->text.get());
        }
    }
    return node;
}

QRectF textAreaOf(const Box &box)
{
    QRectF area;
    for (const auto &child : box.children) {
        if (child->text) {
            area |= child->rect;
        }
    }
    return area;
}

// Whether the first can be drawn before the second within one level.
bool isInOrder(const Part &first, const Part &second)
{
    return first.kind < second.kind || (first.kind == second.kind && first.look == second.look);
}

// Whatever lies on something of a later kind has to wait for the next level.
void assignLevels(std::span<Part> parts)
{
    std::size_t last = 0;
    for (std::size_t i = 0; i < parts.size(); ++i) {
        Part &part = parts[i];
        for (const Part &below : parts.first(i)) {
            const std::size_t needed = isInOrder(below, part) ? below.level : below.level + 1;
            if (needed > part.level && below.area.intersects(part.area)) {
                part.level = needed;
            }
        }
        last = std::max(last, part.level);
    }
    // Text waits as long as nothing lies on it, so that most of it comes together in the last level.
    for (std::size_t i = parts.size(); i-- > 0;) {
        Part &part = parts[i];
        if (part.kind != Kind::Text) {
            continue;
        }
        std::size_t latest = last;
        for (const Part &above : parts.subspan(i + 1)) {
            const std::size_t allowed = isInOrder(part, above) ? above.level : above.level - 1;
            if (allowed < latest && above.area.intersects(part.area)) {
                latest = allowed;
            }
        }
        part.level = latest;
    }
}

} // namespace

// Deleting a node also takes it out of its parent.
struct LayerNode::Pieces
{
    std::unique_ptr<QSGSimpleRectNode> rectangle;
    std::vector<std::unique_ptr<ShaderNode>> gradients;
    std::unique_ptr<QSGImageNode> image;
    qint64 shownImage = 0;
    QSizeF imageSize;

    // Its place is a matrix, so that text can move without being made again.
    std::unique_ptr<QSGTransformNode> textPlace;
    std::size_t shownText = 0;
    std::size_t look = 0;

    int shownRevision = -1;
    bool hasOwnLetters = false;

    void update(QQuickWindow &window, const Painted &element, bool usesOwnLetters);
    void placeText(QPointF place);
    void updateText(QQuickWindow &window, const Painted &element, bool usesOwnLetters);
};

void LayerNode::Pieces::update(QQuickWindow &window, const Painted &element, bool letters)
{
    const ComputedStyle &style = element.box->style;
    const QSizeF size = element.box->rect.size();
    const QRectF area(element.place, size);
    if (!isPlain(style)) {
        rectangle.reset();
    } else {
        if (rectangle == nullptr) {
            rectangle = std::make_unique<QSGSimpleRectNode>();
        }
        rectangle->setRect(area);
        rectangle->setColor(style.background);
    }

    const auto gradientCount = static_cast<std::size_t>(style.backgroundImages.size());
    gradients.resize(std::min(gradients.size(), gradientCount));
    const PaddingBox inside = paddingBoxOf(style, size);
    for (std::size_t i = 0; i < gradientCount; ++i) {
        if (i == gradients.size()) {
            gradients.push_back(std::make_unique<ShaderNode>(Shader::Gradient));
        }
        // The first gradient in the list lies on top, so the last one is drawn first.
        const Gradient &gradient = style.backgroundImages.at(static_cast<qsizetype>(gradientCount - 1 - i));
        gradients.at(i)->setRect(inside.rect.translated(element.place));
        gradients.at(i)->setValues(gradientValues(gradient, inside.rect.size(), inside.radii));
    }

    if (element.image == nullptr || element.image->isNull() || size.isEmpty()) {
        image.reset();
    } else {
        if (image == nullptr || shownImage != element.image->cacheKey() || imageSize != size) {
            image.reset(makeImageNode(window, *element.image, size));
            shownImage = element.image->cacheKey();
            imageSize = size;
        }
        placeImage(*image, *element.image, style.fit, area);
    }
    if (shownRevision != element.revision || hasOwnLetters != letters) {
        shownRevision = element.revision;
        hasOwnLetters = letters;
        updateText(window, element, letters);
    }
    placeText(element.place);
}

void LayerNode::Pieces::updateText(QQuickWindow &window, const Painted &element, bool usesOwnLetters)
{
    const Box &box = *element.box;
    const bool hasText = std::ranges::any_of(box.children, [](const auto &child) { return child->text != nullptr; });
    if (!hasText) {
        textPlace.reset();
        return;
    }
    look = qHashMulti(0, box.style.color.rgba(), box.style.font);
    const std::size_t text = qHashMulti(look, textStampOf(box), usesOwnLetters);
    if (textPlace == nullptr || shownText != text) {
        shownText = text;
        textPlace = std::make_unique<QSGTransformNode>();
        textPlace->appendChildNode(makeTextNode(window, box, usesOwnLetters));
    }
}

void LayerNode::Pieces::placeText(QPointF place)
{
    if (textPlace == nullptr) {
        return;
    }
    QMatrix4x4 matrix;
    matrix.translate(static_cast<float>(place.x()), static_cast<float>(place.y()));
    if (textPlace->matrix() != matrix) {
        textPlace->setMatrix(matrix);
    }
}

LayerNode::LayerNode() = default;

LayerNode::~LayerNode() = default;

void LayerNode::show(QQuickWindow &window, const std::vector<Painted> &elements, bool usesOwnLetters)
{
    std::unordered_map<const Box *, std::unique_ptr<Pieces>> before = std::exchange(m_pieces, {});
    std::vector<Part> parts;
    for (const Painted &element : elements) {
        const Box &box = *element.box;
        auto known = before.find(&box);
        std::unique_ptr<Pieces> pieces = known != before.end() ? std::move(known->second) : std::make_unique<Pieces>();
        pieces->update(window, element, usesOwnLetters);

        const QRectF area(element.place, box.rect.size());
        if (pieces->rectangle != nullptr) {
            parts.push_back({.kind = Kind::Rectangle, .area = area, .node = pieces->rectangle.get()});
        } else if (hasBox(box.style)) {
            parts.push_back({.kind = Kind::Box,
                             .area = boxAreaOf(box.style, box.rect.size()).translated(element.place),
                             .element = &element});
        }
        for (const auto &gradient : pieces->gradients) {
            parts.push_back({.kind = Kind::Gradient, .area = area, .node = gradient.get()});
        }
        if (pieces->image != nullptr) {
            parts.push_back({.kind = Kind::Image, .area = area, .node = pieces->image.get()});
        }
        if (pieces->textPlace != nullptr) {
            parts.push_back({.kind = Kind::Text,
                             .area = textAreaOf(box).translated(element.place),
                             .node = pieces->textPlace.get(),
                             .look = pieces->look});
        }
        m_pieces.emplace(&box, std::move(pieces));
    }
    assignLevels(parts);
    std::ranges::stable_sort(parts, {}, [](const Part &part) { return std::tuple(part.level, part.kind, part.look); });

    std::vector<QSGNode *> order;
    std::size_t usedBoxes = 0;
    for (auto part = parts.begin(); part != parts.end();) {
        if (part->kind != Kind::Box) {
            order.push_back(part->node);
            ++part;
            continue;
        }
        const std::size_t level = part->level;
        const auto isTogether = [level](const Part &other) { return other.kind == Kind::Box && other.level == level; };
        const auto end = std::find_if_not(part, parts.end(), isTogether);
        if (usedBoxes == m_boxes.size()) {
            m_boxes.push_back(std::make_unique<BoxNode>());
        }
        BoxNode &boxes = *m_boxes.at(usedBoxes++);
        boxes.clear();
        for (; part != end && boxes.hasRoomFor(part->element->box->style); ++part) {
            boxes.add(part->element->box->style, QRectF(part->element->place, part->element->box->rect.size()));
        }
        boxes.finish();
        order.push_back(&boxes);
    }
    m_boxes.resize(usedBoxes);
    arrange(order);
}

// The scene graph works everything out again when nodes are added or removed, so this only happens for a new order.
void LayerNode::arrange(const std::vector<QSGNode *> &order)
{
    const bool isInPlace = order == m_order
        && std::ranges::all_of(order, [this](const QSGNode *node) { return node->parent() == this; });
    if (isInPlace) {
        return;
    }
    removeAllChildNodes();
    for (QSGNode *node : order) {
        appendChildNode(node);
    }
    m_order = order;
}

} // namespace ao::ui
