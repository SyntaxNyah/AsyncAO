#include "ui/screen.h"

#include "ui/condition.h"
#include "ui/controls.h"
#include "ui/culling.h"
#include "ui/effectlayer.h"
#include "ui/embeddeditem.h"
#include "ui/entrymatch.h"
#include "ui/layers.h"
#include "ui/range.h"

#include <QAccessibilityHints>
#include <QFontMetricsF>
#include <QGuiApplication>
#include <QKeyEvent>
#include <QLoggingCategory>
#include <QQuickWindow>
#include <QRegularExpression>
#include <QStyleHints>
#include <QTextOption>
#include <QWheelEvent>

#include <algorithm>
#include <cmath>
#include <iterator>
#include <numeric>
#include <ranges>
#include <utility>

namespace ao::ui {

using namespace Qt::StringLiterals;

namespace {

Q_STATIC_LOGGING_CATEGORY(lcUi, "ao.ui", QtInfoMsg)

constexpr int rootFontSize = 16;
constexpr double wheelStep = 100;
constexpr double arrowStep = 60;

// What a piece of text shows. Only the spaces of markup run together, so that "&nbsp;" keeps its place.
QString shownText(const Element &text, const ComputedStyle &style)
{
    if (style.spaces == Spaces::Collapse) {
        return text.text;
    }
    // A text layout only breaks at this character.
    QString written = QString(text.asWritten).remove(u'\r');
    if (style.spaces == Spaces::PreserveLines) {
        static const QRegularExpression aroundBreak(u"[ \t\f]*\n[ \t\f]*"_s);
        static const QRegularExpression spaces(u"[ \t\f]+"_s);
        written.replace(aroundBreak, u"\n"_s).replace(spaces, u" "_s);
    }
    return written.replace(u'\n', QChar::LineSeparator);
}

std::unique_ptr<Box> makeTextBox(const QString &text, const ComputedStyle &style)
{
    auto box = std::make_unique<Box>();
    box->fullText = text;
    box->text = std::make_unique<QTextLayout>(text, style.font);
    box->text->setTextOption(textOption(style));
    // Without this, Qt shapes the letters again for drawing.
    box->text->setCacheEnabled(true);
    return box;
}

} // namespace

Screen::Screen(std::shared_ptr<const Theme> theme, QString name, Model model, QQuickItem *parent)
    : QQuickItem(parent), m_theme(std::move(theme)), m_pictures(m_theme->images, m_theme->moving, *this),
      m_rootBox(std::make_unique<Box>()), m_name(std::move(name)), m_model(std::move(model))
{
    m_clock.start();
    // The parent can already have a window, and then nothing announces it.
    followFrames(window());
    connect(this, &QQuickItem::windowChanged, this, &Screen::followFrames);
    m_initialStyle.faces = m_theme->faces;
    m_initialStyle.font.setPixelSize(rootFontSize);
    m_initialStyle.font.setHintingPreference(QFont::PreferNoHinting);
    setActiveFocusOnTab(true);
    setFocus(true);
    const QStyleHints *hints = QGuiApplication::styleHints();
    connect(hints, &QStyleHints::colorSchemeChanged, this, &QQuickItem::polish);
    connect(hints->accessibility(), &QAccessibilityHints::motionPreferenceChanged, this, &QQuickItem::polish);
}

MediaEnvironment Screen::environment() const
{
    const QStyleHints *hints = QGuiApplication::styleHints();
    return {.viewport = size(),
            .isDark = hints->colorScheme() == Qt::ColorScheme::Dark,
            .prefersReducedMotion = hints->accessibility()->motionPreference() == Qt::MotionPreference::ReducedMotion};
}

Screen::~Screen()
{
    // Leaving the window is announced while this object is already half gone.
    disconnect(this, &QQuickItem::windowChanged, this, nullptr);
    // So is losing the focus, by items that go after this.
    for (const auto &node : m_nodes) {
        letGo(*node);
    }
}

// Waits for the first real size, because styles depend on it.
void Screen::build()
{
    const Element *screen = m_theme->screen(m_name);
    if (screen == nullptr) {
        qCWarning(lcUi) << "the theme has no screen" << m_name;
        return;
    }
    m_content = fillIn(*screen, m_model);
    m_filledIn = m_model;
    addNodes(addNode(*m_content, *m_rootBox, this));
    collectAssets();
}

// ---- Following the model

namespace {

bool isSame(const Element &element, const Element &fresh)
{
    return element.source == fresh.source && element.tag == fresh.tag;
}

// Of the outermost <repeat> around the element.
RepeatEntry *outermostEntry(const Element &element)
{
    RepeatEntry *entry = element.entry.get();
    while (entry != nullptr && entry->around != nullptr) {
        entry = entry->around.get();
    }
    return entry;
}

// Where the box of an element inside is in the list. The search begins where it is as a rule, because a list can have
// thousands of them. Every element there has one.
std::size_t placeOfBox(const Box &parent, const Element &element, std::size_t likely)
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

// Where the box of the element at this index belongs: after the one before it, or after what a rule or a control puts
// first.
std::size_t placeForBox(const Node &node, std::size_t index)
{
    const auto &boxes = node.box->children;
    if (index > 0) {
        return placeOfBox(*node.box, *node.element->children.at(index - 1), index - 1) + 1;
    }
    const auto first = std::ranges::find_if(
        boxes, [](const auto &box) { return box->generatedBox != beforeBox && box->element != nullptr; });
    return static_cast<std::size_t>(std::distance(boxes.begin(), first));
}

} // namespace

void Screen::refresh()
{
    const std::unique_ptr<Element> fresh = outline(*m_content->source, m_model);
    ModelChanges changes(m_filledIn, m_model);
    updateElement(m_nodes.root(), *fresh, changes);
    m_filledIn = m_model;
    m_siblingMatches.clear();
    restyleOtherChildren();
    dropRemoved();
    collectAssets();
    for (const auto &node : m_nodes) {
        if (node->element->attributes.contains(u"bind"_s) && node->box->generatedBox.isEmpty()) {
            showValue(*node);
        }
    }
}

void Screen::updateElement(Node &node, Element &fresh, ModelChanges &changes)
{
    Element &element = *node.element;
    element.entry = std::move(fresh.entry);
    if (element.attributes != fresh.attributes || element.classes != fresh.classes || element.id != fresh.id) {
        const bool matters
            = m_theme->styles.matterToSiblings(element, element.classes + fresh.classes, {element.id, fresh.id});
        element.attributes = std::move(fresh.attributes);
        element.classes = std::move(fresh.classes);
        element.id = std::move(fresh.id);
        applyAttributes(node);
        updatePlaceholder(node);
        needRestyle(node, matters);
        changedInside(node);
    }

    if (fresh.isUnfilled) {
        fresh.entry = element.entry;
        fillInLazy(fresh, m_model);
    }

    std::size_t index = 0;
    for (auto &wanted : fresh.children) {
        if (wanted->isOutline) {
            index = updateRepeat(node, index, *wanted->source, changes);
        } else {
            updateChild(node, index, std::move(wanted), changes, element.children.size());
            ++index;
        }
    }
    removeChildren(node, index, element.children.size() - index);
}

// Returns the place after the last element of the <repeat>.
std::size_t Screen::updateRepeat(Node &node, std::size_t index, const Element &repeat, ModelChanges &changes)
{
    struct Shown
    {
        RepeatEntry *entry = nullptr;
        std::size_t start = 0;
        std::size_t elements = 0;
    };
    Element &element = *node.element;
    std::vector<Shown> shown;
    QList<Model::Entry> before;
    for (std::size_t i = index; i < element.children.size(); ++i) {
        RepeatEntry *entry = outermostEntry(*element.children.at(i));
        if (entry == nullptr || entry->repeat != &repeat) {
            break;
        }
        if (shown.empty() || shown.back().entry != entry) {
            shown.push_back({.entry = entry, .start = i});
            before.append(entry->values);
        }
        ++shown.back().elements;
    }

    const bool isReached = changes.reach(repeat);
    const auto entries = m_model.lists.value(repeat.attributes.value(u"model"_s));
    const std::vector<std::optional<std::size_t>> kept = matchEntries(before, entries);
    // Old entries that stay for none of the new ones are filled with those that come at the same place.
    std::vector<std::size_t> nextKept(kept.size() + 1, shown.size());
    for (std::size_t i = kept.size(); i > 0; --i) {
        nextKept.at(i - 1) = kept.at(i - 1).value_or(nextKept.at(i));
    }

    // Which of the old ones each new entry takes over, and what goes. That goes at once, because a search can leave
    // little of a long list.
    std::vector<std::optional<std::size_t>> takenOver(kept.size());
    std::vector<std::size_t> gone;
    std::size_t next = 0;
    const auto dropUpTo = [&](std::size_t end) {
        for (; next < end; ++next) {
            for (std::size_t i = 0; i < shown.at(next).elements; ++i) {
                gone.push_back(shown.at(next).start + i);
            }
        }
    };
    for (std::size_t i = 0; i < kept.size(); ++i) {
        if (const std::optional<std::size_t> place = kept.at(i)) {
            dropUpTo(*place);
        }
        if (next < nextKept.at(i) || kept.at(i)) {
            takenOver.at(i) = next;
            ++next;
        }
    }
    dropUpTo(shown.size());
    removeChildren(node, gone);

    // New elements come in together, so that a long list is not moved for each of them.
    std::vector<std::unique_ptr<Element>> added;
    const auto addWaiting = [&] {
        const std::size_t count = added.size();
        addChildren(node, index, std::exchange(added, {}));
        index += count;
    };
    for (std::size_t i = 0; i < kept.size(); ++i) {
        const Model::Entry &entry = entries.at(static_cast<qsizetype>(i));
        const std::optional<std::size_t> old = takenOver.at(i);
        if (old) {
            addWaiting();
        }
        if (old && kept.at(i) && !isReached) {
            // The next comparison is quick when both share the same values.
            shown.at(*old).entry->values = entry;
            index += shown.at(*old).elements;
            continue;
        }
        const std::unique_ptr<Element> filled = fillInEntry(repeat, entry, m_model);
        if (!old) {
            for (auto &wanted : filled->children) {
                added.push_back(complete(std::move(wanted)));
            }
            continue;
        }
        std::size_t left = shown.at(*old).elements;
        for (auto &wanted : filled->children) {
            left -= updateChild(node, index, std::move(wanted), changes, index + left);
            ++index;
        }
        removeChildren(node, index, left);
    }
    addWaiting();
    return index;
}

// It can have outlines inside.
std::unique_ptr<Element> Screen::complete(std::unique_ptr<Element> wanted) const
{
    const bool isComplete = wanted->entry != nullptr || wanted->source == nullptr;
    return isComplete ? std::move(wanted) : fillIn(*wanted->source, m_model);
}

// Everything is in the order of the theme, so what is missing in between is gone, and what is not found before the end
// is new. Returns how many of the elements up to there are used up.
std::size_t Screen::updateChild(Node &node, std::size_t index, std::unique_ptr<Element> wanted, ModelChanges &changes,
                                std::size_t end)
{
    Element &element = *node.element;
    const auto start = element.children.begin() + static_cast<std::ptrdiff_t>(index);
    const auto last = element.children.begin() + static_cast<std::ptrdiff_t>(end);
    const auto found = std::find_if(start, last, [&wanted](const auto &child) { return isSame(*child, *wanted); });
    if (found == last) {
        std::vector<std::unique_ptr<Element>> added;
        added.push_back(complete(std::move(wanted)));
        addChildren(node, index, std::move(added));
        return 0;
    }
    const auto skipped = static_cast<std::size_t>(std::distance(start, found));
    removeChildren(node, index, skipped);
    Element &child = *element.children.at(index);
    Box &box = *node.box->children.at(placeOfBox(*node.box, child, index));
    if (child.isUnfilled) {
        updateUnfilled(node, child, box, *wanted);
        return skipped + 1;
    }
    if (!child.isText()) {
        updateElement(*m_nodes.find(&box), *wanted, changes);
        return skipped + 1;
    }
    if (child.text.isEmpty() != wanted->text.isEmpty()) {
        restyleAfterChangeInside(node);
    }
    child.entry = std::move(wanted->entry);
    child.text = wanted->text;
    child.asWritten = wanted->asWritten;
    updateText(box, shownText(child, node.box->style));
    return skipped + 1;
}

void Screen::addChildren(Node &node, std::size_t index, std::vector<std::unique_ptr<Element>> added)
{
    if (added.empty()) {
        return;
    }
    const std::size_t end = index + added.size();
    node.element->insert(index, std::move(added));
    addBoxes(node, index, end);
    restyleAfterChangeInside(node);
}

// For the elements from the index up to the end, which are in their list already.
void Screen::addBoxes(Node &node, std::size_t index, std::size_t end)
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
std::size_t Screen::addUnfilled(Node &node, std::size_t index, std::size_t end)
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
    m_needsLayout = true;
    forgetLayout(*node.box);
    const std::size_t count = added.size();
    const std::size_t position = placeForBox(node, index);
    auto &boxes = node.box->children;
    boxes.insert(boxes.begin() + static_cast<std::ptrdiff_t>(position), std::make_move_iterator(added.begin()),
                 std::make_move_iterator(added.end()));
    for (std::size_t i = 0; i < count; ++i) {
        styleUnfilled(*boxes.at(position + i));
    }
    return count;
}

