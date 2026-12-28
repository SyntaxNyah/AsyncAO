// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "ui/layernode.h"

#include "ui/boxnode.h"
#include "ui/picturenode.h"
#include "ui/shadernode.h"
#include "ui/textpicture.h"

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
    Picture,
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
    // Of the box, without its shadows.
    QRectF boxArea{}; // NOLINT(readability-redundant-member-init)
    // Where an inline element goes on in another line.
    bool isCutLeft = false;
    bool isCutRight = false;
    const std::vector<PictureQuad> *quads = nullptr;
    // Text with the same font and colour has the same number, and so do pictures of one texture.
    std::size_t groupKey = 0;
    std::size_t level = 0;
};

// A rectangle of this size within a space, or around it, where object-position says.
QRectF placed(QSizeF size, const QRectF &space, const std::array<Length, 2> &position)
{
    const QPointF offset(position.front().resolveOrZero(space.width() - size.width()),
                         position.back().resolveOrZero(space.height() - size.height()));
    return {space.topLeft() + offset, size};
}

// A picture much larger than where it is shown needs smaller copies. Between half and whole size, whichever it has
// stays, so that a size that moves back and forth does not switch.
Sampling samplingFor(const ComputedStyle &style, QSize picture, QSizeF shown, double pixelRatio, Sampling before)
{
    if (!style.smoothsPictures) {
        return Sampling::Pixelated;
    }
    constexpr double smallest = 0.5;
    constexpr double largest = 1;
    const double scale
        = std::min(shown.width() * pixelRatio / picture.width(), shown.height() * pixelRatio / picture.height());
    const bool hasCopies = before == Sampling::WithSmallerCopies;
    return scale < smallest || (scale < largest && hasCopies) ? Sampling::WithSmallerCopies : Sampling::Smooth;
}

// How large the whole picture is shown for object-fit, also where not all of it is seen.
QSizeF shownSizeOf(QSizeF picture, Fit fit, QSizeF space)
{
    const QSizeF contained = picture.scaled(space, Qt::KeepAspectRatio);
    switch (fit) {
    case Fit::Contain:
        return contained;
    case Fit::Cover:
        return picture.scaled(space, Qt::KeepAspectRatioByExpanding);
    case Fit::None:
        return picture;
    case Fit::ScaleDown:
        return contained.width() < picture.width() ? contained : picture;
    case Fit::Fill:
        break;
    }
    return space;
}

void placeImage(QSGImageNode &node, const QImage &image, const ComputedStyle &style, const QRectF &space)
{
    const QRectF wholeArea = placed(shownSizeOf(image.size(), style.fit, space.size()), space, style.objectPosition);
    // What lies outside the element is not shown.
    const QRectF seen = wholeArea & space;
    const double scaleX = image.width() / wholeArea.width();
    const double scaleY = image.height() / wholeArea.height();
    node.setRect(seen);
    node.setSourceRect(QRectF((seen.x() - wholeArea.x()) * scaleX, (seen.y() - wholeArea.y()) * scaleY,
                              seen.width() * scaleX, seen.height() * scaleY));
}

QSGTextNode *makeTextNode(QQuickWindow &window, const Box &box, bool usesOwnLetters, const QColor &color,
                          QPointF offset, double pixelRatio)
{
    QSGTextNode *node = window.createTextNode();
    node->setColor(color);
    node->setRenderType(usesOwnLetters ? QSGTextNode::CurveRendering : QSGTextNode::NativeRendering);
    const SelectionColors selection = selectionColorsOf(box.style);
    node->setSelectionColor(selection.background);
    node->setSelectionTextColor(selection.letters);
    for (const auto &child : box.children) {
        if (child->text) {
            const bool isSelected = child->selected.start != child->selected.end;
            const int start = isSelected ? static_cast<int>(shownLetter(*child, child->selected.start)) : -1;
            const int count = isSelected ? static_cast<int>(shownLetter(*child, child->selected.end)) - start : -1;
            // The system's letters are drawn for whole pixels.
            for (int i = 0; i < child->text->lineCount(); ++i) {
                const QTextLine line = child->text->lineAt(i);
                const QPointF corner(line.naturalTextRect().left(), line.y() + line.ascent());
                const QPointF drawn = onPixels(child->rect.topLeft() + corner, pixelRatio);
                node->addTextLayout(drawn - corner + offset, child->text.get(), start, count, i, 1);
            }
        }
    }
    return node;
}

