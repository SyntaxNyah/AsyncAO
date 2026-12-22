#include "ui/screen.h"

#include <QKeyEvent>
#include <QLoggingCategory>
#include <QQuickWindow>
#include <QTextOption>
#include <QWheelEvent>

#include <algorithm>
#include <cmath>

namespace ao::ui {

using namespace Qt::StringLiterals;

namespace {

Q_STATIC_LOGGING_CATEGORY(lcUi, "ao.ui", QtInfoMsg)

constexpr int rootFontSize = 16;
constexpr double wheelStep = 100;
constexpr double arrowStep = 60;
constexpr ScreenTime scrollDuration{140};
constexpr double scrollbarWidth = 8;
constexpr double shortestThumb = 32;
constexpr double thumbOpacity = 0.25;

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

// Everything that belongs to one element on screen.
struct Screen::Node
{
    const Element *element = nullptr;
    Box *box = nullptr;
    ElementItem *item = nullptr;
    Motion motion;
    bool isMoving = false;
};

// The part of a screen that scrolls.
struct Screen::Scroller
{
    struct Sticky
    {
        Node *node = nullptr;
        // Where it is in the content, and how far down it can go within its parent.
        double top = 0;
        double room = 0;
    };

    Node *node = nullptr;
    QQuickItem *content = nullptr;
    ElementItem *thumb = nullptr;
    Box thumbBox;
    std::vector<Sticky> stickies;
    double position = 0;
    double from = 0;
    double target = 0;
    ScreenTime start{0};
    bool isMoving = false;

