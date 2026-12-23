#include "ui/screen.h"

#include "ui/condition.h"
#include "ui/controls.h"
#include "ui/effectlayer.h"
#include "ui/layers.h"

#include <QFontMetricsF>
#include <QKeyEvent>
#include <QLoggingCategory>
#include <QQuickWindow>
#include <QTextOption>
#include <QWheelEvent>

#include <algorithm>
#include <cmath>
#include <utility>

namespace ao::ui {

using namespace Qt::StringLiterals;

namespace {

Q_STATIC_LOGGING_CATEGORY(lcUi, "ao.ui", QtInfoMsg)

constexpr int rootFontSize = 16;
constexpr double wheelStep = 100;
constexpr double arrowStep = 60;

QTextOption textOption(const ComputedStyle &style)
{
    QTextOption option(style.textAlignment);
    option.setWrapMode(style.wrapsText ? QTextOption::WrapAtWordBoundaryOrAnywhere : QTextOption::NoWrap);
    return option;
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
    : QQuickItem(parent), m_theme(std::move(theme)), m_rootBox(std::make_unique<Box>()), m_name(std::move(name)),
      m_model(std::move(model))
{
    m_clock.start();
    // The parent can already have a window, and then nothing announces it.
    followFrames(window());
    connect(this, &QQuickItem::windowChanged, this, &Screen::followFrames);
    m_initialStyle.font.setPixelSize(rootFontSize);
    m_initialStyle.font.setHintingPreference(QFont::PreferNoHinting);
    setActiveFocusOnTab(true);
    setFocus(true);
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
    addNodes(addNode(*m_content, *m_rootBox, this));
}

// ---- Following the model

namespace {

bool isSame(const Element &element, const Element &fresh)
{
    return element.source == fresh.source && element.tag == fresh.tag;
}

Box *boxOf(const Box &parent, const Element &element)
{
    const auto found = std::ranges::find_if(parent.children, [&element](const auto &child) {
        return child->element == &element && child->generatedBox.isEmpty();
    });
    return found != parent.children.end() ? found->get() : nullptr;
}

} // namespace

void Screen::refresh()
{
    const std::unique_ptr<Element> fresh = fillIn(*m_content->source, m_model);
    updateElement(m_nodes.root(), *fresh);
    for (const auto &node : m_nodes) {
        if (node->element->attributes.contains(u"bind"_s) && node->box->generatedBox.isEmpty()) {
            showValue(*node);
        }
    }
}

void Screen::updateElement(Node &node, Element &fresh)
{
    Element &element = *node.element;
    if (element.attributes != fresh.attributes || element.classes != fresh.classes || element.id != fresh.id) {
        element.attributes = std::move(fresh.attributes);
        element.classes = std::move(fresh.classes);
        element.id = std::move(fresh.id);
        applyAttributes(node);
        addGeneratedBox(node, u"before"_s);
        addGeneratedBox(node, u"after"_s);
        m_needsRestyle = true;
    }

    // Both lists are in the order of the theme, so what is missing in between is gone, and what is not found is new.
    std::size_t index = 0;
    for (auto &wanted : fresh.children) {
        const auto start = element.children.begin() + static_cast<std::ptrdiff_t>(index);
        const auto found = std::find_if(start, element.children.end(),
                                        [&wanted](const auto &child) { return isSame(*child, *wanted); });
        if (found == element.children.end()) {
            element.insert(index, std::move(wanted));
            insertChild(node, index);
        } else {
            for (auto skipped = std::distance(start, found); skipped > 0; --skipped) {
                removeChild(node, index);
            }
            Element &child = *element.children.at(index);
            Box &box = *boxOf(*node.box, child);
            if (child.isText()) {
                child.text = wanted->text;
                updateText(box, child.text);
            } else {
                updateElement(*m_nodes.find(&box), *wanted);
            }
        }
        ++index;
    }
    while (element.children.size() > index) {
        removeChild(node, index);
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
    std::vector<std::unique_ptr<Box>> &boxes = node.box->children;
    // Before the box of the next element, or before what a rule puts at the end.
    const bool isLast = index + 1 == node.element->children.size();
    const Box *next = isLast ? nullptr : boxOf(*node.box, *node.element->children.at(index + 1));
    const auto place = std::ranges::find_if(
        boxes, [next](const auto &box) { return next != nullptr ? box.get() == next : box->generatedBox == u"after"; });
    const auto position = static_cast<std::size_t>(std::distance(boxes.begin(), place));

    m_needsLayout = true;
    if (element.isText()) {
        node.box->insert(position, makeTextBox(element.text, node.box->style)).element = &element;
        forgetLayout(*node.box);
        return;
    }
    QQuickItem *parentItem = node.scrolledContent != nullptr ? node.scrolledContent : node.item;
    Node &added = addNode(element, node.box->insert(position, std::make_unique<Box>()), parentItem);
    addNodes(added);
    forgetLayout(*added.box);
    // Later items lie above earlier ones, and Tab goes through them in this order.
    for (std::size_t i = position + 1; i < boxes.size(); ++i) {
        const Node *later = m_nodes.find(boxes.at(i).get());
        if (later != nullptr && later->item->parentItem() == added.item->parentItem()) {
            added.item->stackBefore(later->item);
            break;
        }
    }
    // It can be the first or the last child now, or stand before another element.
    m_needsRestyle = true;
}

void Screen::removeChild(Node &node, std::size_t index)
{
    const Element &element = *node.element->children.at(index);
    Box &box = *boxOf(*node.box, element);
    if (!element.isText()) {
        if (m_openSelect != nullptr && isInside(*m_openSelect->box, box)) {
            closeList();
        }
        if (m_scroller) {
            m_scroller->forgetElements();
        }
        for (const auto &other : m_nodes) {
            // Layers still list the boxes that go; they get new lists before the next frame.
            other->item->setPainted({}, false);
            if (other->scrolledContent != nullptr) {
                other->scrolledContent->setPainted({}, false);
            }
            if (isInside(*other->box, box)) {
                letGo(*other);
                delete std::exchange(other->layer, nullptr);
                if (other->scrolledContent != nullptr) {
                    m_scroller.reset();
                }
            }
        }
        // It takes the items inside it along.
        delete m_nodes.find(&box)->item;
        m_nodes.remove(box);
        m_needsRestyle = true;
    }
    forgetLayout(*node.box);
    std::erase_if(node.box->children, [&box](const auto &child) { return child.get() == &box; });
    node.element->children.erase(node.element->children.begin() + static_cast<std::ptrdiff_t>(index));
    m_needsLayout = true;
}

// Whatever its items still announce while they are deleted, nobody listens any more.
void Screen::letGo(const Node &node)
{
    node.item->disconnect(this);
    if (node.field != nullptr) {
        node.field->disconnect(this);
    }
}

ScreenTime Screen::now() const
{
    return m_clock.durationElapsed();
}

Units Screen::units() const
{
    return {.fontSize = rootFontSize, .rootFontSize = rootFontSize, .viewport = size()};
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
    if (box.generatedBox.isEmpty()) {
        connect(node.item, &ElementItem::statesChanged, this,
                [this, &node](States states) { onStatesChanged(node, states); });
    }
    if (box.generatedBox.isEmpty()) {
        connect(node.item, &ElementItem::clicked, this, [this, &node] {
            if (const QString action = node.element->attributes.value(u"on-click"_s); !action.isEmpty()) {
                Q_EMIT actionRequested(action);
            }
        });
        addControl(node);
        applyAttributes(node);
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

bool isOption(const Element &element)
{
    return element.tag == u"option" && element.parent != nullptr && element.parent->tag == u"options";
}

// The options of a <select>.
const std::vector<std::unique_ptr<Element>> &optionsOf(const Element &select)
{
    return select.children.front()->children;
}

} // namespace

void Screen::addControl(Node &node)
{
    const Element &element = *node.element;
    const QString type = element.attributes.value(u"type"_s, u"text"_s);
    const bool isCheckbox = element.tag == u"input" && type == u"checkbox";
    const bool isSelect = element.tag == u"select";
    node.isOverlay = element.tag == u"options";
    node.box->liesOnBorder = node.isOverlay;
    if (node.isOverlay) {
        node.item->setParentItem(this);
    }
    if (element.tag == u"input" && !isCheckbox) {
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
    }
}

void Screen::applyAttributes(Node &node)
{
    const Element &element = *node.element;
    node.item->setObjectName(nameOf(element, {}));
    const QString source = element.attributes.value(u"src"_s);
    node.item->setImage(source.isEmpty() ? QImage() : m_theme->images.value(source));

    const bool isControl
        = node.field != nullptr || element.tag == u"input" || element.tag == u"select" || isOption(element);
    if (!isControl) {
        const bool isClickable = !element.attributes.value(u"on-click"_s).isEmpty();
        node.item->setInteractive(m_theme->styles.hasStateRules(element), isClickable);
    }
    const bool isDisabled = isTrue(element.attributes.value(u"disabled"_s));
    node.item->setEnabled(!isDisabled);
    node.element->states.setFlag(State::Disabled, isDisabled);
}

void Screen::addTextField(Node &node, bool isPassword)
{
    node.field = new TextField(isPassword, node.item);
    node.item->setInteractive(true, true);
    // The keyboard goes to the text and not to the box around it.
    node.item->setActiveFocusOnTab(false);
    connect(node.item, &ElementItem::clicked, node.field,
            [field = node.field] { field->forceActiveFocus(Qt::MouseFocusReason); });
    connect(node.field, &QQuickItem::activeFocusChanged, this,
            [&node](bool hasFocus) { node.item->setState(State::Focus, hasFocus); });
    connect(node.field, &TextField::textEdited, this, [this, &node] { edit(node, node.field->text()); });
    connect(node.field, &TextField::accepted, this, [this, &node] {
        if (const QString action = node.element->attributes.value(u"on-submit"_s); !action.isEmpty()) {
            Q_EMIT actionRequested(action);
        }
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
    if (node.field != nullptr) {
        // Setting the same text again would move the cursor.
        if (node.field->text() != value) {
            node.field->setText(value);
        }
    } else if (node.element->tag == u"select") {
        for (const auto &option : m_nodes) {
            if (isOption(*option->element) && option->element->parent->parent == node.element
                && option->box->generatedBox.isEmpty()) {
                option->item->setState(State::Checked, valueOf(*option->element) == value);
            }
        }
        showLabel(node);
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
    if (node.field != nullptr) {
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

void Screen::toggleList(Node &select)
{
    const bool opens = m_openSelect != &select;
    closeList();
    if (!opens) {
        return;
    }
    m_openSelect = &select;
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

void Screen::pickNext(const Node &select, int step)
{
    const QString value = m_model.texts.value(select.element->attributes.value(u"bind"_s));
    const auto &options = optionsOf(*select.element);
    const auto picked
        = std::ranges::find_if(options, [&value](const auto &option) { return valueOf(*option) == value; });
    const auto count = static_cast<qsizetype>(options.size());
    const auto index = picked != options.end() ? std::distance(options.begin(), picked) + step : 0;
    if (index >= 0 && index < count) {
        edit(select, valueOf(*options.at(static_cast<std::size_t>(index))));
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

void Screen::scrollTo(const ElementItem &item)
{
    if (!m_scroller || !m_scroller->content()->isAncestorOf(&item)) {
        return;
    }
    const QQuickItem *area = m_scroller->content()->parentItem();
    const QRectF place = item.mapRectToItem(area, QRectF({0, 0}, item.size()));
    if (place.top() < 0) {
        scrollBy(place.top());
    } else if (place.bottom() > area->height()) {
        scrollBy(place.bottom() - area->height());
    }
}

void Screen::addGeneratedBox(Node &node, const QString &name)
{
    std::vector<std::unique_ptr<Box>> &boxes = node.box->children;
    const bool isThere = std::ranges::contains(boxes, name, [](const auto &box) { return box->generatedBox; });
    if (isThere || !m_theme->styles.hasGeneratedBox(*node.element, name)) {
        return;
    }
    auto box = std::make_unique<Box>();
    box->generatedBox = name;
    // The label of a <select> stays in front.
    const std::size_t start = node.element->tag == u"select" ? 1 : 0;
    const bool isFirst = name == u"before";
    Node &added = addNode(*node.element, node.box->insert(isFirst ? start : boxes.size(), std::move(box)), node.item);
    if (isFirst && node.item->childItems().constFirst() != added.item) {
        added.item->stackBefore(node.item->childItems().constFirst());
    }
}

void Screen::addNodes(Node &node)
{
    const Element &element = *node.element;
    Box &box = *node.box;
    if (box.style.overflow == Overflow::Scroll && !m_scroller) {
        m_scroller.emplace(node);
    }

    if (element.tag == u"select") {
        box.append(makeTextBox({}, box.style));
    }
    addGeneratedBox(node, u"before"_s);
    for (std::size_t i = 0; i < element.children.size(); ++i) {
        insertChild(node, i);
    }
    addGeneratedBox(node, u"after"_s);
    if (element.attributes.contains(u"bind"_s)) {
        showValue(node);
    }
}

SharedStyles::Pointer Screen::sharedStyleOf(const Node &node)
{
    const Box &box = *node.box;
    const Node *parent = m_nodes.find(box.parent);
    const StyleSheet &sheet = m_theme->styles;
    const bool isGenerated = !box.generatedBox.isEmpty();
    SharedStyles::Key key{.rules = sheet.matchingRules(*node.element, width(), box.generatedBox),
                          .ownStyle = {},
                          .inheritedId = parent != nullptr ? parent->style->inheritedId : 0,
                          .isGenerated = isGenerated};
    if (!isGenerated) {
        key.ownStyle = node.element->attributes.value(u"style"_s);
    }
    if (SharedStyles::Pointer known = m_sharedStyles.find(key)) {
        return known;
    }

    auto style = std::make_shared<SharedStyle>();
    style->declarations = sheet.declarationsOf(key.rules);
    if (!key.ownStyle.isEmpty()) {
        style->declarations.insert(parseDeclarations(key.ownStyle).value_or(Declarations()));
    }
    const ComputedStyle &parentStyle = parent != nullptr ? parent->motion.target() : m_initialStyle;
    style->computed = computeStyle(style->declarations, parentStyle, units(), m_problems);
    if (isGenerated && !style->computed.content) {
        style->computed.display = Display::None;
    }
    if (node.style != nullptr && passOnTheSame(style->computed, node.style->computed)) {
        style->inheritedId = node.style->inheritedId;
    } else if (parent != nullptr && passOnTheSame(style->computed, parentStyle)) {
        style->inheritedId = parent->style->inheritedId;
    } else {
        style->inheritedId = m_sharedStyles.nextId();
    }
    if (!m_problems.isEmpty()) {
        qCWarning(lcUi).noquote() << "cannot use" << m_problems.join(u", "_s) << "of" << node.element->tag
                                  << node.element->classes.join(u' ');
        m_problems.clear();
    }
    m_sharedStyles.insert(key, style);
    return style;
}

void Screen::styleNode(Node &node)
{
    SharedStyles::Pointer style = sharedStyleOf(node);
    if (style == node.style) {
        return;
    }
    const ComputedStyle &before = node.motion.target();
    const ComputedStyle &after = style->computed;
    const bool isNew = node.style == nullptr;
    const bool changesLayout = isNew || !haveSameLayout(before, after);
    const bool changesLetters = isNew || !haveSameLetters(before, after);
    node.changedForChildren = isNew || !passOnTheSame(before, after);

    node.motion.setTarget(after, now());
    node.style = std::move(style);
    startAnimations(node);
    node.isMoving = true;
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
        if (const QString text = style.content.value_or(QString()); !text.isEmpty()) {
            node.box->append(makeTextBox(text, style));
        }
        return;
    }
    const QTextOption option = textOption(style);
    for (const auto &child : node.box->children) {
        if (child->text) {
            child->remembered = {};
            if (child->text->font() != style.font) {
                child->text->setFont(style.font);
            }
            child->text->setTextOption(option);
        }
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
            node.isMoving = true;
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
    }
    return keyframes;
}

void Screen::onStatesChanged(Node &node, States states)
{
    const States before = std::exchange(node.element->states, states | (node.element->states & State::Disabled));
    if (states.testFlag(State::Focus) && !before.testFlag(State::Focus)) {
        scrollTo(*node.item);
    }
    node.changedForChildren = false;
    styleNode(node);
    for (const auto &child : node.box->children) {
        if (!child->generatedBox.isEmpty()) {
            styleNode(*m_nodes.find(child.get()));
        }
    }
    if (m_theme->styles.hasStateRulesForOthers(*node.element)) {
        // Selectors reach what is inside an element and what comes after it.
        styleInside(node.box->parent != nullptr ? *node.box->parent : *node.box);
    } else if (node.changedForChildren) {
        styleInside(*node.box);
    }
    if (m_needsLayout) {
        polish();
    }
    requestFrame();
}

void Screen::styleInside(const Box &box)
{
    for (const auto &node : m_nodes) {
        for (const Box *ancestor = node->box->parent; ancestor != nullptr; ancestor = ancestor->parent) {
            if (ancestor == &box) {
                styleNode(*node);
                break;
            }
        }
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
    if (m_nodes.isEmpty()) {
        build();
    } else if (std::exchange(m_needsRefresh, false)) {
        refresh();
    }
    const bool changesElements = std::exchange(m_needsRestyle, false);
    if (changesElements || (!m_styledSize.isEmpty() && m_styledSize != size())) {
        restyle(changesElements);
    }
    m_styledSize = size();
    if (m_needsLayout && !m_nodes.isEmpty()) {
        m_needsLayout = false;
        layoutBox(*m_rootBox, size());
        showNodes();
    }
}

// For a new size of the window. Most elements do not care about it.
void Screen::restyle(bool changesElements)
{
    m_sharedStyles.forgetViewport();
    const bool changesRules = changesElements || m_theme->styles.changesBetween(m_styledSize.width(), width());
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
    m_sharedStyles.keepOnly(inheritedIds);
}

void Screen::showNodes()
{
    for (const auto &node : m_nodes) {
        if (node->isOutdated || node->shownRect != node->box->rect || node->hasNewText()) {
            showNode(*node);
        }
    }
    if (m_scroller) {
        m_scroller->followLayout(m_nodes);
    }
    placeOverlays();
    updateEffects(m_nodes);
    if (m_scroller) {
        m_scroller->cull(m_nodes);
    }
    updateLayers(m_nodes);
}

void Screen::showNode(Node &node)
{
    node.item->show(*node.box, node.box->rect.topLeft());
    if (node.field != nullptr) {
        node.field->show(*node.box, node.isCaptured || node.item->isDistorted());
    }
    node.isOutdated = false;
    // Never the same twice, because a new element can get the address of one that is gone.
    node.revision = ++m_lastRevision;
    node.shownRect = node.box->rect;
    node.shownText = textStampOf(*node.box);
}

void Screen::scrollBy(double distance)
{
    if (m_scroller) {
        m_scroller->scrollBy(distance, now());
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
    bool hasNewLooks = false;
    bool hasScrolled = false;
    bool isMoving = false;
    for (const auto &node : m_nodes) {
        if (node->isMoving) {
            hasNewLooks = true;
            advanceNode(*node, time);
            isMoving = isMoving || node->isMoving;
        }
    }
    if (m_scroller && m_scroller->isMoving()) {
        hasScrolled = true;
        isMoving = m_scroller->advance(time) || isMoving;
    } else if (m_scroller && hasNewLooks) {
        m_scroller->place();
    }

    if (m_needsLayout) {
        // The new layout shows everything itself.
        polish();
    } else if (hasNewLooks) {
        placeOverlays();
        updateEffects(m_nodes);
        if (m_scroller) {
            m_scroller->cull(m_nodes);
        }
        updateLayers(m_nodes);
    } else if (hasScrolled) {
        updateEffects(m_nodes);
        if (m_scroller->cullAfterScrolling(m_nodes)) {
            updateLayers(m_nodes);
        }
    }
    if (isMoving) {
        requestFrame();
    }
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
    const double notches = event->angleDelta().y() / static_cast<double>(QWheelEvent::DefaultDeltasPerStep);
    scrollBy(-notches * wheelStep);
}

void Screen::keyPressEvent(QKeyEvent *event)
{
    const double farthest = m_scroller ? m_scroller->farthest() : 0;
    const auto focused = std::ranges::find_if(m_nodes, [](const auto &node) {
        return node->element->tag == u"select" && node->element->states.testFlag(State::Focus);
    });
    if (focused != m_nodes.end() && (event->key() == Qt::Key_Up || event->key() == Qt::Key_Down)) {
        pickNext(**focused, event->key() == Qt::Key_Up ? -1 : 1);
        return;
    }
    if (m_openSelect != nullptr && event->key() == Qt::Key_Escape) {
        closeList();
        return;
    }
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

ElementItem *Screen::item(const QString &id) const
{
    const Node *node = m_nodes.findId(id);
    return node != nullptr ? node->item : nullptr;
}

} // namespace ao::ui

#include "moc_screen.cpp"