void Screen::removeChildren(Node &node, std::size_t index, std::size_t count)
{
    std::vector<std::size_t> indexes(count);
    std::ranges::iota(indexes, index);
    removeChildren(node, indexes);
}

void Screen::updateUnfilled(Node &parent, Element &element, Box &box, Element &fresh)
{
    const bool matters
        = m_theme->styles.matterToSiblings(element, element.classes + fresh.classes, {element.id, fresh.id});
    const bool hasNewStyle
        = element.classes != fresh.classes || element.id != fresh.id || element.attributes != fresh.attributes;
    element.entry = std::move(fresh.entry);
    element.attributes = std::move(fresh.attributes);
    element.classes = std::move(fresh.classes);
    element.id = std::move(fresh.id);
    if (hasNewStyle) {
        changedInside(parent);
    }
    if (matters) {
        needRestyle(parent, false);
    } else if (hasNewStyle) {
        styleUnfilled(box);
    }
}

// It can be empty now, or not any more, and what is inside has other neighbours.
void Screen::restyleAfterChangeInside(Node &node)
{
    if (!std::exchange(node.hasOtherChildren, true)) {
        m_withOtherChildren.push_back(&node);
    }
    changedInside(node);
}

// Only where a rule asks for the place of an element among the others, or whether there are any.
void Screen::restyleOtherChildren()
{
    const StyleSheet &sheet = m_theme->styles;
    for (Node *node : std::exchange(m_withOtherChildren, {})) {
        node->hasOtherChildren = false;
        const Element &element = *node->element;
        if (sheet.dependsOnChildren(element)) {
            needRestyle(*node, sheet.matterToSiblings(element, element.classes, {element.id}));
        }
    }
}

void Screen::changedInside(Node &node)
{
    const StyleSheet &sheet = m_theme->styles;
    if (!sheet.looksInside()) {
        return;
    }
    for (Node *around = &node; around != nullptr; around = m_nodes.find(around->box->parent)) {
        if (around->hasChangedInside) {
            return;
        }
        markChangedInside(*around);
        if (sheet.looksAhead() && around->box->parent != nullptr) {
            for (const auto &sibling : around->box->parent->children) {
                if (Node *beside = m_nodes.find(sibling.get()); beside != nullptr) {
                    markChangedInside(*beside);
                }
            }
        }
    }
}

void Screen::markChangedInside(Node &node)
{
    if (!std::exchange(node.hasChangedInside, true)) {
        m_changedInside.push_back(&node);
    }
}

void Screen::restyleByAnswersInside()
{
    const std::vector<Node *> changed = std::exchange(m_changedInside, {});
    for (Node *node : changed) {
        node->hasChangedInside = false;
        if (!node->box->generatedBox.isEmpty()) {
            continue;
        }
        const QBitArray before = std::exchange(node->answersInside, m_theme->styles.answersInside(*node->element));
        const auto reach = m_theme->styles.reachOf(before, node->answersInside);
        if (reach == StyleSheet::Reach::Itself) {
            styleWithParts(*node);
            if (node->changedForChildren) {
                styleInside(*node->box);
            }
        } else if (reach) {
            needRestyle(*node, reach == StyleSheet::Reach::Beside);
        }
    }
}

std::optional<QSizeF> Screen::containerSizeFor(const Box &box, const ContainerQuery &query) const
{
    for (const Box *around = box.parent; around != nullptr; around = around->parent) {
        const Node *node = m_nodes.find(around);
        const ContainerType type = node != nullptr ? node->style->computed.containerType : ContainerType::Normal;
        const bool answers = type == ContainerType::Size || (type == ContainerType::InlineSize && !query.asksForHeight);
        if (answers && (query.name.isEmpty() || node->style->computed.containerNames.contains(query.name))) {
            return node->containerSize.isValid() ? std::optional(node->containerSize) : std::nullopt;
        }
    }
    return std::nullopt;
}

void Screen::restyleInContainers()
{
    // Each round settles the containers one level further in.
    constexpr int mostRounds = 8;
    for (int round = 0; round < mostRounds && m_theme->styles.hasContainerRules(); ++round) {
        std::vector<std::pair<Node *, bool>> changed;
        for (const auto &node : m_nodes) {
            if (node->style->computed.containerType == ContainerType::Normal) {
                continue;
            }
            const QSizeF size = innerSizeOf(*node->box);
            const QSizeF before = std::exchange(node->containerSize, size);
            if (before != size && m_theme->styles.changesBetween(before, size)) {
                changed.emplace_back(node.get(), !before.isValid());
            }
        }
        for (const auto &[node, isFirst] : changed) {
            m_isFirstLook = isFirst;
            styleInside(*node->box);
        }
        m_isFirstLook = false;
        if (!std::exchange(m_needsLayout, false)) {
            return;
        }
        layoutBox(*m_rootBox, size());
    }
}

void Screen::needRestyle(Node &node, bool reachesSiblings)
{
    Node *around = reachesSiblings ? m_nodes.find(node.box->parent) : nullptr;
    m_restyled.push_back(around != nullptr ? around : &node);
}

// Only what is inside these elements can look different, so the rest of the page is left alone.
void Screen::restyleChanged()
{
    const std::vector<Node *> changed = std::exchange(m_restyled, {});
    const std::unordered_set<const Node *> all(changed.begin(), changed.end());
    std::unordered_set<const Node *> done;
    for (Node *node : changed) {
        bool isInside = false;
        for (const Node *around = m_nodes.find(node->box->parent); around != nullptr && !isInside;
             around = m_nodes.find(around->box->parent)) {
            isInside = all.contains(around);
        }
        if (isInside || !done.insert(node).second) {
            continue;
        }
        addGeneratedBoxesInside(*node);
        styleNode(*node);
        styleInside(*node->box);
    }
}