    [[nodiscard]] double farthest() const { return std::max(0.0, node->box->contentHeight - node->box->rect.height()); }
};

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
    addNode(*m_content, *m_rootBox, this);
    addNodes(*m_content, *m_rootBox);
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

Screen::Node &Screen::addNode(const Element &element, Box &box, QQuickItem *parentItem)
{
    auto &node = *m_nodes.emplace_back(std::make_unique<Node>());
    box.element = &element;
    node.element = &element;
    node.box = &box;
    node.item = new ElementItem(parentItem);
    node.item->setObjectName(QStringList{element.tag, element.classes.join(u'.'), box.generatedBox}.join(u'|'));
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

// The element itself already has its node; this adds what is inside it.
void Screen::addNodes(const Element &element, Box &box)
{
    Node &node = *m_nodes.back();
    QQuickItem *parentItem = node.item;
    if (box.style.overflow == Overflow::Scroll && m_scroller == nullptr) {
        m_scroller = std::make_unique<Scroller>();
        m_scroller->node = &node;
        m_scroller->content = new QQuickItem(node.item);
        m_scroller->thumb = new ElementItem(node.item);
        parentItem = m_scroller->content;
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
        addNode(*child, added, parentItem);
        addNodes(*child, added);
    }
    addGeneratedBox(node, u"after"_s);
}

Declarations Screen::declarationsOf(const Node &node) const
{
    const Box &box = *node.box;
    Declarations declarations = m_theme->styles.declarationsFor(*node.element, box.states, width(), box.generatedBox);
    if (box.generatedBox.isEmpty()) {
        declarations.insert(parseDeclarations(node.element->attributes.value(u"style"_s)));
    }
    return declarations;
}

void Screen::styleNode(Node &node)
{
    const auto parentNode
        = std::ranges::find_if(m_nodes, [&node](const auto &other) { return other->box == node.box->parent; });
    const bool hasParent = node.box->parent != nullptr && parentNode != m_nodes.end();
    const ComputedStyle &parentStyle = hasParent ? (*parentNode)->motion.target() : m_initialStyle;

    const Declarations declarations = declarationsOf(node);
    const ComputedStyle style = computeStyle(declarations, parentStyle, units(), m_problems);
    if (!m_problems.isEmpty()) {
        qCWarning(lcUi).noquote() << "cannot use" << m_problems.join(u", "_s) << "of" << node.element->tag
                                  << node.element->classes.join(u' ');
        m_problems.clear();
    }

    m_needsLayout = m_needsLayout || !haveSameLayout(node.motion.target(), style);
    node.motion.setTarget(style, now());
    startAnimations(node, declarations);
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
    if (window() != nullptr) {
        window()->update();
    }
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
    if (m_nodes.empty() || size().isEmpty()) {
        return;
    }
    if (m_needsStyle) {
        m_needsStyle = false;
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
        node->item->show(*node->box, {});
    }
    if (m_scroller == nullptr) {
        return;
    }

    Scroller &scroller = *m_scroller;
    scroller.stickies.clear();
    for (const auto &node : m_nodes) {
        if (node->box->style.position != Position::Sticky) {
            continue;
        }
        double top = node->box->rect.top();
        for (const Box *box = node->box->parent; box != nullptr && box != scroller.node->box; box = box->parent) {
            top += box->rect.top();
        }
        const double room = node->box->parent->rect.height() - node->box->rect.bottom();
        scroller.stickies.push_back({.node = node.get(), .top = top, .room = room});
    }
    scroller.target = std::min(scroller.target, scroller.farthest());
    scroller.position = std::min(scroller.position, scroller.farthest());
    placeScrolled();
}

void Screen::placeScrolled()
{
    Scroller &scroller = *m_scroller;
    scroller.content->setY(-std::round(scroller.position));
    for (const Scroller::Sticky &sticky : scroller.stickies) {
        const double edge = std::round(scroller.position) + sticky.node->box->style.inset.top.resolveOrZero(0);
        const double offset = std::clamp(edge - sticky.top, 0.0, std::max(0.0, sticky.room));
        sticky.node->item->setPosition(sticky.node->box->rect.topLeft() + QPointF(0, offset));
    }

    const QSizeF area = scroller.node->box->rect.size();
    const double contentHeight = scroller.node->box->contentHeight;
    const double thumbHeight = std::max(shortestThumb, area.height() * area.height() / std::max(1.0, contentHeight));
    const double share = scroller.farthest() > 0 ? scroller.position / scroller.farthest() : 0;
    scroller.thumbBox.rect
        = {area.width() - scrollbarWidth, share * (area.height() - thumbHeight), scrollbarWidth, thumbHeight};
    scroller.thumbBox.style.background = scroller.node->box->style.color;
    scroller.thumbBox.style.opacity = scroller.farthest() > 0 ? thumbOpacity : 0;
    const Length radius{.isAuto = false, .pixels = scrollbarWidth / 2};
    scroller.thumbBox.style.radius
        = {.topLeft = radius, .topRight = radius, .bottomRight = radius, .bottomLeft = radius};
    scroller.thumb->show(scroller.thumbBox, {});
}

void Screen::scrollBy(double distance)
{
    if (m_scroller == nullptr) {
        return;
    }
    Scroller &scroller = *m_scroller;
    scroller.from = scroller.position;
    scroller.target = std::clamp(scroller.target + distance, 0.0, scroller.farthest());
    scroller.start = now();
    scroller.isMoving = true;
    if (window() != nullptr) {
        window()->update();
    }
}

// Runs before every frame, and asks for another one only while something moves.
void Screen::advance()
{
    const ScreenTime time = now();
    bool isMoving = false;
    bool movesBoxes = false;
    for (const auto &node : m_nodes) {
        if (!node->isMoving) {
            continue;
        }
        movesBoxes = movesBoxes || node->motion.changesLayout();
        node->isMoving = node->motion.removeEnded(time);
        node->box->style = node->motion.styleAt(time);
        if (!m_needsLayout) {
            node->item->show(*node->box, {});
        }
        isMoving = isMoving || node->isMoving;
    }
    if (movesBoxes) {
        m_needsLayout = true;
        polish();
    }

    if (m_scroller != nullptr && m_scroller->isMoving) {
        const double share = std::min(1.0, (time - m_scroller->start) / scrollDuration);
        const double eased = 1 - std::pow(1 - share, 3);
        m_scroller->position = between(m_scroller->from, m_scroller->target, eased);
        m_scroller->isMoving = share < 1;
        isMoving = isMoving || m_scroller->isMoving;
        placeScrolled();
    }
    if (isMoving) {
        window()->update();
    }
}

void Screen::wheelEvent(QWheelEvent *event)
{
    const double notches = event->angleDelta().y() / static_cast<double>(QWheelEvent::DefaultDeltasPerStep);
    scrollBy(-notches * wheelStep);
}

void Screen::keyPressEvent(QKeyEvent *event)
{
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
        scrollBy(-m_rootBox->contentHeight - (m_scroller == nullptr ? 0 : m_scroller->farthest()));
        break;
    case Qt::Key_End:
        scrollBy(m_scroller == nullptr ? 0 : m_scroller->farthest());
        break;
    default:
        event->ignore();
    }
}

ElementItem *Screen::item(const QString &id) const
{
    const auto found = std::ranges::find_if(m_nodes, [&id](const auto &node) { return node->element->id == id; });
    return found == m_nodes.end() ? nullptr : (*found)->item;
}

} // namespace ao::ui

#include "moc_screen.cpp"