// Nothing for a picture without a size.
QSGImageNode *makePictureNode(QQuickWindow &window, const TextPicture &picture)
{
    if (picture.image.isNull()) {
        return nullptr;
    }
    QSGImageNode *node = window.createImageNode();
    node->setTexture(window.createTextureFromImage(picture.image));
    node->setOwnsTexture(true);
    node->setFiltering(QSGTexture::Linear);
    node->setRect(picture.area);
    return node;
}

// A part of an inline element has no border and no round corners where its line ended.
ComputedStyle openAtTheCut(ComputedStyle style, const Part &part)
{
    if (part.isCutLeft) {
        style.borderWidth.left = 0;
        style.radius.topLeft = style.radius.bottomLeft = {};
    }
    if (part.isCutRight) {
        style.borderWidth.right = 0;
        style.radius.topRight = style.radius.bottomRight = {};
    }
    return style;
}

// Whether the first can be drawn before the second within one level.
bool isInOrder(const Part &first, const Part &second)
{
    return first.kind < second.kind || (first.kind == second.kind && first.groupKey == second.groupKey);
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

// One layer of an element's background. Gradients are drawn by their own node, and pictures together with others.
struct BackgroundPiece
{
    std::unique_ptr<ShaderNode> gradient;
    // Empty without a picture, and one quad with it.
    std::vector<PictureQuad> picture;
    Sampling sampling = Sampling::Smooth;
};

Tiling movedBy(Tiling tiling, QPointF offset)
{
    tiling.area.translate(offset);
    tiling.origin += offset;
    return tiling;
}

void addBoxParts(std::vector<Part> &parts, const Painted &element, double pixelRatio)
{
    const Box &box = *element.box;
    // An inline element has one box in each of its lines.
    const QList<QRectF> areas = box.fragments.isEmpty() ? QList{QRectF({0, 0}, element.size)} : box.fragments;
    for (qsizetype i = 0; i < areas.size(); ++i) {
        const QRectF boxArea(onPixels(areas.at(i).topLeft(), pixelRatio),
                             onPixels(areas.at(i).bottomRight(), pixelRatio));
        const QPointF start = element.place + boxArea.topLeft();
        parts.push_back({.kind = Kind::Box,
                         .area = boxAreaOf(box.style, boxArea.size()).translated(start),
                         .element = &element,
                         .boxArea = QRectF(start, boxArea.size()),
                         .isCutLeft = i > 0,
                         .isCutRight = i + 1 < areas.size()});
    }
}

// The pictures must share one texture, and there must be at least one.
void addPictures(std::vector<Part> &parts, const std::vector<PictureQuad> &quads)
{
    QRectF covered;
    for (const PictureQuad &quad : quads) {
        covered |= quad.tiling.area;
    }
    parts.push_back({.kind = Kind::Picture,
                     .area = covered,
                     .quads = &quads,
                     .groupKey = static_cast<std::size_t>(quads.front().texture->comparisonKey())});
}

// How many parts from the first one on can be drawn together with it.
std::size_t countOfGroup(std::span<const Part> parts)
{
    const Part &first = parts.front();
    const auto isInGroup = [&first](const Part &part) {
        return part.kind == first.kind && part.level == first.level && part.groupKey == first.groupKey;
    };
    return static_cast<std::size_t>(std::distance(parts.begin(), std::ranges::find_if_not(parts, isInGroup)));
}

// Uses the nodes of the last time first.
template<typename Node> Node &nextNode(std::vector<std::unique_ptr<Node>> &nodes, std::size_t &usedCount)
{
    if (usedCount == nodes.size()) {
        nodes.push_back(std::make_unique<Node>());
    }
    return *nodes.at(usedCount++);
}

// Both return how many parts had room in the node.
std::size_t fillPictures(PictureNode &node, std::span<const Part> parts)
{
    node.clear();
    std::size_t count = 0;
    for (; count < parts.size() && node.hasRoomFor(parts[count].quads->size()); ++count) {
        for (const PictureQuad &quad : *parts[count].quads) {
            node.add(quad);
        }
    }
    node.finish();
    return count;
}

std::size_t fillBoxes(BoxNode &node, std::span<const Part> parts, double pixelRatio)
{
    node.clear();
    std::size_t count = 0;
    for (; count < parts.size() && node.hasRoomFor(parts[count].element->box->style); ++count) {
        const Part &part = parts[count];
        const ComputedStyle &style = part.element->box->style;
        if (part.isCutLeft || part.isCutRight) {
            node.add(openAtTheCut(style, part), part.boxArea, pixelRatio);
        } else {
            node.add(style, part.boxArea, pixelRatio);
        }
    }
    node.finish();
    return count;
}

} // namespace

