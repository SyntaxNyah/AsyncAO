#include "ui/screen.h"

#include <QKeyEvent>
#include <QLoggingCategory>
#include <QQuickWindow>
#include <QTextOption>
#include <QWheelEvent>

#include <algorithm>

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

// Text is only shaped again when its font or alignment changed, which is what takes long.
void forgetLayout(Box &box)
{
    box.remembered = {};
    const QTextOption option = textOption(box.style);
    for (const auto &child : box.children) {
        if (!child->text) {
            continue;
        }
        const QTextOption current = child->text->textOption();
        const bool isSame = child->text->font() == box.style.font && current.alignment() == option.alignment()
            && current.wrapMode() == option.wrapMode();
        if (!isSame) {
            child->text->setFont(box.style.font);
            child->text->setTextOption(option);
            child->remembered = {};
        }
    }
}

} // namespace

Screen::Screen(std::shared_ptr<const Theme> theme, const QString &name, const Model &model, QQuickItem *parent)
    : QQuickItem(parent), m_theme(std::move(theme)), m_rootBox(std::make_unique<Box>())
{
    m_clock.start();
    // The parent can already have a window, and then nothing announces it.
    followFrames(window());
    connect(this, &QQuickItem::windowChanged, this, &Screen::followFrames);
    m_initialStyle.font.setPixelSize(rootFontSize);
    m_initialStyle.font.setHintingPreference(QFont::PreferNoHinting);
    const Element *screen = m_theme->screen(name);
    if (screen == nullptr) {
        qCWarning(lcUi) << "the theme has no screen" << name;
        return;
    }
    m_content = fillIn(*screen, model);
    addNodes(addNode(*m_content, *m_rootBox, this));
    setActiveFocusOnTab(true);
    setFocus(true);
}

Screen::~Screen()
{
    // Leaving the window is announced while this object is already half gone.
    disconnect(this, &QQuickItem::windowChanged, this, nullptr);
}

ScreenTime Screen::now() const
{
    return m_clock.durationElapsed();
}

Units Screen::units() const
{
    return {.fontSize = rootFontSize, .rootFontSize = rootFontSize, .viewport = size()};
}

Node &Screen::addNode(const Element &element, Box &box, QQuickItem *parentItem)
{
    auto *item = new ElementItem(parentItem);
    item->setObjectName(QStringList{element.tag, element.classes.join(u'.'), box.generatedBox}.join(u'|'));
    box.element = &element;
    Node &node = m_nodes.add(element, box, *item);
    if (const QString source = element.attributes.value(u"src"_s); !source.isEmpty() && box.generatedBox.isEmpty()) {
        node.item->setImage(m_theme->images.value(source));
    }

    const QString action = element.attributes.value(u"on-click"_s);
    const bool isClickable = !action.isEmpty() && box.generatedBox.isEmpty();
    const bool reactsToState = m_theme->styles.hasStateRules(element) && box.generatedBox.isEmpty();
    node.item->setInteractive(reactsToState, isClickable);
    if (reactsToState) {
        connect(node.item, &ElementItem::statesChanged, this,
                [this, &node](States states) { onStatesChanged(node, states); });
    }
    if (isClickable) {
        connect(node.item, &ElementItem::clicked, this, [this, action] { Q_EMIT actionRequested(action); });
    }
    styleNode(node);
    return node;
}

void Screen::addGeneratedBox(Node &node, const QString &name)
{
    auto box = std::make_unique<Box>();
    box->generatedBox = name;
    box->element = node.element;
    box->parent = node.box;
    const auto style = computeStyle(m_theme->styles.declarationsFor(*node.element, {}, width(), name),
                                    node.motion.target(), units(), m_problems);
    if (!style.content) {
        return;
    }
    Box &added = node.box->append(std::move(box));
    addNode(*node.element, added, node.item);
    if (!style.content->isEmpty()) {
        auto text = std::make_unique<Box>();
        text->fullText = *style.content;
        text->text = std::make_unique<QTextLayout>(text->fullText, style.font);
        text->text->setTextOption(textOption(style));
        added.append(std::move(text));
    }
}

void Screen::addNodes(Node &node)
{
    const Element &element = *node.element;
    Box &box = *node.box;
    QQuickItem *parentItem = node.item;
    if (box.style.overflow == Overflow::Scroll && !m_scroller) {
        m_scroller.emplace(node);
        parentItem = m_scroller->content();
    }

    addGeneratedBox(node, u"before"_s);
    for (const auto &child : element.children) {
        auto childBox = std::make_unique<Box>();
        if (child->isText()) {
            childBox->fullText = child->text;
            childBox->text = std::make_unique<QTextLayout>(child->text, box.style.font);
            childBox->text->setTextOption(textOption(box.style));
            box.append(std::move(childBox));
            continue;
        }
        childBox->parent = &box;
        Box &added = box.append(std::move(childBox));
        addNodes(addNode(*child, added, parentItem));
    }
    addGeneratedBox(node, u"after"_s);
}