void Screen::addGeneratedBoxesInside(Node &node)
{
    if (!node.box->generatedBox.isEmpty()) {
        return;
    }
    // Adding one changes the list that is gone through.
    std::vector<Node *> inside;
    inside.reserve(node.box->children.size());
    for (const auto &child : node.box->children) {
        inside.push_back(m_nodes.find(child.get()));
    }
    std::erase(inside, nullptr);
    addGeneratedBoxes(node);
    for (Node *child : inside) {
        addGeneratedBoxesInside(*child);
    }
}

void Screen::updateText(Box &paragraph, const QString &text)
{
    if (paragraph.fullText == text) {
        return;
    }
    paragraph.fullText = text;
    paragraph.text->setText(text);
    forgetLayout(paragraph);
    m_needsLayout = true;
    polish();
}

// The element is already in the list; this gives it its box and its item.
void Screen::insertChild(Node &node, std::size_t index)
{
    Element &element = *node.element->children.at(index);
    const std::size_t position = placeForBox(node, index);

    m_needsLayout = true;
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
QQuickItem *Screen::itemFor(const Node &parent)
{
    return parent.scrolledContent != nullptr ? parent.scrolledContent : parent.item;
}

// Later items lie above earlier ones, and Tab goes through them in this order.
void Screen::putInOrder(const Node &parent, const Node &added, std::size_t position)
{
    const std::vector<std::unique_ptr<Box>> &boxes = parent.box->children;
    const auto isBeside = [&added](const Node *other) {
        return other != nullptr && other->item->parentItem() == added.item->parentItem();
    };
    // In a long list the one before it is there as a rule, and most of those after it are not.
    if (const Node *earlier = position > 0 ? m_nodes.find(boxes.at(position - 1).get()) : nullptr; isBeside(earlier)) {
        added.item->stackAfter(earlier->item);
        return;
    }
    for (std::size_t i = position + 1; i < boxes.size(); ++i) {
        if (const Node *later = m_nodes.find(boxes.at(i).get()); isBeside(later)) {
            added.item->stackBefore(later->item);
            return;
        }
    }
}

// Only takes them out of their parent; dropRemoved() deletes everything that went at once. The indexes go up.
void Screen::removeChildren(Node &node, const std::vector<std::size_t> &indexes)
{
    if (indexes.empty()) {
        return;
    }
    m_needsLayout = true;
    forgetLayout(*node.box);
    auto &boxes = node.box->children;
    std::size_t place = indexes.front();
    for (auto &element : node.element->take(indexes)) {
        // The boxes are in the same order as their elements.
        place = placeOfBox(*node.box, *element, place);
        m_removed.push_back({.element = std::move(element), .contents = {}, .box = std::move(boxes.at(place))});
        ++place;
    }
    std::erase(boxes, nullptr);
    restyleAfterChangeInside(node);
}

void Screen::dropRemoved()
{
    const std::vector<Removed> removed = std::exchange(m_removed, {});
    std::unordered_set<const Box *> outermost;
    for (const Removed &part : removed) {
        // A text has no node of its own.
        if (part.element == nullptr || !part.element->isText()) {
            outermost.insert(part.box.get());
        }
    }
    if (outermost.empty()) {
        return;
    }
    std::unordered_set<const Node *> gone;
    std::vector<ElementItem *> items;
    for (const auto &node : m_nodes) {
        // Layers still list the boxes that go; they get new lists before the next frame.
        node->item->setPainted({}, false);
        if (node->scrolledContent != nullptr) {
            node->scrolledContent->setPainted({}, false);
            node->scroller->forgetElements();
        }
        const bool isOutermost = outermost.contains(node->box);
        if (!isOutermost && !gone.contains(m_nodes.find(node->box->parent))) {
            continue;
        }
        gone.insert(node.get());
        if (isOutermost) {
            items.push_back(node->item);
        }
        if (m_openSelect == node.get()) {
            closeList();
        }
        letGo(*node);
        delete std::exchange(node->layer, nullptr);
        if (node->scroller.get() == m_page) {
            m_page = nullptr;
        }
        node->scroller.reset();
    }
    const auto isGone = [&gone](const Node *node) { return gone.contains(node); };
    std::erase_if(m_newPictures, isGone);
    std::erase_if(m_restyled, isGone);
    std::erase_if(m_changedInside, isGone);
    std::erase_if(m_withAssets, isGone);
    m_ofAsset.removeIf([&gone](const auto &entry) { return gone.contains(entry.value()); });
    std::erase_if(m_moving, isGone);
    std::erase_if(m_scrolling, isGone);
    std::erase_if(m_underMouse, isGone);
    std::erase_if(m_hovered, isGone);
    std::erase_if(m_withEffects, isGone);
    // Each takes the items inside it along.
    qDeleteAll(items);
    m_nodes.remove(gone);
}

// Whatever its items still announce while they are deleted, nobody listens any more.
void Screen::letGo(const Node &node)
{
    node.item->disconnect(this);
    if (node.editor != nullptr) {
        node.editor->item().disconnect(this);
    }
}

ScreenTime Screen::now() const
{
    return m_clock.durationElapsed();
}

Units Screen::units() const
{
    return {.fontSize = rootFontSize, .rootFontSize = rootFontSize, .viewport = size(), .isDark = environment().isDark};
}

namespace {

// For debugging and tests.
QString nameOf(const Element &element, const QString &generatedBox)
{
    return QStringList{element.tag, element.classes.join(u'.'), generatedBox}.join(u'|');
}

} // namespace

Node &Screen::addNode(Element &element, Box &box, QQuickItem *parentItem)
{
    auto *item = new ElementItem(parentItem);
    item->setObjectName(nameOf(element, box.generatedBox));
    box.element = &element;
    Node &node = m_nodes.add(element, box, *item);
    connect(node.item, &ElementItem::underMouseChanged, this, [this, &node] {
        if (node.item->hasMouse()) {
            m_underMouse.insert(&node);
        } else {
            m_underMouse.erase(&node);
        }
        m_needsHover = true;
        polish();
    });
    if (box.generatedBox.isEmpty()) {
        connect(node.item, &ElementItem::statesChanged, this,
                [this, &node](States states) { onStatesChanged(node, states); });
        connect(node.item, &ElementItem::clicked, this, [this, &node] {
            if (const QString action = node.element->attributes.value(u"on-click"_s); !action.isEmpty()) {
                Q_EMIT actionRequested(action);
            }
        });
        addControl(node);
        applyAttributes(node);
        attachEmbedded(node);
    }
    styleNode(node);
    return node;
}

namespace {

QString valueOf(const Element &option)
{
    const QString text = option.children.empty() ? QString() : option.children.front()->text;
    return option.attributes.value(u"value"_s, text);
}

bool isControl(const Element &element)
{
    return element.tag == u"input" || element.tag == u"select" || element.tag == u"textarea";
}

bool hasControl(const Element &element)
{
    return std::ranges::any_of(element.children,
                               [](const auto &child) { return isControl(*child) || hasControl(*child); });
}

// Without a control it is a text like any other.
bool isLabel(const Element &element)
{
    return element.tag == u"label" && hasControl(element);
}

bool isOption(const Element &element)
{
    return element.tag == u"option" && element.parent != nullptr && element.parent->tag == u"options";
}

bool isRange(const Element &element)
{
    return element.tag == u"input" && element.attributes.value(u"type"_s) == u"range";
}

bool isTextArea(const Element &element)
{
    return element.tag == u"textarea";
}

// The options of a <select>.
const std::vector<std::unique_ptr<Element>> &optionsOf(const Element &select)
{
    return select.children.front()->children;
}

// What the screen writes into a box that a rule made: the text of ::before and ::after, or the placeholder of a field.
QString generatedTextOf(const Node &node)
{
    if (node.box->generatedBox == placeholderBox) {
        return node.element->attributes.value(u"placeholder"_s);
    }
    return node.box->style.content.value_or(QString());
}

} // namespace

void Screen::clickLabel(const Node &label)
{
    const auto control = std::ranges::find_if(m_nodes, [&label](const auto &node) {
        return isControl(*node->element) && node->box->generatedBox.isEmpty() && label.item->isAncestorOf(node->item);
    });
    if (control != m_nodes.end()) {
        (*control)->item->click();
    }
}

void Screen::addControl(Node &node)
{
    const Element &element = *node.element;
    const QString type = element.attributes.value(u"type"_s, u"text"_s);
    const bool isCheckbox = element.tag == u"input" && type == u"checkbox";
    const bool isSelect = element.tag == u"select";
    node.isOverlay = element.tag == u"options";
    node.box->anchor = node.isOverlay ? Box::Anchor::BorderBox : Box::Anchor::Positioned;
    if (node.isOverlay) {
        node.item->setParentItem(this);
    }
    if (isTextArea(element)) {
        addTextArea(node);
    } else if (isRange(element)) {
        addSlider(node);
    } else if (element.tag == u"input" && !isCheckbox) {
        addTextField(node, type == u"password");
    } else if (isCheckbox || isSelect || isOption(element)) {
        node.item->setInteractive(true, true);
        connect(node.item, &ElementItem::clicked, this, [this, &node, isCheckbox, isSelect] {
            if (isCheckbox) {
                edit(node, node.element->states.testFlag(State::Checked) ? QString() : u"true"_s);
            } else if (isSelect) {
                toggleList(node);
            } else {
                const Node &select = *m_nodes.find(node.box->parent->parent);
                closeList();
                edit(select, valueOf(*node.element));
            }
        });
    } else if (isLabel(element)) {
        connect(node.item, &ElementItem::clicked, this, [this, &node] { clickLabel(node); });
    }
}

void Screen::applyAttributes(Node &node)
{
    const Element &element = *node.element;
    node.item->setObjectName(nameOf(element, {}));
    const QString source = element.attributes.value(u"src"_s);
    if (const QString asset = element.attributes.value(u"asset"_s); asset.isEmpty()) {
        node.item->setImage(source, m_pictures.current().value(source));
    } else {
        const QImage picture = m_assets.value(asset);
        node.item->setImage({}, picture);
        node.item->setState(State::PlaceholderShown, picture.isNull());
        node.isOutdated = true;
        m_showsAgain = true;
    }
    node.item->setPictures(&m_pictures.current());

    if (isLabel(element)) {
        // The keyboard goes to the control inside.
        node.item->setInteractive(m_theme->styles.hasStateRules(element), true);
        node.item->setActiveFocusOnTab(false);
        node.item->setTakesFocus(false);
    } else if (!isControl(element) && !isOption(element)) {
        const bool isClickable = !element.attributes.value(u"on-click"_s).isEmpty();
        node.item->setInteractive(m_theme->styles.hasStateRules(element), isClickable);
    }
    const bool isDisabled = isTrue(element.attributes.value(u"disabled"_s));
    node.item->setEnabled(!isDisabled);
    node.element->states.setFlag(State::Disabled, isDisabled);
}

// Not before the page knows where everything is, so that a long list only asks for what is seen.
// Those in view first, and then as many again before and after each part that is in view, twice over.
void Screen::askForAssets()
{
    const auto isInView = [](const Node *node) { return !node->isCulled; };
    const auto ahead = 2 * std::ranges::count_if(m_withAssets, isInView);
    QStringList wanted;
    QStringList close;
    const auto want = [this](const Node &node, QStringList &list) {
        const QString asset = node.element->attributes.value(u"asset"_s);
        if (!m_assets.contains(asset)) {
            m_assets.insert(asset, {});
            list.append(asset);
        }
    };
    const auto lookAhead = [&](auto &&nodes) {
        std::ptrdiff_t left = 0;
        for (const Node *node : nodes) {
            if (isInView(node)) {
                left = ahead;
            } else if (left > 0) {
                --left;
                want(*node, close);
            }
        }
    };
    for (const Node *node : m_withAssets | std::views::filter(isInView)) {
        want(*node, wanted);
    }
    lookAhead(m_withAssets);
    lookAhead(std::views::reverse(m_withAssets));
    for (const QString &name : wanted + close) {
        Q_EMIT assetWanted(name);
    }
}

namespace {

// What is inside a box with a height of its own changes nothing around it, so nothing there is worked out again.
class KeptLayout
{
public:
    explicit KeptLayout(const Box &box)
    {
        if (box.style.height.isAuto) {
            return;
        }
        for (Box *around = box.parent; around != nullptr; around = around->parent) {
            m_around.emplace_back(around, around->remembered);
        }
    }
    ~KeptLayout()
    {
        for (const auto &[box, remembered] : m_around) {
            box->remembered = remembered;
        }
    }
    Q_DISABLE_COPY_MOVE(KeptLayout)

private:
    std::vector<std::pair<Box *, Box::Remembered>> m_around;
};

} // namespace

std::vector<Screen::ScrolledPlace> Screen::scrolledPlacesOf(const Box &box) const
{
    std::vector<ScrolledPlace> places;
    QPointF offset;
    for (const Box *around = &box; around != nullptr; around = around->parent) {
        if (const Node *node = m_nodes.find(around); node != nullptr && node->scroller != nullptr) {
            places.push_back({.scroller = node->scroller.get(), .offset = offset});
        }
        offset += around->rect.topLeft();
    }
    return places;
}

void Screen::fillLazyElements()
{
    // In heights of the page. What is this close is filled before it comes into view, a few in every frame.
    constexpr double close = 1.5;
    constexpr double far = 4;
    constexpr std::size_t mostAhead = 8;
    std::vector<Box *> filled;
    std::vector<std::pair<double, Box *>> ahead;
    std::vector<Box *> emptied;
    const Box *parent = nullptr;
    std::vector<ScrolledPlace> places;
    for (Box *box : m_lazy) {
        // They stand next to each other as a rule.
        if (box->parent != std::exchange(parent, box->parent)) {
            places = scrolledPlacesOf(*parent);
        }
        double distance = 0;
        for (const ScrolledPlace &place : places) {
            distance = std::max(distance, place.scroller->distanceOf(box->rect.translated(place.offset)));
        }
        if (!box->element->isUnfilled) {
            if (distance > far && canBeEmptied(*box)) {
                emptied.push_back(box);
            }
        } else if (distance <= 0) {
            filled.push_back(box);
        } else if (distance < close) {
            ahead.emplace_back(distance, box);
        }
    }
    m_fillsMore = ahead.size() > mostAhead;
    const auto count = static_cast<std::ptrdiff_t>(std::min(ahead.size(), mostAhead));
    std::ranges::partial_sort(ahead, ahead.begin() + count, {}, &std::pair<double, Box *>::first);
    for (const auto &[distance, box] : ahead | std::views::take(count)) {
        filled.push_back(box);
    }
    changeLazyElements(filled, emptied);
}

// Without a height of its own it would shrink, and everything after it would jump.
bool Screen::canBeEmptied(const Box &box) const
{
    const Node *node = m_nodes.find(&box);
    const QQuickItem *focused = window() != nullptr ? window()->activeFocusItem() : nullptr;
    return node != nullptr && !box.style.height.isAuto && node->item != focused
        && (focused == nullptr || !node->item->isAncestorOf(focused));
}

void Screen::changeLazyElements(const std::vector<Box *> &filled, const std::vector<Box *> &emptied)
{
    if (filled.empty() && emptied.empty()) {
        return;
    }
    // Nothing around these elements changes, so the page is not gone through again.
    const bool neededLayout = std::exchange(m_needsLayout, false);
    const bool showedAgain = m_showsAgain;
    for (Box *box : emptied) {
        emptyLazyElement(*box);
    }
    dropRemoved();
    bool movesOthers = false;
    std::vector<Node *> changed;
    for (Box *box : filled) {
        fillLazyElement(*box);
        // One whose height comes from what is inside moves everything after it.
        movesOthers = movesOthers || box->style.height.isAuto;
        const auto add = [this, &changed](const auto &addAll, const Box &of) -> void {
            changed.push_back(m_nodes.find(&of));
            for (const auto &child : of.children) {
                addAll(addAll, *child);
            }
        };
        add(add, *box);
    }
    // A text has no node of its own.
    std::erase(changed, nullptr);
    m_showsAgain = showedAgain;
    m_needsLayout = neededLayout || movesOthers;
    if (m_needsLayout) {
        polish();
    }
    placeParts();
    for (Node *node : changed) {
        showNode(*node);
    }
    collectAssets();
    cullLooks(m_nodes);
    showNewLooks(changed);
}

void Screen::fillLazyElement(Box &box)
{
    const KeptLayout kept(box);
    // The theme's element is the same one that the box already has.
    Element &element = *lazyElementOf(box);
    fillInLazy(element, m_model);
    m_siblingMatches.clear();
    const Node &parent = *m_nodes.find(box.parent);
    Node &node = addNode(element, box, itemFor(parent));
    addNodes(node);
    const auto place = std::ranges::find(parent.box->children, &box, [](const auto &child) { return child.get(); });
    putInOrder(parent, node, static_cast<std::size_t>(std::distance(parent.box->children.begin(), place)));
    if (m_theme->styles.looksInside()) {
        changedInside(node);
        polish();
    }
    // Which of the elements inside are the first and the last is only known now.
    styleInside(box);
    layoutInside(box);
}

// Its place stays, with a new box that knows nothing of what was there.
void Screen::emptyLazyElement(Box &box)
{
    const KeptLayout kept(box);
    Element &element = *lazyElementOf(box);
    const auto place = std::ranges::find(box.parent->children, &box, [](const auto &child) { return child.get(); });
    auto fresh = std::make_unique<Box>();
    fresh->element = &element;
    fresh->parent = box.parent;
    fresh->style = m_nodes.find(&box)->style->computed;
    fresh->rect = box.rect;
    fresh->remembered = box.remembered;
    m_removed.push_back({.element = nullptr,
                         .contents = std::exchange(element.children, {}),
                         .box = std::exchange(*place, std::move(fresh))});
    element.states = {};
    element.isUnfilled = true;
    m_siblingMatches.clear();
}

Element *Screen::lazyElementOf(const Box &box) const
{
    const auto &siblings = m_nodes.find(box.parent)->element->children;
    const auto found = std::ranges::find(siblings, box.element, [](const auto &element) { return element.get(); });
    return found->get();
}

// An element that has no item yet only needs its style for its place.
void Screen::styleUnfilled(Box &box)
{
    const SharedStyles::Pointer style = sharedStyleOf(box, {}, nullptr);
    if (!haveSameLayout(box.style, style->computed)) {
        m_needsLayout = true;
        forgetLayout(box);
    }
    box.style = style->computed;
}

std::optional<QRectF> Screen::placeOf(const QString &id) const
{
    const Box *found = boxOfId(id);
    if (found == nullptr) {
        return std::nullopt;
    }
    QRectF place({0, 0}, found->rect.size());
    for (const Box *box = found; box != nullptr; box = box->parent) {
        place.translate(box->rect.topLeft());
    }
    return place;
}

Box *Screen::boxOfId(const QString &id) const
{
    if (const Node *node = m_nodes.findId(id); node != nullptr) {
        return node->box;
    }
    const auto unfilled = std::ranges::find_if(m_lazy, [&id](const Box *box) { return box->element->id == id; });
    return unfilled != m_lazy.end() ? *unfilled : nullptr;
}

void Screen::setAsset(const QString &name, const QImage &picture)
{
    const auto known = m_assets.find(name);
    if (known == m_assets.end() || (known->isNull() && picture.isNull())) {
        return;
    }
    *known = picture;
    for (Node *node : m_ofAsset.values(name)) {
        node->item->setImage({}, picture);
        node->isOutdated = true;
        node->item->setState(State::PlaceholderShown, picture.isNull());
        m_newPictures.push_back(node);
    }
    polish();
}

void Screen::collectAssets()
{
    m_withAssets.clear();
    m_ofAsset.clear();
    m_lazy.clear();
    for (const auto &node : m_nodes) {
        for (const auto &child : node->box->children) {
            if (child->element != nullptr && child->element->attributes.contains(u"lazy"_s)
                && child->generatedBox.isEmpty()) {
                m_lazy.push_back(child.get());
            }
        }
        const QString asset
            = node->box->generatedBox.isEmpty() ? node->element->attributes.value(u"asset"_s) : QString();
        if (!asset.isEmpty()) {
            m_withAssets.push_back(node.get());
            m_ofAsset.insert(asset, node.get());
        }
    }
    m_assets.removeIf([this](const auto &asset) { return !m_ofAsset.contains(asset.key()); });
}

// What fields and areas have in common: the keyboard goes to the text, which shows the focus of the element around it.
void Screen::addEditor(Node &node, TextEditor &editor)
{
    node.editor = &editor;
    QQuickItem &item = editor.item();
    node.item->setInteractive(true, true);
    node.item->setActiveFocusOnTab(false);
    connect(node.item, &ElementItem::clicked, &item, [&item] { item.forceActiveFocus(Qt::MouseFocusReason); });
    connect(&item, &QQuickItem::activeFocusChanged, this,
            [&node](bool hasFocus) { node.item->setFocus(hasFocus, true); });
}

void Screen::addTextField(Node &node, bool isPassword)
{
    auto *field = new TextField(isPassword, node.item);
    addEditor(node, *field);
    connect(field, &TextField::textEdited, this, [this, &node] { edit(node, node.editor->content()); });
    connect(field, &TextField::textChanged, this,
            [&node] { node.item->setState(State::PlaceholderShown, node.editor->content().isEmpty()); });
    connect(field, &TextField::accepted, this, [this, &node] {
        if (const QString action = node.element->attributes.value(u"on-submit"_s); !action.isEmpty()) {
            Q_EMIT actionRequested(action);
        }
    });
}

void Screen::addTextArea(Node &node)
{
    auto *area = new TextArea(node.item);
    addEditor(node, *area);
    connect(area, &TextArea::textChanged, this, [this, &node] {
        node.item->setState(State::PlaceholderShown, node.editor->content().isEmpty());
        edit(node, node.editor->content());
    });
}

void Screen::addSlider(Node &node)
{
    node.item->setInteractive(true, true);
    node.item->setTracksPointer(true);
    connect(node.item, &ElementItem::pointerMoved, this, [this, &node](QPointF position) { slideTo(node, position); });
}

void Screen::addScroller(Node &node)
{
    node.scroller = std::make_unique<Scroller>(node);
    m_scrolling.push_back(&node);
    if (!node.isOverlay && m_page == nullptr && node.box->style.overflowY == Overflow::Scroll) {
        m_page = node.scroller.get();
        return;
    }
    connect(node.item, &ElementItem::scrolled, this, [this, &node](QPointF steps) {
        node.scroller->scrollBy(steps * wheelStep, now());
        requestFrame();
    });
}

void Screen::edit(const Node &node, const QString &value)
{
    const QString name = node.element->attributes.value(u"bind"_s);
    if (name.isEmpty()) {
        qCWarning(lcUi) << "a control without bind= cannot be changed";
        return;
    }
    if (m_model.texts.value(name) != value) {
        setValue(name, value);
        Q_EMIT valueEdited(name, value);
    }
}

void Screen::setValue(const QString &name, const QString &value)
{
    if (m_model.texts.contains(name) && m_model.texts.value(name) == value) {
        return;
    }
    m_model.texts.insert(name, value);
    m_needsRefresh = true;
    polish();
    for (const auto &node : m_nodes) {
        if (node->element->attributes.value(u"bind"_s) == name && node->box->generatedBox.isEmpty()) {
            showValue(*node);
        }
    }
}

void Screen::setModel(const Model &model)
{
    m_model = model;
    m_needsRefresh = true;
    polish();
}

void Screen::showValue(Node &node)
{
    const QString value = m_model.texts.value(node.element->attributes.value(u"bind"_s));
    if (node.editor != nullptr) {
        // Setting the same text again would move the cursor.
        if (node.editor->content() != value) {
            node.editor->setContent(value);
        }
    } else if (node.element->tag == u"select") {
        for (const auto &child : listOf(node)->box->children) {
            const Node *option = m_nodes.find(child.get());
            if (option != nullptr && child->generatedBox.isEmpty() && isOption(*option->element)) {
                option->item->setState(State::Checked, valueOf(*option->element) == value);
            }
        }
        showLabel(node);
    } else if (isRange(*node.element)) {
        // The thumb is placed with the other parts after the layout, which has nothing to do but notice that.
        m_needsLayout = true;
        polish();
    } else {
        node.item->setState(State::Checked, !value.isEmpty() && value != u"false");
    }
}

void Screen::updateControlSize(Node &node)
{
    if (!node.box->generatedBox.isEmpty()) {
        return;
    }
    const ComputedStyle &style = node.box->style;
    if (isTextArea(*node.element)) {
        node.box->controlSize = TextArea::preferredSize(style);
    } else if (node.editor != nullptr) {
        node.box->controlSize = TextField::preferredSize(style);
    } else if (node.element->tag == u"select") {
        // As wide as the widest option, so that it stays the same whatever is picked.
        const QFontMetricsF metrics(style.font);
        double widest = 0;
        for (const auto &option : optionsOf(*node.element)) {
            const QString text = option->children.empty() ? QString() : option->children.front()->text;
            widest = std::max(widest, metrics.horizontalAdvance(text));
        }
        node.box->controlSize = {std::ceil(widest), lineHeightOf(style)};
    }
}

void Screen::showLabel(Node &select)
{
    const QString value = m_model.texts.value(select.element->attributes.value(u"bind"_s));
    const auto &options = optionsOf(*select.element);
    const auto picked
        = std::ranges::find_if(options, [&value](const auto &option) { return valueOf(*option) == value; });
    const bool hasText = picked != options.end() && !(*picked)->children.empty();
    updateText(*select.box->children.front(), hasText ? (*picked)->children.front()->text : QString());
}

Node *Screen::listOf(const Node &select) const
{
    const auto list = std::ranges::find_if(select.box->children, [this](const auto &child) {
        const Node *node = m_nodes.find(child.get());
        return node != nullptr && node->isOverlay;
    });
    return list != select.box->children.end() ? m_nodes.find(list->get()) : nullptr;
}

Node *Screen::partOf(const Node &node, QStringView generatedBox) const
{
    const auto part
        = std::ranges::find(node.box->children, generatedBox, [](const auto &child) { return child->generatedBox; });
    return part != node.box->children.end() ? m_nodes.find(part->get()) : nullptr;
}

void Screen::toggleList(Node &select)
{
    const bool opens = m_openSelect != &select;
    closeList();
    if (!opens) {
        return;
    }
    m_openSelect = &select;
    // The list takes the room above or below the element, whichever has more.
    const QRectF anchor = select.item->mapRectToItem(this, QRectF({0, 0}, select.item->size()));
    const Node &list = *listOf(select);
    list.box->heightLimit = std::max(anchor.top(), height() - anchor.bottom());
    forgetLayout(*list.box);
    m_needsLayout = true;
    m_showsPicked = true;
    select.item->setState(State::Open, true);
    if (m_catcher == nullptr) {
        m_catcher = new ClickCatcher(this);
        connect(m_catcher, &ClickCatcher::clicked, this, &Screen::closeList);
        constexpr double belowTheList = 999;
        m_catcher->setZ(belowTheList);
    }
    m_catcher->setSize(size());
    m_catcher->setVisible(true);
}

void Screen::closeList()
{
    if (Node *select = std::exchange(m_openSelect, nullptr)) {
        select->item->setState(State::Open, false);
        m_catcher->setVisible(false);
    }
}

void Screen::pickOption(const Node &select, qsizetype index)
{
    const auto &options = optionsOf(*select.element);
    if (index >= 0 && std::cmp_less(index, options.size())) {
        edit(select, valueOf(*options.at(static_cast<std::size_t>(index))));
        revealPicked(select, false);
    }
}

bool Screen::pickByKey(const Node &select, int key)
{
    const QString value = m_model.texts.value(select.element->attributes.value(u"bind"_s));
    const auto &options = optionsOf(*select.element);
    const auto picked
        = std::ranges::find_if(options, [&value](const auto &option) { return valueOf(*option) == value; });
    const auto current = picked != options.end() ? std::distance(options.begin(), picked) : -1;
    // A page of the list that is open, and a single option for a list that is not.
    const Box &list = *listOf(select)->box;
    const double optionHeight = list.children.empty() ? 0 : list.children.front()->rect.height();
    const qsizetype page
        = optionHeight > 0 ? std::max<qsizetype>(1, static_cast<qsizetype>(list.rect.height() / optionHeight)) : 1;
    switch (key) {
    case Qt::Key_Up:
        pickOption(select, current < 0 ? 0 : current - 1);
        break;
    case Qt::Key_Down:
        pickOption(select, current + 1);
        break;
    case Qt::Key_PageUp:
        pickOption(select, std::max<qsizetype>(0, current - page));
        break;
    case Qt::Key_PageDown:
        pickOption(select, std::min<qsizetype>(static_cast<qsizetype>(options.size()) - 1, current + page));
        break;
    case Qt::Key_Home:
        pickOption(select, 0);
        break;
    case Qt::Key_End:
        pickOption(select, static_cast<qsizetype>(options.size()) - 1);
        break;
    default:
        return false;
    }
    return true;
}

void Screen::revealPicked(const Node &select, bool atOnce)
{
    Node *list = listOf(select);
    if (list == nullptr || list->scroller == nullptr || &select != m_openSelect) {
        return;
    }
    const auto picked = std::ranges::find_if(list->box->children, [this](const auto &child) {
        const Node *option = m_nodes.find(child.get());
        return option != nullptr && option->element->states.testFlag(State::Checked);
    });
    if (picked == list->box->children.end()) {
        return;
    }
    const QRectF place = (*picked)->rect;
    if (atOnce) {
        list->scroller->jumpTo({0, place.center().y() - (list->box->rect.height() / 2)});
    } else {
        list->scroller->reveal(place, now());
        requestFrame();
    }
}

// Below its element, or above it where there is no room.
void Screen::placeOverlays()
{
    for (const auto &node : m_nodes) {
        if (!node->isOverlay || !node->item->isVisible()) {
            continue;
        }
        const ElementItem &select = *m_nodes.find(node->box->parent)->item;
        const QRectF anchor = select.mapRectToItem(this, QRectF({0, 0}, select.size()));
        const double listHeight = node->item->height();
        const bool fitsBelow = anchor.bottom() + listHeight <= height();
        const double left = std::max(0.0, std::min(anchor.left(), width() - node->item->width()));
        const double top = fitsBelow ? anchor.bottom() : std::max(0.0, anchor.top() - listHeight);
        node->item->setPosition({left, top});
    }
}

void Screen::placeParts()
{
    for (const Node *node : m_scrolling) {
        node->scroller->sizeThumbs();
    }
    for (const auto &node : m_nodes) {
        const Box &box = *node->box;
        if (box.generatedBox == thumbBox) {
            const Node &slider = *m_nodes.find(box.parent);
            const RangeValues values = RangeValues::of(*slider.element);
            const double value = values.valueOf(m_model.texts.value(slider.element->attributes.value(u"bind"_s)));
            const QSizeF track = slider.box->rect.size();
            node->box->rect.moveTopLeft({(track.width() - box.rect.width()) * values.fractionOf(value),
                                         (track.height() - box.rect.height()) / 2});
        } else if (box.generatedBox == placeholderBox && !isTextArea(*node->element)) {
            // A field's text is in the middle of the field.
            const QRectF area = contentAreaOf(*box.parent);
            node->box->rect.moveTop(area.center().y() - (box.rect.height() / 2));
        }
    }
}

void Screen::slideTo(Node &slider, QPointF position)
{
    // Pressing the thumb gave the focus to the thumb.
    if (!slider.item->hasActiveFocus()) {
        slider.item->forceActiveFocus(Qt::MouseFocusReason);
    }
    const Node *thumb = partOf(slider, thumbBox);
    const double thumbWidth = thumb != nullptr ? thumb->box->rect.width() : 0;
    const double usable = slider.item->width() - thumbWidth;
    if (usable <= 0) {
        return;
    }
    // The middle of the thumb follows the mouse.
    const double fraction = (slider.item->mapFromScene(position).x() - (thumbWidth / 2)) / usable;
    const RangeValues values = RangeValues::of(*slider.element);
    edit(slider, values.textOf(values.atFraction(fraction)));
}

bool Screen::slideByKey(const Node &slider, int key)
{
    constexpr double page = 10;
    const RangeValues values = RangeValues::of(*slider.element);
    const double value = values.valueOf(m_model.texts.value(slider.element->attributes.value(u"bind"_s)));
    const double pageStep = std::max(values.step, (values.maximum - values.minimum) / page);
    double wanted = value;
    switch (key) {
    case Qt::Key_Left:
    case Qt::Key_Down:
        wanted -= values.step;
        break;
    case Qt::Key_Right:
    case Qt::Key_Up:
        wanted += values.step;
        break;
    case Qt::Key_PageDown:
        wanted -= pageStep;
        break;
    case Qt::Key_PageUp:
        wanted += pageStep;
        break;
    case Qt::Key_Home:
        wanted = values.minimum;
        break;
    case Qt::Key_End:
        wanted = values.maximum;
        break;
    default:
        return false;
    }
    edit(slider, values.textOf(values.snapped(wanted)));
    return true;
}

// Whatever scrolls around the item, and nothing for an item that is not in an area that scrolls.
Scroller *Screen::scrollerAround(const ElementItem &item) const
{
    const auto area = std::ranges::find_if(m_nodes, [&item](const auto &node) {
        return node->scroller != nullptr && node->scroller->content()->isAncestorOf(&item);
    });
    return area != m_nodes.end() ? (*area)->scroller.get() : nullptr;
}

void Screen::scrollTo(const ElementItem &item)
{
    Scroller *scroller = scrollerAround(item);
    if (scroller == nullptr) {
        return;
    }
    const QRectF place = item.mapRectToItem(scroller->content(), QRectF({0, 0}, item.size()));
    scroller->reveal(place, now());
    requestFrame();
}

void Screen::change(std::optional<QString> &wish, const QString &id)
{
    wish = id;
    polish();
}

void Screen::fulfilWishes()
{
    if (const auto id = std::exchange(m_focused, std::nullopt)) {
        const Node *node = m_nodes.findId(*id);
        QQuickItem *control = node == nullptr || node->editor == nullptr ? this : &node->editor->item();
        control->forceActiveFocus(Qt::OtherFocusReason);
    }
    if (const auto id = std::exchange(m_revealed, std::nullopt)) {
        // It can be far from the view, without an item.
        if (Box *box = boxOfId(*id); box != nullptr && box->element->isUnfilled) {
            changeLazyElements({box}, {});
        }
        if (const ElementItem *wanted = item(*id)) {
            scrollTo(*wanted);
        }
    }
}

QString Screen::focusedId() const
{
    const auto focused
        = std::ranges::find_if(m_nodes, [](const auto &node) { return node->element->states.testFlag(State::Focus); });
    return focused == m_nodes.end() ? QString() : (*focused)->element->id;
}

void Screen::updatePlaceholder(Node &field)
{
    Node *part = partOf(field, placeholderBox);
    if (part == nullptr) {
        return;
    }
    const auto &paragraphs = part->box->children;
    if ((paragraphs.empty() ? QString() : paragraphs.front()->fullText) == generatedTextOf(*part)) {
        return;
    }
    updateText(*part);
    forgetLayout(*part->box);
    m_needsLayout = true;
    polish();
}

void Screen::addGeneratedBoxes(Node &node)
{
    for (const QStringView name : {beforeBox, afterBox, placeholderBox, thumbBox, scrollbarBox, scrollbarThumbBox,
                                   scrollbarXBox, scrollbarXThumbBox}) {
        addGeneratedBox(node, name);
    }
}

void Screen::addGeneratedBox(Node &node, QStringView name)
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
    if (isThere || !canHave || !m_theme->styles.hasGeneratedBox(*node.element, name)) {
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
        // The thumb sticks out of the track, so it takes the mouse for the slider.
        takePointer(added);
        connect(added.item, &ElementItem::pointerMoved, this,
                [this, &node](QPointF position) { slideTo(node, position); });
    } else if (isScrollbar) {
        addScrollbar(node, added);
    }
    if (isFirst && node.item->childItems().constFirst() != added.item) {
        added.item->stackBefore(node.item->childItems().constFirst());
    }
}

