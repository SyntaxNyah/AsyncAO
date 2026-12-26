#include "ui/screen.h"

#include "ui/controls.h"
#include "ui/culling.h"
#include "ui/effectlayer.h"
#include "ui/embeddeditem.h"
#include "ui/layers.h"

#include <QAccessibilityHints>
#include <QClipboard>
#include <QFontDatabase>
#include <QFontInfo>
#include <QGuiApplication>
#include <QKeyEvent>
#include <QLoggingCategory>
#include <QQuickWindow>
#include <QStyleHints>
#include <QWheelEvent>

#include <algorithm>
#include <ranges>
#include <utility>

namespace ao::ui {

using namespace Qt::StringLiterals;

namespace {

Q_STATIC_LOGGING_CATEGORY(lcUi, "ao.ui", QtInfoMsg)

constexpr double arrowStep = 60;

QStringList namesIn(const Element &element)
{
    return element.attributes.value(u"drop"_s).split(u' ', Qt::SkipEmptyParts);
}

// Of the first element in the markup that has this name in its drop=.
QStringList namesBeside(const Element &element, const QString &name)
{
    if (const QStringList names = namesIn(element); names.contains(name)) {
        return names;
    }
    for (const auto &child : element.children) {
        if (const QStringList names = namesBeside(*child, name); !names.isEmpty()) {
            return names;
        }
    }
    return {};
}

} // namespace

Screen::Screen(std::shared_ptr<const Theme> theme, QString name, Model model, QQuickItem *parent,
               timing::TimeSource &time)
    : QQuickItem(parent), m_name(std::move(name)), m_page(*this, std::move(theme), std::move(model), time)
{
    connect(&m_controls, &PageControls::actionRequested, this, &Screen::actionRequested);
    connect(&m_controls, &PageControls::soundWanted, this, &Screen::soundWanted);
    connect(&m_controls, &PageControls::variableEdited, this, &Screen::variableEdited);
    connect(&m_controls, &PageControls::valueEdited, this, &Screen::valueEdited);
    connect(&m_controls, &PageControls::tabPressed, this, &Screen::keyPressed);
    connect(&m_controls, &PageControls::textSelected, this, &Screen::textSelected);
    connect(&m_controls, &PageControls::pulledAway, this, &Screen::beginDrag);
    // The parent can already have a window, and then nothing announces it.
    followFrames(window());
    connect(this, &QQuickItem::windowChanged, this, &Screen::followFrames);
    setActiveFocusOnTab(true);
    setFocus(true);
    const QStyleHints *hints = QGuiApplication::styleHints();
    connect(hints, &QStyleHints::colorSchemeChanged, this, &QQuickItem::polish);
    connect(hints->accessibility(), &QAccessibilityHints::motionPreferenceChanged, this, &QQuickItem::polish);
}

Screen::~Screen()
{
    // Leaving the window is announced while this object is already half gone.
    disconnect(this, &QQuickItem::windowChanged, this, nullptr);
    // So is losing the focus, by items that go after this.
    m_elements.letGoOfAll();
}

// Waits for the first real size, because styles depend on it.
void Screen::build()
{
    const Element *screen = m_page.theme->screen(m_name);
    if (screen == nullptr) {
        qCWarning(lcUi) << "the theme has no screen" << m_name;
        return;
    }
    m_page.content = fillIn(*screen, m_page.model);
    m_update.start();
    m_elements.build();
    // What is there from the start is not heard.
    collect();
    m_styles.readAnswersInside();
}

void Screen::refresh()
{
    m_update.followModel();
    deleteRemoved();
    collectAndSound();
    m_controls.showValues();
}

QStringList Screen::collect()
{
    m_lazy.clear();
    m_assets.clear();
    QStringList sounds;
    for (const auto &node : m_page.nodes) {
        m_lazy.addInside(*node);
        m_assets.add(*node);
        const QString sound = node->element->attributes.value(u"sound"_s);
        if (!sound.isEmpty() && node->box->generatedBox.isEmpty() && m_soundPlayed.insert(node.get()).second) {
            sounds.append(sound);
        }
    }
    m_assets.dropUnused();
    return sounds;
}

void Screen::collectAndSound()
{
    const QStringList sounds = collect();
    for (const QString &sound : sounds) {
        Q_EMIT soundWanted(sound);
    }
}

void Screen::deleteRemoved()
{
    const NodeSet gone = m_elements.removed();
    if (!gone.empty()) {
        // This one first, because closing a list still changes how its elements look.
        m_controls.forget(gone);
        m_styles.forget(gone);
        m_scrolling.forget(gone);
        m_states.forget(gone);
        m_selection.forget(gone);
        m_assets.forget(gone);
        std::erase_if(m_soundPlayed, [&gone](const Node *node) { return gone.contains(node); });
        std::erase_if(m_withEffects, [&gone](const Node *node) { return gone.contains(node); });
    }
    // While the texts that went still exist, no new one has the same address.
    m_selection.update();
    m_elements.deleteRemoved(gone);
}

void Screen::askForAssets()
{
    const QStringList names = m_assets.takeWanted();
    for (const QString &name : names) {
        Q_EMIT assetWanted(name);
    }
}

void Screen::fillLazyElements()
{
    const PageLazy::Choice choice = m_lazy.choose();
    m_fillsMore = choice.hasMore;
    changeLazyElements(choice.filled, choice.emptied);
}

void Screen::changeLazyElements(const std::vector<Box *> &filled, const std::vector<Box *> &emptied)
{
    if (filled.empty() && emptied.empty()) {
        return;
    }
    // Nothing around these elements changes, so the page is not gone through again.
    const bool neededLayout = std::exchange(m_page.needsLayout, false);
    const bool showedAgain = m_page.showsAgain;
    for (Box *box : emptied) {
        m_lazy.empty(*box);
    }
    deleteRemoved();
    bool movesOthers = false;
    std::vector<Node *> changed;
    for (Box *box : filled) {
        m_lazy.fill(*box);
        // One whose height comes from what is inside moves everything after it.
        movesOthers = movesOthers || box->style.height.isAuto;
        const auto add = [this, &changed](const auto &addAll, const Box &of) -> void {
            changed.push_back(m_page.nodes.find(&of));
            for (const auto &child : of.children) {
                addAll(addAll, *child);
            }
        };
        add(add, *box);
    }
    // A text has no node of its own.
    std::erase(changed, nullptr);
    m_page.showsAgain = showedAgain;
    m_page.needsLayout = neededLayout || movesOthers;
    if (m_page.needsLayout) {
        polish();
    }
    m_scrolling.sizeThumbs();
    m_controls.placeParts();
    for (Node *node : changed) {
        showNode(*node);
    }
    collectAndSound();
    cullLooks(m_page.nodes);
    showNewLooks(changed);
}

void Screen::setModel(const Model &model)
{
    m_page.model = model;
    addCommonModel();
}

void Screen::setCommonModel(const Model &model)
{
    m_page.model.texts.removeIf([this](const auto &text) { return m_commonModel.texts.contains(text.key()); });
    m_page.model.lists.removeIf([this](const auto &list) { return m_commonModel.lists.contains(list.key()); });
    m_commonModel = model;
    addCommonModel();
}

void Screen::addCommonModel()
{
    m_page.model.texts.insert(m_commonModel.texts);
    m_page.model.lists.insert(m_commonModel.lists);
    m_controls.showTexts();
    m_page.needsRefresh = true;
    polish();
}

void Screen::setZoom(double zoom)
{
    if (zoom != m_page.zoom) {
        m_page.zoom = zoom;
        m_controls.closeList();
        polish();
    }
}

void Screen::setLayoutLocked(bool isLocked)
{
    if (isLocked == m_page.isLayoutLocked) {
        return;
    }
    m_page.isLayoutLocked = isLocked;
    for (const auto &node : m_page.nodes) {
        const auto &attributes = node->element->attributes;
        if (node->box->generatedBox.isEmpty() && (attributes.contains(u"resize"_s) || attributes.contains(u"drag"_s))) {
            m_elements.applyAttributes(*node);
            m_styles.needRestyle(*node, false);
        }
    }
    polish();
}

void Screen::setVariables(const QHash<QString, QString> &variables)
{
    QString declarations;
    for (const auto &[name, value] : variables.asKeyValueRange()) {
        declarations += u"%1:%2;"_s.arg(name, value.isEmpty() ? u"initial"_s : value);
    }
    if (m_page.variables == declarations) {
        return;
    }
    m_page.variables = declarations;
    if (Node *root = m_page.nodes.find(m_page.rootBox.get())) {
        m_styles.needRestyle(*root, false);
        polish();
    }
}

void Screen::setAsset(const QString &name, const QImage &picture)
{
    if (m_assets.setPicture(name, picture)) {
        polish();
    }
}

QString Screen::fontFamily() const
{
    const ComputedStyle &style = m_page.rootBox->style;
    const QStringList written = style.writtenFont.value_or(style.font).families();
    // The fonts of the theme have other names here.
    const QStringList used = style.font.families();
    for (const auto &[name, family] : std::views::zip(written, used)) {
        if (QFontDatabase::hasFamily(family)) {
            return name;
        }
    }
    return QFontInfo(style.font).family();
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

bool Screen::takes(const QString &name, QPointF position) const
{
    return !m_page.isLayoutLocked && std::ranges::any_of(m_page.nodes, [&](const std::unique_ptr<Node> &node) {
        return namesIn(*node->element).contains(name) && node->item->contains(node->item->mapFromItem(this, position));
    });
}

QStringList Screen::droppedWith(const QString &name) const
{
    const Element *screen = m_page.theme->screen(m_name);
    return screen != nullptr ? namesBeside(*screen, name) : QStringList();
}

void Screen::beginDrag(const QString &name, QPointF start, QPointF pointer)
{
    m_dragged = name;
    // The window gets the mouse until the button is up. An item would lose it when another window becomes active, such
    // as the one that is dragged.
    window()->installEventFilter(this);
    if (QQuickItem *grabber = window()->mouseGrabberItem()) {
        grabber->ungrabMouse();
    }
    Q_EMIT dragged(name, start);
    Q_EMIT dragged(name, pointer);
}

bool Screen::eventFilter(QObject *watched, QEvent *event)
{
    const bool isMove = event->type() == QEvent::MouseMove;
    if (m_dragged.isEmpty() || (!isMove && event->type() != QEvent::MouseButtonRelease)) {
        return QQuickItem::eventFilter(watched, event);
    }
    const auto *mouse = static_cast<const QMouseEvent *>(event);
    if (isMove && mouse->buttons().testFlag(Qt::LeftButton)) {
        Q_EMIT dragged(m_dragged, mouse->globalPosition());
    } else if (isMove || mouse->button() == Qt::LeftButton) {
        watched->removeEventFilter(this);
        Q_EMIT dropped(std::exchange(m_dragged, {}), mouse->globalPosition());
    }
    return true;
}

Box *Screen::boxOfId(const QString &id) const
{
    const Node *node = m_page.nodes.findId(id);
    return node != nullptr ? node->box : m_lazy.find(id);
}

ElementItem *Screen::item(const QString &id) const
{
    const Node *node = m_page.nodes.findId(id);
    return node != nullptr ? node->item : nullptr;
}

QString Screen::focusedId() const
{
    const auto focused = std::ranges::find_if(
        m_page.nodes, [](const auto &node) { return node->element->states.testFlag(State::Focus); });
    return focused == m_page.nodes.end() ? QString() : (*focused)->element->id;
}

bool Screen::holdsFocus() const
{
    const QQuickItem *focused = window() != nullptr ? window()->activeFocusItem() : nullptr;
    return focused != nullptr && (focused == this || isAncestorOf(focused));
}

void Screen::change(std::optional<QString> &wish, const QString &id)
{
    wish = id;
    polish();
}

void Screen::fulfilWishes()
{
    if (const auto id = std::exchange(m_focused, std::nullopt)) {
        const Node *node = m_page.nodes.findId(*id);
        QQuickItem *control = node == nullptr || node->editor == nullptr ? this : &node->editor->item();
        control->forceActiveFocus(Qt::OtherFocusReason);
    }
    if (const auto id = std::exchange(m_revealed, std::nullopt)) {
        // It can be far from the view, without an item.
        if (Box *box = boxOfId(*id); box != nullptr && box->element->isUnfilled) {
            changeLazyElements({box}, {});
        }
        if (const ElementItem *wanted = item(*id)) {
            m_scrolling.reveal(*wanted);
        }
    }
}

void Screen::geometryChange(const QRectF &newGeometry, const QRectF &oldGeometry)
{
    QQuickItem::geometryChange(newGeometry, oldGeometry);
    if (newGeometry.size() != oldGeometry.size()) {
        m_page.needsLayout = true;
        m_controls.closeList();
        polish();
    }
}

void Screen::itemChange(ItemChange change, const ItemChangeData &value)
{
    if (change == ItemDevicePixelRatioHasChanged) {
        // Other places begin a pixel now.
        for (const auto &node : m_page.nodes) {
            node->isOutdated = true;
        }
        m_page.showsAgain = true;
        polish();
    }
    QQuickItem::itemChange(change, value);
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
    if (m_page.nodes.isEmpty()) {
        build();
    } else if (std::exchange(m_page.needsRefresh, false)) {
        refresh();
    }
    const QStringList actions = m_states.updateHover();
    for (const QString &action : actions) {
        // They can change the page, which is being brought up to date right now.
        QMetaObject::invokeMethod(this, &Screen::actionRequested, Qt::QueuedConnection, action);
    }
    m_styles.restyleByAnswersInside();
    m_elements.restyleChanged();
    if (m_styles.followEnvironment()) {
        m_lazy.restyle();
    }
    if (m_page.needsLayout && !m_page.nodes.isEmpty()) {
        m_page.needsLayout = false;
        layoutBox(*m_page.rootBox, size());
        m_styles.restyleInContainers();
        m_page.showsAgain = true;
    }
    std::vector<Node *> newLooks = m_assets.takeChanged();
    newLooks.append_range(m_selection.takeChanged());
    if (std::exchange(m_page.showsAgain, false)) {
        showNodes();
        fillLazyElements();
        askForAssets();
    } else if (!newLooks.empty()) {
        for (Node *node : newLooks) {
            showNode(*node);
        }
        showNewLooks(newLooks);
    }
    // Without this, no key would arrive any more after the focused element went or was hidden.
    if (heldFocus && !holdsFocus()) {
        forceActiveFocus(Qt::OtherFocusReason);
    }
    fulfilWishes();
    if (m_styles.movesInView()) {
        m_page.requestFrame();
    }
}

void Screen::showNodes()
{
    m_scrolling.sizeThumbs();
    m_controls.placeParts();
    const double pixelRatio = pixelRatioOf(*this);
    for (const auto &node : m_page.nodes) {
        // What is inside can reach out of it now, or not any more.
        node->item->setClip(node->box->cutsOff);
        if (node->isOutdated || node->shownRect != drawnRectOf(*node->box, pixelRatio) || node->hasNewText()) {
            showNode(*node);
        }
    }
    m_scrolling.followLayout();
    m_controls.placeLists();
    m_withEffects = findEffects(m_page.nodes);
    cullAll(m_page.nodes);
    showEffects(m_page.nodes, m_withEffects);
    updateLayers(m_page.nodes);
}

void Screen::showNewLooks(const std::vector<Node *> &changed)
{
    const bool changesEffects = std::ranges::any_of(changed, [](const Node *node) {
        return EffectLayer::isNeededFor(*node->box) != node->hasEffects || node->editor != nullptr;
    });
    if (changesEffects) {
        m_withEffects = findEffects(m_page.nodes);
    }
    bool paintsMore = false;
    for (Node *node : changed) {
        paintsMore = measurePaintedAgain(m_page.nodes, *node) || paintsMore;
    }
    if (paintsMore || changesEffects) {
        cullLooks(m_page.nodes);
    }
    showEffects(m_page.nodes, m_withEffects);
    updateLayers(m_page.nodes);
}

void Screen::showNode(Node &node)
{
    const double pixelRatio = pixelRatioOf(*this);
    const QRectF drawn = drawnRectOf(*node.box, pixelRatio);
    node.item->show(*node.box, drawn);
    if (node.isScrollbar()) {
        // Only while there is something to scroll.
        m_page.nodes.find(node.box->parent)->scroller->place();
    }
    if (node.editor != nullptr) {
        node.editor->show(*node.box, node.isCaptured || node.item->isDistorted());
    }
    if (node.embedded != nullptr) {
        const QRectF area = contentAreaOf(*node.box);
        // As far from the edges of the drawn box as from those of the box itself.
        const QPointF end = area.bottomRight() + drawn.bottomRight() - drawn.topLeft()
            - QPointF(node.box->rect.width(), node.box->rect.height());
        const QRectF inside(onPixels(area.topLeft(), pixelRatio), onPixels(end, pixelRatio));
        if (auto *styled = qobject_cast<EmbeddedItem *>(node.embedded.get())) {
            styled->followStyle(node.box->style);
        }
        node.embedded->setPosition(inside.topLeft());
        node.embedded->setSize(inside.size());
    }
    node.isOutdated = false;
    // Never the same twice, because a new element can get the address of one that is gone.
    node.revision = ++m_lastRevision;
    node.shownRect = drawn;
    node.shownText = textStampOf(*node.box);
}

// Runs before every frame, and asks for another one only while something moves.
void Screen::advance()
{
    const ScreenTime time = m_page.now();
    const PageStyles::Advanced looks = m_styles.advance(time);
    const bool scrollsSelection = m_selection.advance(time);
    PageScrolling::Advanced scrolled = m_scrolling.advance(time);
    scrolled.hasScrolled = scrolled.hasScrolled || scrollsSelection;
    if (m_page.needsLayout) {
        // The new layout shows everything itself.
        polish();
    } else {
        for (Node *node : looks.changed) {
            showNode(*node);
        }
        if (!looks.changed.empty()) {
            if (!scrolled.hasScrolled) {
                m_scrolling.placeMain();
            }
            m_controls.placeLists();
            showNewLooks(looks.changed);
        }
        const bool showsOthers = m_scrolling.cull();
        if (scrolled.hasScrolled && (showsOthers || looks.changed.empty())) {
            showEffects(m_page.nodes, m_withEffects);
        }
        if (showsOthers) {
            updateLayers(m_page.nodes);
            m_fillsMore = true;
        }
        if (m_fillsMore) {
            fillLazyElements();
            askForAssets();
        }
    }
    if (looks.isMoving || scrolled.isMoving || scrollsSelection || m_fillsMore || m_styles.movesInView()) {
        m_page.requestFrame();
    }
    m_page.pictures.follow();
}

void Screen::wheelEvent(QWheelEvent *event)
{
    m_scrolling.scrollByLines(scrollLinesOf(*event));
}

void Screen::keyPressEvent(QKeyEvent *event)
{
    if (event->matches(QKeySequence::Copy) && !m_selection.isEmpty()) {
        QGuiApplication::clipboard()->setText(m_selection.text());
        return;
    }
    if (m_controls.useKey(event->key())) {
        return;
    }
    event->ignore();
    Q_EMIT keyPressed(event);
    if (event->isAccepted()) {
        return;
    }
    event->accept();
    const double farthest = m_scrolling.farthest();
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

} // namespace ao::ui

#include "moc_screen.cpp"