// Deleting a node also takes it out of its parent.
struct LayerNode::ElementNodes
{
    std::unique_ptr<QSGSimpleRectNode> rectangle;
    // From the farthest layer to the nearest.
    std::vector<BackgroundPiece> background;
    // The pieces of the border picture, which share one texture.
    std::vector<PictureQuad> frame;
    // The texture comes before the node, which still uses it while it goes.
    std::shared_ptr<QSGTexture> imageTexture;
    std::unique_ptr<QSGImageNode> image;
    qint64 shownImage = 0;
    Sampling imageSampling = Sampling::Smooth;

    // Its place is a matrix, so that text can move without being made again.
    std::unique_ptr<QSGTransformNode> textPlace;
    std::size_t shownText = 0;
    std::size_t groupKey = 0;

    int shownRevision = -1;
    bool hasOwnLetters = false;

    void update(QQuickWindow &window, const Painted &element, bool usesOwnLetters);
    void updateBackground(QQuickWindow &window, const Painted &element);
    static void updateGradient(BackgroundPiece &piece, const Painted &element, const BackgroundLayer &layer,
                               double pixelRatio);
    static void updatePicture(QQuickWindow &window, BackgroundPiece &piece, const Painted &element,
                              const BackgroundLayer &layer);
    void updateFrame(QQuickWindow &window, const Painted &element);
    void updateImage(QQuickWindow &window, const Painted &element, const QRectF &area);
    void placeText(QPointF place);
    void updateText(QQuickWindow &window, const Painted &element, bool usesOwnLetters);
    void addParts(std::vector<Part> &parts, const Painted &element, double pixelRatio) const;
};

void LayerNode::ElementNodes::updateGradient(BackgroundPiece &piece, const Painted &element,
                                             const BackgroundLayer &layer, double pixelRatio)
{
    const auto &gradient = layer.image->gradient;
    const BackgroundAreas areas = backgroundAreasOf(*element.box, layer, element.size, pixelRatio);
    const auto tiling = placeTiles(layer, areas, std::nullopt, 1);
    if (!gradient || !tiling) {
        piece.gradient.reset();
        return;
    }
    if (piece.gradient == nullptr) {
        piece.gradient = std::make_unique<ShaderNode>(Shader::Gradient);
    }
    piece.gradient->setRect(tiling->area.translated(element.place));
    piece.gradient->setValues(gradientValues(*gradient, *tiling, areas));
}

void LayerNode::ElementNodes::updatePicture(QQuickWindow &window, BackgroundPiece &piece, const Painted &element,
                                            const BackgroundLayer &layer)
{
    piece.picture.clear();
    if (element.pictures == nullptr) {
        return;
    }
    const auto found = element.pictures->constFind(layer.image->picture);
    if (found == element.pictures->cend() || found->isNull()) {
        return;
    }
    const QImage &source = *found;
    const double pixelRatio = window.effectiveDevicePixelRatio();
    const BackgroundAreas areas = backgroundAreasOf(*element.box, layer, element.size, pixelRatio);
    const auto tiling = placeTiles(layer, areas, QSizeF(source.size()), pixelRatio);
    if (!tiling) {
        return;
    }
    piece.sampling = samplingFor(element.box->style, source.size(), tiling->tile, pixelRatio, piece.sampling);
    auto texture = PictureTextures::of(window).get(window, source, piece.sampling);
    if (texture == nullptr) {
        return;
    }
    piece.picture.push_back({.tiling = movedBy(*tiling, element.place),
                             .clip = areas.clip.translated(element.place),
                             .radii = areas.clipRadii,
                             .texture = std::move(texture)});
}

void LayerNode::ElementNodes::updateBackground(QQuickWindow &window, const Painted &element)
{
    const ComputedStyle &style = element.box->style;
    // One that only shows in the letters is drawn by an EffectLayer.
    const QList<BackgroundLayer> layers = style.clipsToText() ? QList<BackgroundLayer>() : backgroundLayersOf(style);
    background.resize(static_cast<std::size_t>(layers.size()));
    for (qsizetype i = 0; i < layers.size(); ++i) {
        // The first layer in the list lies on top, so the last one is drawn first.
        const BackgroundLayer &layer = layers.at(layers.size() - 1 - i);
        BackgroundPiece &piece = background.at(static_cast<std::size_t>(i));
        if (layer.image->gradient) {
            piece.picture.clear();
            updateGradient(piece, element, layer, window.effectiveDevicePixelRatio());
        } else {
            piece.gradient.reset();
            updatePicture(window, piece, element, layer);
        }
    }
}