// For a generated box that the mouse can move.
void Screen::takePointer(Node &part)
{
    part.item->setInteractive(true, true);
    part.item->setActiveFocusOnTab(false);
    part.item->setTracksPointer(true);
    connect(part.item, &ElementItem::statesChanged, this, [this, &part](States states) {
        part.generatedStates = states;
        styleNode(part);
        if (m_needsLayout) {
            polish();
        }
        requestFrame();
    });
}

// The track or the thumb of what scrolls.
void Screen::addScrollbar(Node &node, Node &part)
{
    const QString &name = part.box->generatedBox;
    const bool isDown = name == scrollbarBox || name == scrollbarThumbBox;
    ScrollAxis &axis = node.scroller->axis(isDown ? Qt::Vertical : Qt::Horizontal);
    if (name == scrollbarBox || name == scrollbarXBox) {
        axis.setTrack(part);
    } else {
        axis.setThumb(part);
    }
    takePointer(part);
    // Whoever writes keeps the keyboard.
    part.item->setTakesFocus(false);
    connect(part.item, &ElementItem::pointerPressed, this, [this, &node, &axis](QPointF position) {
        axis.grab(node.item->mapFromScene(position), now());
        requestFrame();
    });
    connect(part.item, &ElementItem::pointerMoved, this, [this, &node, &axis](QPointF position) {
        axis.dragTo(node.item->mapFromScene(position), now());
        requestFrame();
    });
}