SharedStyles::Pointer Screen::sharedStyleOf(const Node &node)
{
    const Box &box = *node.box;
    const Node *parent = m_nodes.find(box.parent);
    const StyleSheet &sheet = m_theme->styles;
    SharedStyles::Key key{.rules = sheet.matchingRules(*node.element, box.states, width(), box.generatedBox),
                          .ownStyle = {},
                          .parent = parent != nullptr ? parent->style.get() : nullptr};
    if (box.generatedBox.isEmpty()) {
        key.ownStyle = node.element->attributes.value(u"style"_s);
    }
    if (SharedStyles::Pointer known = m_sharedStyles.find(key)) {
        return known;
    }

    auto style = std::make_shared<SharedStyle>();
    style->declarations = sheet.declarationsOf(key.rules);
    if (!key.ownStyle.isEmpty()) {
        style->declarations.insert(parseDeclarations(key.ownStyle));
    }
    const ComputedStyle &parentStyle = parent != nullptr ? parent->motion.target() : m_initialStyle;
    style->computed = computeStyle(style->declarations, parentStyle, units(), m_problems);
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
    m_needsLayout = m_needsLayout || !haveSameLayout(node.motion.target(), style->computed);
    node.style = std::move(style);
    node.motion.setTarget(node.style->computed, now());
    startAnimations(node, node.style->declarations);
    node.isMoving = true;
    node.box->style = node.motion.styleAt(now());
}

void Screen::startAnimations(Node &node, const Declarations &declarations)
{
    const ComputedStyle target = node.motion.target();
    for (const Animation &animation : target.animations) {
        if (node.motion.hasAnimation(animation.name)) {
            continue;
        }
        QList<StyledKeyframe> keyframes;
        const auto frames = m_theme->styles.keyframes(animation.name);
        for (const Keyframe &keyframe : frames) {
            Declarations combined = declarations;
            combined.insert(keyframe.declarations);
            keyframes.append({.position = keyframe.position,
                              .properties = keyframe.declarations.keys(),
                              .style = computeStyle(combined, target, units(), m_problems)});
        }
        node.motion.addAnimation(animation, keyframes, now());
    }
}

void Screen::onStatesChanged(Node &node, States states)
{
    const ComputedStyle before = node.motion.target();
    node.box->states = states;
    styleNode(node);
    const ComputedStyle &after = node.motion.target();
    // Only these are inherited, so the elements inside keep their style when none of them changed.
    if (before.color != after.color || before.font != after.font || before.lineHeight != after.lineHeight
        || before.variables != after.variables) {
        styleBelow(*node.box);
    }
    if (m_needsLayout) {
        polish();
    }
    requestFrame();
}

void Screen::styleBelow(const Box &box)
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
        m_needsStyle = true;
        m_needsLayout = true;
        polish();
    }
}

void Screen::followFrames(QQuickWindow *window)
{
    if (window != nullptr) {
        connect(window, &QQuickWindow::afterAnimating, this, &Screen::advance);
    }
}

// Qt calls this once before a frame, however often something asked for it.
void Screen::updatePolish()
{
    if (m_nodes.isEmpty() || size().isEmpty()) {
        return;
    }
    if (m_needsStyle) {
        m_needsStyle = false;
        m_sharedStyles.clear();
        for (const auto &node : m_nodes) {
            styleNode(*node);
        }
    }
    if (m_needsLayout) {
        m_needsLayout = false;
        for (const auto &node : m_nodes) {
            forgetLayout(*node->box);
        }
        layoutBox(*m_rootBox, size());
        showNodes();
    }
}

void Screen::showNodes()
{
    for (const auto &node : m_nodes) {
        node->item->show(*node->box, node->box->rect.topLeft());
    }
    if (m_scroller) {
        m_scroller->followLayout(m_nodes);
    }
    updateEffects(m_nodes);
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
    bool hasMoved = false;
    bool isMoving = false;
    for (const auto &node : m_nodes) {
        if (node->isMoving) {
            hasMoved = true;
            advanceNode(*node, time);
            isMoving = isMoving || node->isMoving;
        }
    }
    if (m_scroller && m_scroller->isMoving()) {
        hasMoved = true;
        isMoving = m_scroller->advance(time) || isMoving;
    } else if (m_scroller && hasMoved) {
        m_scroller->place();
    }

    if (m_needsLayout) {
        // The new layout shows everything itself.
        polish();
    } else if (hasMoved) {
        updateEffects(m_nodes);
    }
    if (isMoving) {
        requestFrame();
    }
}

void Screen::advanceNode(Node &node, ScreenTime time)
{
    m_needsLayout = m_needsLayout || node.motion.changesLayout();
    node.isMoving = node.motion.removeEnded(time);
    node.box->style = node.motion.styleAt(time);
    if (!m_needsLayout) {
        node.item->show(*node.box, node.box->rect.topLeft());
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