void LayerNode::ElementNodes::updateFrame(QQuickWindow &window, const Painted &element)
{
    // Kept until the end, so that the texture is not made again.
    const std::vector<PictureQuad> before = std::exchange(frame, {});
    const QString &name = element.box->style.borderImage.picture;
    if (name.isEmpty() || element.pictures == nullptr) {
        return;
    }
    const auto found = element.pictures->constFind(name);
    if (found == element.pictures->cend() || found->isNull()) {
        return;
    }
    const auto slices
        = sliceBorderImage(element.box->style, element.size, found->size(), window.effectiveDevicePixelRatio());
    if (slices.isEmpty()) {
        return;
    }
    const auto texture = PictureTextures::of(window).get(
        window, *found, element.box->style.smoothsPictures ? Sampling::Smooth : Sampling::Pixelated);
    if (texture == nullptr) {
        return;
    }
    for (const BorderSlice &slice : slices) {
        const Tiling tiling = movedBy(slice.tiling, element.place);
        frame.push_back(
            {.tiling = tiling, .source = slice.source, .clip = tiling.area, .radii = {}, .texture = texture});
    }
}

void LayerNode::ElementNodes::updateImage(QQuickWindow &window, const Painted &element, const QRectF &area)
{
    const QSizeF size = area.size();
    if (element.image == nullptr || element.image->isNull() || size.isEmpty()) {
        image.reset();
        imageTexture.reset();
        return;
    }
    // Not in pixels of the screen: smaller copies look softer, so only much smaller pictures get them.
    const ComputedStyle &style = element.box->style;
    const Sampling sampling = samplingFor(style, element.image->size(),
                                          shownSizeOf(element.image->size(), style.fit, size), 1, imageSampling);
    if (image == nullptr || shownImage != element.image->cacheKey() || sampling != imageSampling) {
        image.reset();
        imageTexture = PictureTextures::of(window).get(window, *element.image, sampling);
        if (imageTexture == nullptr) {
            return;
        }
        image.reset(window.createImageNode());
        image->setTexture(imageTexture.get());
        image->setOwnsTexture(false);
        image->setFiltering(imageTexture->filtering());
        image->setMipmapFiltering(imageTexture->mipmapFiltering());
        shownImage = element.image->cacheKey();
        imageSampling = sampling;
    }
    placeImage(*image, *element.image, style, area);
}

void LayerNode::ElementNodes::update(QQuickWindow &window, const Painted &element, bool letters)
{
    const ComputedStyle &style = element.box->style;
    const QRectF area(element.place, element.size);
    if (!isPlain(style) || !element.box->fragments.isEmpty()) {
        rectangle.reset();
    } else {
        if (rectangle == nullptr) {
            rectangle = std::make_unique<QSGSimpleRectNode>();
        }
        rectangle->setRect(area);
        rectangle->setColor(style.background);
    }

    if (element.isTextOnly) {
        // Shadows and lines are no part of the letters.
        rectangle.reset();
        const std::size_t text = qHashMulti(0, textStampOf(*element.box), letters);
        if (textPlace == nullptr || shownText != text) {
            shownText = text;
            textPlace = std::make_unique<QSGTransformNode>();
            textPlace->appendChildNode(
                makeTextNode(window, *element.box, letters, Qt::black, {}, window.effectiveDevicePixelRatio()));
        }
        placeText(element.place);
        return;
    }
    updateBackground(window, element);
    updateFrame(window, element);
    updateImage(window, element, area);
    if (shownRevision != element.revision || hasOwnLetters != letters) {
        shownRevision = element.revision;
        hasOwnLetters = letters;
        updateText(window, element, letters);
    }
    placeText(element.place);
}