void Screen::addNodes(Node &node)
{
    const Element &element = *node.element;
    Box &box = *node.box;
    if (box.style.scrolls()) {
        addScroller(node);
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
        showValue(node);
    }
    if (node.editor != nullptr) {
        node.item->setState(State::PlaceholderShown, node.editor->content().isEmpty());
    }
}

SharedStyles::Pointer Screen::sharedStyleOf(const Box &box, States generatedStates, const SharedStyle *before)
{
    const Node *parent = m_nodes.find(box.parent);
    const StyleSheet &sheet = m_theme->styles;
    const bool isGenerated = !box.generatedBox.isEmpty();
    SharedStyles::Key key{.rules = sheet.matchingRules(
                              *box.element, environment(), box.generatedBox, generatedStates,
                              [this, &box](const ContainerQuery &query) { return containerSizeFor(box, query); },
                              &m_siblingMatches),
                          .ownStyle = {},
                          .inheritedId = parent != nullptr ? parent->style->inheritedId : 0,
                          .isGenerated = isGenerated};
    if (!isGenerated) {
        key.ownStyle = box.element->attributes.value(u"style"_s);
    }
    if (SharedStyles::Pointer known = m_sharedStyles.find(key)) {
        return known;
    }

    auto style = std::make_shared<SharedStyle>();
    style->declarations = sheet.declarationsOf(
        key.rules,
        key.ownStyle.isEmpty() ? DeclarationBlock() : parseDeclarations(key.ownStyle).value_or(DeclarationBlock()));
    const ComputedStyle &parentStyle = parent != nullptr ? parent->motion.target() : m_initialStyle;
    style->computed = computeStyle(style->declarations, parentStyle, units(), m_problems);
    const bool needsContent = box.generatedBox == beforeBox || box.generatedBox == afterBox;
    if (needsContent && !style->computed.content) {
        style->computed.display = Display::None;
    } else if (needsContent && !style->declarations.contains(u"display"_s)) {
        style->computed.display = Display::Inline;
        style->computed.standsInLine = true;
    }
    if (before != nullptr && passOnTheSame(style->computed, before->computed)) {
        style->inheritedId = before->inheritedId;
    } else if (parent != nullptr && passOnTheSame(style->computed, parentStyle)) {
        style->inheritedId = parent->style->inheritedId;
    } else {
        style->inheritedId = m_sharedStyles.nextId();
    }
    if (!m_problems.isEmpty()) {
        qCWarning(lcUi).noquote() << "cannot use" << m_problems.join(u", "_s) << "of" << box.element->tag
                                  << box.element->classes.join(u' ');
        m_problems.clear();
    }
    // The parent's number does not say what such a style takes from it, so it is not shared.
    if (style->computed.takesFromParent) {
        m_hasTakenFromParent = true;
    } else {
        m_sharedStyles.insert(key, style);
    }
    return style;
}

