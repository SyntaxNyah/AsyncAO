// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "ui/pageelements.h"

#include "ui/controls.h"
#include "ui/effectlayer.h"
#include "ui/flag.h"
#include "ui/scroller.h"

#include <algorithm>
#include <iterator>
#include <utility>

namespace ao::ui {

using namespace Qt::StringLiterals;

namespace {

// Where the box of the element at this index belongs: after the one before it, or after what a rule or a control puts
// first.
std::size_t indexForBox(const Node &node, std::size_t index)
{
    const auto &boxes = node.box->children;
    if (index > 0) {
        return indexOfBox(*node.box, *node.element->children.at(index - 1), index - 1) + 1;
    }
    const auto first = std::ranges::find_if(
        boxes, [](const auto &box) { return box->generatedBox != beforeBox && box->element != nullptr; });
    return static_cast<std::size_t>(std::distance(boxes.begin(), first));
}

// For debugging and tests.
QString nameOf(const Element &element, const QString &generatedBox)
{
    return QStringList{element.tag, element.classes.join(u'.'), generatedBox}.join(u'|');
}

} // namespace

std::size_t indexOfBox(const Box &parent, const Element &element, std::size_t likely)
{
    const auto isIt = [&element](const auto &child) {
        return child != nullptr && child->element == &element && child->generatedBox.isEmpty();
    };
    const auto &boxes = parent.children;
    const auto start = boxes.begin() + static_cast<std::ptrdiff_t>(std::min(likely, boxes.size()));
    auto found = std::find_if(start, boxes.end(), isIt);
    if (found == boxes.end()) {
        found = std::find_if(boxes.begin(), start, isIt);
    }
    return static_cast<std::size_t>(std::distance(boxes.begin(), found));
}

void PageElements::build()
{
    addNodes(addNode(*m_page.content, *m_page.rootBox, &m_page.screen));
}

Node &PageElements::addNode(Element &element, Box &box, QQuickItem *parentItem)
{
    auto *item = new ElementItem(parentItem);
    item->setObjectName(nameOf(element, box.generatedBox));
    box.element = &element;
    Node &node = m_page.nodes.add(element, box, *item);
    m_states.connectNode(node);
    if (box.generatedBox.isEmpty()) {
        m_controls.add(node);
        applyAttributes(node);
        m_selection.connectNode(node);
        attachEmbedded(node);
    }
    m_styles.styleNode(node);
    return node;
}

void PageElements::applyAttributes(Node &node)
{
    const Element &element = *node.element;
    node.item->setObjectName(nameOf(element, {}));
    const QString source = element.attributes.value(u"src"_s);
    if (const QString asset = element.attributes.value(u"asset"_s); asset.isEmpty()) {
        node.item->setImage(source, m_page.pictures.current().value(source));
    } else {
        const QImage picture = m_assets.picture(asset);
        node.item->setImage({}, picture);
        node.item->setState(State::PlaceholderShown, picture.isNull());
        node.isOutdated = true;
        m_page.showsAgain = true;
    }
    node.item->setPictures(&m_page.pictures.current());

    if (isLabel(element)) {
        // The keyboard goes to the control inside.
        node.item->setInteractive(m_page.theme->styles.hasStateRules(element), true);
        node.item->setActiveFocusOnTab(false);
        node.item->setTakesFocus(false);
    } else if (!isControl(element) && !isOption(element)) {
        const auto has = [&element](QStringView action) { return !element.attributes.value(action).isEmpty(); };
        const bool isDoubleClickable = has(u"on-double-click");
        const bool isGrip = has(u"resize");
        const bool followsMouse = has(u"preview");
        node.item->setInteractive(followsMouse || m_page.theme->styles.hasStateRules(element),
                                  has(u"on-click") || isDoubleClickable);
        node.item->setDoubleClickable(isDoubleClickable || isGrip);
        node.item->setTracksPointer(isGrip);
    }
    node.item->setRightClickable(!element.attributes.value(u"on-right-click"_s).isEmpty());
    node.item->setTakesSteps(element.attributes.contains(u"scroll-through"_s));
    node.item->setMovable(!m_page.isLayoutLocked && element.attributes.contains(u"move"_s));
    node.item->setDraggable(!m_page.isLayoutLocked && !element.attributes.value(u"drag"_s).isEmpty());
    const bool isLockedGrip = m_page.isLayoutLocked && !element.attributes.value(u"resize"_s).isEmpty();
    const bool isDisabled = isLockedGrip || isTrue(element.attributes.value(u"disabled"_s));
    node.item->setEnabled(!isDisabled);
    node.element->states.setFlag(State::Disabled, isDisabled);
}

void PageElements::addNodes(Node &node)
{
    const Element &element = *node.element;
    Box &box = *node.box;
    if (box.style.scrolls()) {
        m_scrolling.add(node);
    }

    if (element.tag == u"select") {
        box.append(makeTextBox({}, box.style));
    }
    addGeneratedBox(node, beforeBox);
    addBoxes(node, 0, element.children.size());
    addGeneratedBox(node, afterBox);
    addGeneratedBox(node, placeholderBox);
    addGeneratedBox(node, thumbBox);
    for (const QStringView part : {scrollbarBox, scrollbarThumbBox, scrollbarXBox, scrollbarXThumbBox}) {
        addGeneratedBox(node, part);
    }
    if (element.attributes.contains(u"bind"_s)) {
        m_controls.showValue(node);
    }
    if (node.editor != nullptr) {
        node.item->setState(State::PlaceholderShown, node.editor->content().isEmpty());
    }
}

void PageElements::addChildren(Node &node, std::size_t index, std::vector<std::unique_ptr<Element>> added)
{
    if (added.empty()) {
        return;
    }
    const std::size_t end = index + added.size();
    node.element->insert(index, std::move(added));
    addBoxes(node, index, end);
    m_styles.changedChildren(node);
}

void PageElements::addBoxes(Node &node, std::size_t index, std::size_t end)
{
    while (index < end) {
        const std::size_t unfilled = addUnfilled(node, index, end);
        if (unfilled == 0) {
            insertChild(node, index);
        }
        index += std::max<std::size_t>(unfilled, 1);
    }
}

// Those that come next up to the end; returns how many there are. They get no items yet, only boxes.
std::size_t PageElements::addUnfilled(Node &node, std::size_t index, std::size_t end)
{
    const auto &elements = node.element->children;
    std::vector<std::unique_ptr<Box>> added;
    for (std::size_t i = index; i < end && elements.at(i)->isUnfilled; ++i) {
        auto box = std::make_unique<Box>();
        box->element = elements.at(i).get();
        box->parent = node.box;
        added.push_back(std::move(box));
    }
    if (added.empty()) {
        return 0;
    }
    m_page.needsLayout = true;
    forgetLayout(*node.box);
    const std::size_t count = added.size();
    const std::size_t position = indexForBox(node, index);
    auto &boxes = node.box->children;
    boxes.insert(boxes.begin() + static_cast<std::ptrdiff_t>(position), std::make_move_iterator(added.begin()),
                 std::make_move_iterator(added.end()));
    for (std::size_t i = 0; i < count; ++i) {
        m_styles.styleUnfilled(*boxes.at(position + i));
    }
    return count;
}

// The element is already in the list; this gives it its box and its item.
void PageElements::insertChild(Node &node, std::size_t index)
{
    Element &element = *node.element->children.at(index);
    const std::size_t position = indexForBox(node, index);

    m_page.needsLayout = true;
    if (element.isText()) {
        node.box->insert(position, makeTextBox(shownText(element, node.box->style), node.box->style)).element
            = &element;
        forgetLayout(*node.box);
        return;
    }
    Box &box = node.box->insert(position, std::make_unique<Box>());
    Node &added = addNode(element, box, itemFor(node));
    addNodes(added);
    forgetLayout(*added.box);
    putInOrder(node, added, position);
}

// What the items of the elements inside belong to.
QQuickItem *PageElements::itemFor(const Node &parent)
{
    return parent.scrolledContent != nullptr ? parent.scrolledContent : parent.item;
}

// Later items lie above earlier ones, and Tab goes through them in this order.
void PageElements::putInOrder(const Node &parent, const Node &added, std::size_t position)
{
    const std::vector<std::unique_ptr<Box>> &boxes = parent.box->children;
    const auto isBeside = [&added](const Node *other) {
        return other != nullptr && other->item->parentItem() == added.item->parentItem();
    };
    // In a long list the one before it is there as a rule, and most of those after it are not.
    if (const Node *earlier = position > 0 ? m_page.nodes.find(boxes.at(position - 1).get()) : nullptr;
        isBeside(earlier)) {
        added.item->stackAfter(earlier->item);
        return;
    }
    for (std::size_t i = position + 1; i < boxes.size(); ++i) {
        if (const Node *later = m_page.nodes.find(boxes.at(i).get()); isBeside(later)) {
            added.item->stackBefore(later->item);
            return;
        }
    }
}

void PageElements::removeChildren(Node &node, std::size_t index, std::size_t count)
{
    std::vector<std::size_t> indexes(count);
    std::ranges::generate(indexes, [next = index]() mutable { return next++; });
    removeChildren(node, indexes);
}

void PageElements::removeChildren(Node &node, const std::vector<std::size_t> &indexes)
{
    if (indexes.empty()) {
        return;
    }
    m_page.needsLayout = true;
    forgetLayout(*node.box);
    auto &boxes = node.box->children;
    std::size_t index = indexes.front();
    for (auto &element : node.element->takeChildren(indexes)) {
        // The boxes are in the same order as their elements.
        index = indexOfBox(*node.box, *element, index);
        m_removed.push_back({.element = std::move(element), .contents = {}, .box = std::move(boxes.at(index))});
        ++index;
    }
    std::erase(boxes, nullptr);
    m_styles.changedChildren(node);
}

void PageElements::fillContent(Element &element, Box &box)
{
    const Node &parent = *m_page.nodes.find(box.parent);
    Node &node = addNode(element, box, itemFor(parent));
    addNodes(node);
    const auto found = std::ranges::find(parent.box->children, &box, [](const auto &child) { return child.get(); });
    putInOrder(parent, node, static_cast<std::size_t>(std::distance(parent.box->children.begin(), found)));
}

void PageElements::clearContent(Element &element, Box &box)
{
    const auto found = std::ranges::find(box.parent->children, &box, [](const auto &child) { return child.get(); });
    auto fresh = std::make_unique<Box>();
    fresh->element = &element;
    fresh->parent = box.parent;
    fresh->style = m_page.nodes.find(&box)->style->computed;
    fresh->rect = box.rect;
    fresh->remembered = box.remembered;
    m_removed.push_back({.element = nullptr,
                         .contents = std::exchange(element.children, {}),
                         .box = std::exchange(*found, std::move(fresh))});
    element.states = {};
    element.isUnfilled = true;
}

NodeSet PageElements::removed() const
{
    std::unordered_set<const Box *> outermost;
    for (const Removed &part : m_removed) {
        // A text has no node of its own.
        if (part.element == nullptr || !part.element->isText()) {
            outermost.insert(part.box.get());
        }
    }
    NodeSet gone;
    if (outermost.empty()) {
        return gone;
    }
    // Parents come first.
    for (const auto &node : m_page.nodes) {
        if (outermost.contains(node->box) || gone.contains(m_page.nodes.find(node->box->parent))) {
            gone.insert(node.get());
        }
    }
    return gone;
}

void PageElements::deleteRemoved(const NodeSet &gone)
{
    const std::vector<Removed> removed = std::exchange(m_removed, {});
    if (gone.empty()) {
        return;
    }
    std::vector<ElementItem *> items;
    for (const auto &node : m_page.nodes) {
        // Layers still list the boxes that go; they get new lists before the next frame.
        node->item->setPainted({}, false);
        if (node->scrolledContent != nullptr) {
            node->scrolledContent->setPainted({}, false);
            node->scroller->forgetElements();
        }
        if (!gone.contains(node.get())) {
            continue;
        }
        if (!gone.contains(m_page.nodes.find(node->box->parent))) {
            items.push_back(node->item);
        }
        letGo(*node);
        delete std::exchange(node->layer, nullptr);
        node->scroller.reset();
    }
    // Each takes the items inside it along.
    qDeleteAll(items);
    m_page.nodes.remove(gone);
}

void PageElements::letGoOfAll() const
{
    for (const auto &node : m_page.nodes) {
        letGo(*node);
    }
}

// Whatever its items still announce while they are deleted, nobody listens any more.
void PageElements::letGo(const Node &node) const
{
    node.item->disconnect(&m_page.screen);
    if (node.editor != nullptr) {
        node.editor->item().disconnect(&m_page.screen);
    }
}

void PageElements::addGeneratedBoxes(Node &node)
{
    for (const QStringView name : {beforeBox, afterBox, placeholderBox, thumbBox, scrollbarBox, scrollbarThumbBox,
                                   scrollbarXBox, scrollbarXThumbBox}) {
        addGeneratedBox(node, name);
    }
}

void PageElements::addGeneratedBox(Node &node, QStringView name)
{
    std::vector<std::unique_ptr<Box>> &boxes = node.box->children;
    const bool isThere = std::ranges::contains(boxes, name, [](const auto &box) { return box->generatedBox; });
    const bool isDown = name == scrollbarBox || name == scrollbarThumbBox;
    const bool isAcross = name == scrollbarXBox || name == scrollbarXThumbBox;
    const bool isScrollbar = (isDown && node.box->style.overflowY == Overflow::Scroll)
        || (isAcross && node.box->style.overflowX == Overflow::Scroll);
    const bool isPart = (name == placeholderBox && node.editor != nullptr)
        || (name == thumbBox && isRange(*node.element)) || (isScrollbar && node.scroller != nullptr);
    const bool canHave = (name == beforeBox || name == afterBox || isPart);
    if (isThere || !canHave || !m_page.theme->styles.hasGeneratedBox(*node.element, name)) {
        return;
    }
    auto box = std::make_unique<Box>();
    box->generatedBox = name.toString();
    // The label of a <select> stays in front.
    const std::size_t start = node.element->tag == u"select" ? 1 : 0;
    const bool isFirst = name == beforeBox;
    Node &added = addNode(*node.element, node.box->insert(isFirst ? start : boxes.size(), std::move(box)), node.item);
    if (!isPart) {
        added.box->anchor = Box::Anchor::Positioned;
    } else {
        added.box->anchor = name == placeholderBox ? Box::Anchor::ContentBox : Box::Anchor::PaddingBox;
    }
    if (name == thumbBox) {
        m_states.connectPart(added);
        m_controls.addThumb(node, added);
    } else if (isScrollbar) {
        m_states.connectPart(added);
        m_scrolling.addScrollbar(node, added);
    }
    if (isFirst && node.item->childItems().constFirst() != added.item) {
        added.item->stackBefore(node.item->childItems().constFirst());
    }
}

void PageElements::addGeneratedBoxesInside(Node &node)
{
    if (!node.box->generatedBox.isEmpty()) {
        return;
    }
    // Adding one changes the list that is gone through.
    std::vector<Node *> inside;
    inside.reserve(node.box->children.size());
    for (const auto &child : node.box->children) {
        inside.push_back(m_page.nodes.find(child.get()));
    }
    std::erase(inside, nullptr);
    addGeneratedBoxes(node);
    for (Node *child : inside) {
        addGeneratedBoxesInside(*child);
    }
}

void PageElements::restyleChanged()
{
    for (Node *node : m_styles.takeRestyled()) {
        addGeneratedBoxesInside(*node);
        m_styles.styleNode(*node);
        m_styles.styleInside(*node->box);
    }
}

void PageElements::updatePlaceholder(Node &field)
{
    Node *part = m_page.partOf(field, placeholderBox);
    if (part == nullptr) {
        return;
    }
    const auto &paragraphs = part->box->children;
    if ((paragraphs.empty() ? QString() : paragraphs.front()->fullText) == generatedTextOf(*part)) {
        return;
    }
    m_styles.updateText(*part);
    forgetLayout(*part->box);
    m_page.needsLayout = true;
    m_page.screen.polish();
}

void PageElements::embed(const QString &id, QQuickItem &item)
{
    m_embedded.insert(id, &item);
    if (Node *node = m_page.nodes.findId(id)) {
        attachEmbedded(*node);
        m_page.showsAgain = true;
        m_page.screen.polish();
    }
}

void PageElements::attachEmbedded(Node &node)
{
    if (QQuickItem *item = m_embedded.value(node.element->id)) {
        node.embedded = item;
        node.isOutdated = true;
        item->setParentItem(node.item);
    }
}

} // namespace ao::ui
