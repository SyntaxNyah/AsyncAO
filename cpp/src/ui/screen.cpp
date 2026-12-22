#include "ui/screen.h"

#include "ui/layers.h"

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
    if (!m_theme->styles.hasGeneratedBox(*node.element, name)) {
        return;
    }
    auto box = std::make_unique<Box>();
    box->generatedBox = name;
    box->parent = node.box;
    addNode(*node.element, node.box->append(std::move(box)), node.item);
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
        if (child->isText()) {
            box.append(makeTextBox(child->text, box.style));
            continue;
        }
        auto childBox = std::make_unique<Box>();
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
    const bool isGenerated = !box.generatedBox.isEmpty();
    const States states = isGenerated ? box.parent->states : box.states;
    SharedStyles::Key key{.rules = sheet.matchingRules(*node.element, states, width(), box.generatedBox),
                          .ownStyle = {},
                          .inheritedId = parent != nullptr ? parent->style->inheritedId : 0};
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
    node.box->states = states;
    node.changedForChildren = false;
    styleNode(node);
    for (const auto &child : node.box->children) {
        if (!child->generatedBox.isEmpty()) {
            styleNode(*m_nodes.find(child.get()));
        }
    }
    if (node.changedForChildren) {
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
        m_needsLayout = true;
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
    } else if (m_styledSize != size()) {
        restyle();
    }
    m_styledSize = size();
    if (m_needsLayout && !m_nodes.isEmpty()) {
        m_needsLayout = false;
        layoutBox(*m_rootBox, size());
        showNodes();
    }
}

// For a new size of the window. Most elements do not care about it.
void Screen::restyle()
{
    m_sharedStyles.forgetViewport();
    const bool changesRules = m_theme->styles.changesBetween(m_styledSize.width(), width());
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
    updateEffects(m_nodes);
    if (m_scroller) {
        m_scroller->cull(m_nodes);
    }
    updateLayers(m_nodes);
}

void Screen::showNode(Node &node)
{
    node.item->show(*node.box, node.box->rect.topLeft());
    node.isOutdated = false;
    ++node.revision;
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