void Screen::styleNode(Node &node)
{
    SharedStyles::Pointer style = sharedStyleOf(*node.box, node.generatedStates, node.style.get());
    if (style == node.style) {
        return;
    }
    const ComputedStyle &before = node.motion.target();
    const ComputedStyle &after = style->computed;
    const bool isNew = node.style == nullptr;
    const bool changesLayout = isNew || !haveSameLayout(before, after);
    const bool changesLetters = isNew || !haveSameLetters(before, after);
    node.changedForChildren = isNew || m_hasTakenFromParent || !passOnTheSame(before, after);

    if (m_isFirstLook) {
        node.motion = Motion();
    }
    node.motion.setTarget(after, now());
    node.style = std::move(style);
    startAnimations(node);
    // The first layout shows a new one anyway.
    if (!isNew || node.motion.isRunning()) {
        startMoving(node);
    }
    node.isOutdated = true;
    node.box->style = node.motion.styleAt(now());
    if (changesLayout) {
        m_needsLayout = true;
        if (changesLetters) {
            updateText(node);
        }
        forgetLayout(*node.box);
    }
}

// Text is only shaped again when it has to be, because that is what takes long.
void Screen::updateText(Node &node)
{
    const ComputedStyle &style = node.box->style;
    updateControlSize(node);
    if (!node.box->generatedBox.isEmpty()) {
        // An empty text would still take up a line.
        node.box->children.clear();
        if (const QString text = generatedTextOf(node); !text.isEmpty()) {
            node.box->append(makeTextBox(text, style));
        }
        return;
    }
    const QTextOption option = textOption(style);
    for (const auto &child : node.box->children) {
        if (child->text) {
            // What white-space keeps of the text can have changed.
            if (child->element != nullptr) {
                const QString text = shownText(*child->element, style);
                if (child->fullText != text) {
                    child->fullText = text;
                    child->text->setText(text);
                }
            }
            child->remembered = {};
            if (child->text->font() != style.font) {
                child->text->setFont(style.font);
            }
            child->text->setTextOption(option);
        }
    }
}