void LayerNode::ElementNodes::updateText(QQuickWindow &window, const Painted &element, bool usesOwnLetters)
{
    const Box &box = *element.box;
    const bool hasText = std::ranges::any_of(box.children, [](const auto &child) { return child->text != nullptr; });
    if (!hasText) {
        textPlace.reset();
        return;
    }
    const ComputedStyle &style = box.style;
    const QColor letters = style.fillColor.value_or(style.color);
    groupKey = qHashMulti(0, letters.rgba(), style.font);
    for (const Shadow &shadow : style.textShadows) {
        groupKey = qHashMulti(groupKey, shadow.color.rgba(), shadow.offset.x(), shadow.offset.y(), shadow.blur);
    }
    const double pixelRatio = window.effectiveDevicePixelRatio();
    const LineDecoration &lines = style.decoration;
    if ((lines.hasLines() && !lines.isPlain()) || style.stroke.width > 0) {
        groupKey = qHashMulti(groupKey, lines.isUnderlined, lines.isOverlined, lines.isStruckOut,
                              lines.color.value_or(style.color).rgba(), lines.style, lines.thickness.pixels,
                              lines.thickness.percent, lines.offset.pixels, lines.offset.percent, style.stroke.width,
                              style.stroke.color.value_or(style.color).rgba(), pixelRatio);
    }
    const std::size_t text = qHashMulti(groupKey, textStampOf(box), usesOwnLetters, pixelRatio);
    if (textPlace == nullptr || shownText != text) {
        shownText = text;
        textPlace = std::make_unique<QSGTransformNode>();
        // The first shadow in the list lies on top of the others, and the letters on top of all.
        for (qsizetype i = hasBlurredTextShadow(style) ? 0 : style.textShadows.size(); i > 0; --i) {
            const Shadow &shadow = style.textShadows.at(i - 1);
            textPlace->appendChildNode(
                makeTextNode(window, box, usesOwnLetters, shadow.color, shadow.offset, pixelRatio));
        }
        if (QSGNode *under = makePictureNode(window, paintUnderText(box, pixelRatio))) {
            textPlace->appendChildNode(under);
        }
        textPlace->appendChildNode(makeTextNode(window, box, usesOwnLetters, letters, {}, pixelRatio));
        if (QSGNode *over = makePictureNode(window, paintOverText(box, pixelRatio))) {
            textPlace->appendChildNode(over);
        }
    }
}

void LayerNode::ElementNodes::placeText(QPointF place)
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

// What the element consists of, from the farthest to the nearest.
void LayerNode::ElementNodes::addParts(std::vector<Part> &parts, const Painted &element, double pixelRatio) const
{
    const Box &box = *element.box;
    const QRectF area(element.place, element.size);
    if (rectangle != nullptr) {
        parts.push_back({.kind = Kind::Rectangle, .area = area, .node = rectangle.get()});
    } else if (!element.isTextOnly && hasBox(box.style)) {
        addBoxParts(parts, element, pixelRatio);
    }
    for (const BackgroundPiece &piece : background) {
        if (piece.gradient != nullptr) {
            parts.push_back({.kind = Kind::Gradient, .area = area, .node = piece.gradient.get()});
        } else if (!piece.picture.empty()) {
            addPictures(parts, piece.picture);
        }
    }
    if (!frame.empty()) {
        addPictures(parts, frame);
    }
    if (image != nullptr) {
        parts.push_back({.kind = Kind::Image, .area = area, .node = image.get()});
    }
    if (textPlace != nullptr) {
        parts.push_back({.kind = Kind::Text,
                         .area = textAreaOf(box).translated(element.place),
                         .node = textPlace.get(),
                         .groupKey = groupKey});
    }
}

LayerNode::LayerNode() = default;

LayerNode::~LayerNode() = default;

void LayerNode::show(QQuickWindow &window, const std::vector<Painted> &elements, bool usesOwnLetters)
{
    std::unordered_map<const Box *, std::unique_ptr<ElementNodes>> before = std::exchange(m_elementNodes, {});
    std::vector<Part> parts;
    const double pixelRatio = window.effectiveDevicePixelRatio();
    for (const Painted &element : elements) {
        const auto found = before.find(element.box);
        std::unique_ptr<ElementNodes> pieces
            = found != before.end() ? std::move(found->second) : std::make_unique<ElementNodes>();
        pieces->update(window, element, usesOwnLetters);
        pieces->addParts(parts, element, pixelRatio);
        m_elementNodes.emplace(element.box, std::move(pieces));
    }
    assignLevels(parts);
    std::ranges::stable_sort(parts, {},
                             [](const Part &part) { return std::tuple(part.level, part.kind, part.groupKey); });

    std::vector<QSGNode *> order;
    std::size_t usedBoxes = 0;
    std::size_t usedPictures = 0;
    for (std::span<const Part> remaining = parts; !remaining.empty();) {
        const Part &first = remaining.front();
        std::size_t drawnCount = 1;
        if (first.kind == Kind::Picture) {
            PictureNode &pictures = nextNode(m_pictures, usedPictures);
            drawnCount = fillPictures(pictures, remaining.first(countOfGroup(remaining)));
            order.push_back(&pictures);
        } else if (first.kind == Kind::Box) {
            BoxNode &boxes = nextNode(m_boxes, usedBoxes);
            drawnCount = fillBoxes(boxes, remaining.first(countOfGroup(remaining)), pixelRatio);
            order.push_back(&boxes);
        } else {
            order.push_back(first.node);
        }
        remaining = remaining.subspan(drawnCount);
    }
    m_boxes.resize(usedBoxes);
    m_pictures.resize(usedPictures);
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