void Screen::startMoving(Node &node)
{
    if (!std::exchange(node.isMoving, true)) {
        m_moving.push_back(&node);
    }
}

void Screen::startAnimations(Node &node)
{
    const QList<Animation> animations = node.motion.target().animations;
    for (const Animation &animation : animations) {
        if (!node.motion.hasAnimation(animation.name)) {
            node.motion.addAnimation(animation, keyframesOf(node, animation.name), now());
        }
    }
}

// For a new size of the window.
void Screen::updateKeyframes(Node &node)
{
    const QList<Animation> animations = node.motion.target().animations;
    for (const Animation &animation : animations) {
        if (node.motion.dependsOnViewport(animation.name)) {
            node.motion.setKeyframes(animation.name, keyframesOf(node, animation.name));
            startMoving(node);
        }
    }
}

QList<StyledKeyframe> Screen::keyframesOf(const Node &node, const QString &animation)
{
    QList<StyledKeyframe> keyframes;
    const auto frames = m_theme->styles.keyframes(animation);
    for (const Keyframe &keyframe : frames) {
        Declarations combined = node.style->declarations;
        combined.insert(keyframe.declarations);
        keyframes.append({.position = keyframe.position,
                          .properties = keyframe.declarations.keys(),
                          .style = computeStyle(combined, node.motion.target(), units(), m_problems)});
        if (keyframe.declarations.contains(u"animation-timing-function"_s)) {
            const ComputedStyle &style = keyframes.constLast().style;
            if (const auto own = std::ranges::find(style.animations, animation, &Animation::name);
                own != style.animations.end()) {
                keyframes.last().timing = own->timing;
            }
        }
    }
    return keyframes;
}

// The element and the boxes that rules and controls added to it.
void Screen::styleWithParts(Node &node)
{
    node.changedForChildren = false;
    styleNode(node);
    for (const auto &child : node.box->children) {
        if (!child->generatedBox.isEmpty()) {
            styleNode(*m_nodes.find(child.get()));
        }
    }
}

void Screen::onStatesChanged(Node &node, States states)
{
    const States before = std::exchange(node.element->states, states | (node.element->states & State::Disabled));
    m_siblingMatches.clear();
    const bool hasFocusChanged = states.testFlag(State::Focus) != before.testFlag(State::Focus);
    if (states.testFlag(State::Focus) && !before.testFlag(State::Focus)) {
        scrollTo(*node.item);
    }
    styleWithParts(node);
    if (m_theme->styles.looksInside()) {
        changedInside(node);
        polish();
    }
    if (node.box->parent != nullptr && m_theme->styles.hasStateRulesForSiblings(*node.element)) {
        styleInside(*node.box->parent);
    } else if (node.changedForChildren || m_theme->styles.hasStateRulesForOthers(*node.element)) {
        styleInside(*node.box);
    }
    if (m_needsLayout) {
        polish();
    }
    requestFrame();
    if (hasFocusChanged) {
        showFocusWithin(node, states.testFlag(State::Focus));
    }
}

// The element and everything around it contains the focus.
void Screen::showFocusWithin(const Node &node, bool hasFocus)
{
    for (const Box *box = node.box; box != nullptr; box = box->parent) {
        if (Node *around = m_nodes.find(box); around != nullptr) {
            around->item->setState(State::FocusWithin, hasFocus);
        }
    }
}

void Screen::styleInside(const Box &box)
{
    for (const auto &child : box.children) {
        if (Node *node = m_nodes.find(child.get()); node != nullptr) {
            styleNode(*node);
        } else if (child->element != nullptr && child->element->isUnfilled) {
            styleUnfilled(*child);
        }
        styleInside(*child);
    }
}

void Screen::geometryChange(const QRectF &newGeometry, const QRectF &oldGeometry)
{
    QQuickItem::geometryChange(newGeometry, oldGeometry);
    if (newGeometry.size() != oldGeometry.size()) {
        m_needsLayout = true;
        closeList();
        polish();
    }
}

void Screen::followFrames(QQuickWindow *window)
{
    disconnect(m_frames);
    if (window != nullptr) {
        m_frames = connect(window, &QQuickWindow::afterAnimating, this, &Screen::advance);
    }
}

// Qt calls this once before a frame, however often something asked for it.
void Screen::updatePolish()
{
    if (size().isEmpty()) {
        return;
    }
    const bool heldFocus = holdsFocus();
    if (m_nodes.isEmpty()) {
        build();
        for (const auto &node : m_nodes) {
            node->answersInside = m_theme->styles.answersInside(*node->element);
        }
    } else if (std::exchange(m_needsRefresh, false)) {
        refresh();
    }
    if (std::exchange(m_needsHover, false)) {
        updateHover();
    }
    restyleByAnswersInside();
    restyleChanged();
    if (!m_styled.viewport.isEmpty() && m_styled != environment()) {
        restyle();
    }
    m_styled = environment();
    if (m_needsLayout && !m_nodes.isEmpty()) {
        m_needsLayout = false;
        layoutBox(*m_rootBox, size());
        restyleInContainers();
        m_showsAgain = true;
    }
    const std::vector<Node *> newPictures = std::exchange(m_newPictures, {});
    if (std::exchange(m_showsAgain, false)) {
        showNodes();
        fillLazyElements();
        askForAssets();
    } else if (!newPictures.empty()) {
        for (Node *node : newPictures) {
            showNode(*node);
        }
        showNewLooks(newPictures);
    }
    // Without this, no key would arrive any more after the focused element went or was hidden.
    if (heldFocus && !holdsFocus()) {
        forceActiveFocus(Qt::OtherFocusReason);
    }
    fulfilWishes();
    if (movesInView()) {
        requestFrame();
    }
}

// Something can have come into view that waited while it was out of view.
bool Screen::movesInView() const
{
    return std::ranges::any_of(m_moving, [](const Node *node) { return !node->isCulled; });
}

// Only the innermost item knows that the mouse is on it, and everything around it is hovered as well. Done once the
// mouse has both left the one and come to the other, so nothing blinks in between.
void Screen::updateHover()
{
    std::unordered_set<const Node *> hovered;
    for (const Node *node : m_underMouse) {
        for (const Box *box = node->box; box != nullptr; box = box->parent) {
            if (const Node *around = m_nodes.find(box); around != nullptr && around->item->reactsToState()) {
                hovered.insert(around);
            }
        }
    }
    const std::vector<const Node *> before = std::exchange(m_hovered, {hovered.begin(), hovered.end()});
    for (const Node *node : before) {
        node->item->setState(State::Hover, hovered.contains(node));
    }
    for (const Node *node : std::as_const(m_hovered)) {
        node->item->setState(State::Hover, true);
    }
}

bool Screen::holdsFocus() const
{
    const QQuickItem *focused = window() != nullptr ? window()->activeFocusItem() : nullptr;
    return focused != nullptr && (focused == this || isAncestorOf(focused));
}

// For a new size of the window. Most elements do not care about it.
void Screen::restyle()
{
    m_sharedStyles.forgetViewport();
    const bool changesRules = m_theme->styles.changesBetween(m_styled, environment());
    QSet<quint64> inheritedIds{0};
    // Parents come first, so what an element inherits is up to date when its turn comes.
    for (const auto &node : m_nodes) {
        const Node *parent = m_nodes.find(node->box->parent);
        const bool inheritsNewValues = parent != nullptr && parent->changedForChildren;
        node->changedForChildren = false;
        if (changesRules || inheritsNewValues || node->style->computed.dependsOnViewport) {
            styleNode(*node);
        }
        updateKeyframes(*node);
        inheritedIds.insert(node->style->inheritedId);
    }
    for (Box *box : m_lazy) {
        if (box->element->isUnfilled) {
            styleUnfilled(*box);
        }
    }
    m_sharedStyles.keepOnly(inheritedIds);
}

void Screen::showNodes()
{
    placeParts();
    for (const auto &node : m_nodes) {
        // What is inside can reach out of it now, or not any more.
        node->item->setClip(node->box->cutsOff);
        if (node->isOutdated || node->shownRect != node->box->rect || node->hasNewText()) {
            showNode(*node);
        }
    }
    std::vector<const Node *> pinned;
    for (const auto &node : m_nodes) {
        const Position position = node->box->style.position;
        if (position == Position::Sticky || position == Position::Fixed) {
            pinned.push_back(node.get());
        }
    }
    for (const Node *node : m_scrolling) {
        node->scroller->followLayout(m_nodes, pinned);
        if (node->scroller.get() != m_page) {
            node->item->setTakesScrolling(node->scroller->directions());
        }
    }
    placeOverlays();
    if (std::exchange(m_showsPicked, false) && m_openSelect != nullptr) {
        revealPicked(*m_openSelect, true);
    }
    m_withEffects = findEffects(m_nodes);
    cullAll(m_nodes);
    showEffects(m_nodes, m_withEffects);
    updateLayers(m_nodes);
}

void Screen::showNewLooks(const std::vector<Node *> &changed)
{
    const bool changesEffects = std::ranges::any_of(changed, [](const Node *node) {
        return EffectLayer::isNeededFor(*node->box) != node->hasEffects || node->editor != nullptr;
    });
    if (changesEffects) {
        m_withEffects = findEffects(m_nodes);
    }
    bool paintsMore = false;
    for (Node *node : changed) {
        paintsMore = measurePaintedAgain(m_nodes, *node) || paintsMore;
    }
    if (paintsMore || changesEffects) {
        cullLooks(m_nodes);
    }
    showEffects(m_nodes, m_withEffects);
    updateLayers(m_nodes);
}

void Screen::showNode(Node &node)
{
    node.item->show(*node.box, node.box->rect.topLeft());
    if (node.isScrollbar()) {
        // Only while there is something to scroll.
        m_nodes.find(node.box->parent)->scroller->place();
    }
    if (node.editor != nullptr) {
        node.editor->show(*node.box, node.isCaptured || node.item->isDistorted());
    }
    if (node.embedded != nullptr) {
        const QRectF area = contentAreaOf(*node.box);
        if (auto *styled = qobject_cast<EmbeddedItem *>(node.embedded.get())) {
            styled->followStyle(node.box->style);
        }
        node.embedded->setPosition(area.topLeft());
        node.embedded->setSize(area.size());
    }
    node.isOutdated = false;
    // Never the same twice, because a new element can get the address of one that is gone.
    node.revision = ++m_lastRevision;
    node.shownRect = node.box->rect;
    node.shownText = textStampOf(*node.box);
}

void Screen::scrollBy(QPointF distance)
{
    if (m_page != nullptr) {
        m_page->scrollBy(distance, now());
        requestFrame();
    }
}

void Screen::requestFrame()
{
    if (window() != nullptr) {
        window()->update();
    }
}

// Runs before every frame, and asks for another one only while something moves.
void Screen::advance()
{
    const ScreenTime time = now();
    bool hasScrolled = false;
    bool isMoving = false;
    const std::vector<Node *> changed = std::exchange(m_moving, {});
    std::vector<Node *> shown;
    for (Node *node : changed) {
        // What nobody sees can wait, unless it moves other elements or comes into view by itself.
        const bool canWait = node->isCulled && !node->isOutdated && node->motion.staysInPlace();
        if (canWait) {
            m_moving.push_back(node);
            continue;
        }
        advanceNode(*node, time);
        shown.push_back(node);
        if (node->isMoving) {
            isMoving = true;
            m_moving.push_back(node);
        }
    }
    for (const Node *node : m_scrolling) {
        if (node->scroller->isMoving()) {
            hasScrolled = true;
            isMoving = node->scroller->advance(time) || isMoving;
        }
    }
    if (m_page != nullptr && !hasScrolled && !shown.empty()) {
        m_page->place();
    }

    if (m_needsLayout) {
        // The new layout shows everything itself.
        polish();
    } else {
        if (!shown.empty()) {
            placeOverlays();
            showNewLooks(shown);
        }
        const bool showsOthers = cullScrolled();
        if (hasScrolled && (showsOthers || shown.empty())) {
            showEffects(m_nodes, m_withEffects);
        }
        if (showsOthers) {
            updateLayers(m_nodes);
            m_fillsMore = true;
        }
        if (m_fillsMore) {
            fillLazyElements();
            askForAssets();
        }
    }
    if (isMoving || m_fillsMore || movesInView()) {
        requestFrame();
    }
    m_pictures.follow();
}

// Where something scrolled far enough, other elements are drawn from now on. Returns whether that is so anywhere.
bool Screen::cullScrolled()
{
    bool isAny = false;
    for (Node *node : m_scrolling) {
        if (!node->isCulled && node->scroller->needsCulling()) {
            cullInside(m_nodes, *node);
            isAny = true;
        }
    }
    return isAny;
}

void Screen::advanceNode(Node &node, ScreenTime time)
{
    const bool movesBoxes = node.motion.changesLayout();
    node.isMoving = node.motion.removeEnded(time);
    node.box->style = node.motion.styleAt(time);
    node.isOutdated = true;
    if (movesBoxes) {
        m_needsLayout = true;
        updateText(node);
        forgetLayout(*node.box);
    } else if (!m_needsLayout) {
        showNode(node);
    }
}

void Screen::wheelEvent(QWheelEvent *event)
{
    scrollBy(scrollStepsOf(*event) * wheelStep);
}

void Screen::keyPressEvent(QKeyEvent *event)
{
    const double farthest = m_page != nullptr ? m_page->down().farthest() : 0;
    const auto focused = std::ranges::find_if(m_nodes, [](const auto &node) {
        const Element &element = *node->element;
        return (element.tag == u"select" || isRange(element)) && element.states.testFlag(State::Focus);
    });
    if (focused != m_nodes.end()) {
        const bool isSlider = isRange(*(*focused)->element);
        if (isSlider ? slideByKey(**focused, event->key()) : pickByKey(**focused, event->key())) {
            return;
        }
    }
    if (m_openSelect != nullptr && event->key() == Qt::Key_Escape) {
        closeList();
        return;
    }
    event->ignore();
    Q_EMIT keyPressed(event);
    if (event->isAccepted()) {
        return;
    }
    event->accept();
    switch (event->key()) {
    case Qt::Key_Down:
        scrollBy(arrowStep);
        break;
    case Qt::Key_Up:
        scrollBy(-arrowStep);
        break;
    case Qt::Key_PageDown:
    case Qt::Key_Space:
        scrollBy(height() - arrowStep);
        break;
    case Qt::Key_PageUp:
        scrollBy(arrowStep - height());
        break;
    case Qt::Key_Home:
        scrollBy(-farthest);
        break;
    case Qt::Key_End:
        scrollBy(farthest);
        break;
    default:
        event->ignore();
    }
}

void Screen::embed(const QString &id, QQuickItem &item)
{
    m_embedded.insert(id, &item);
    if (Node *node = m_nodes.findId(id)) {
        attachEmbedded(*node);
        m_showsAgain = true;
        polish();
    }
}

void Screen::attachEmbedded(Node &node)
{
    if (QQuickItem *item = m_embedded.value(node.element->id)) {
        node.embedded = item;
        node.isOutdated = true;
        item->setParentItem(node.item);
    }
}

ElementItem *Screen::item(const QString &id) const
{
    const Node *node = m_nodes.findId(id);
    return node != nullptr ? node->item : nullptr;
}

} // namespace ao::ui

#include "moc_screen.cpp"
