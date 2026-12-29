// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "ui/pagecontrols.h"

#include "ui/clickcatcher.h"
#include "ui/controls.h"
#include "ui/placement.h"
#include "ui/range.h"
#include "ui/scroller.h"

#include <QFontMetricsF>
#include <QLoggingCategory>

#include <algorithm>
#include <cmath>
#include <iterator>
#include <memory>
#include <utility>

namespace ao::ui {

using namespace Qt::StringLiterals;

namespace {

Q_STATIC_LOGGING_CATEGORY(lcUi, "ao.ui", QtInfoMsg)

QString textOf(const Element &option)
{
    return option.children.empty() ? QString() : option.children.front()->text;
}

bool hasControl(const Element &element)
{
    return std::ranges::any_of(element.children,
                               [](const auto &child) { return isControl(*child) || hasControl(*child); });
}

// The options of a <select>.
const std::vector<std::unique_ptr<Element>> &optionsOf(const Element &select)
{
    return select.children.front()->children;
}

bool isBesideElement(const Node &node)
{
    return node.element->attributes.contains(u"next-to"_s);
}

// The place of the option with this value; -1 without one.
qsizetype pickedIn(const Element &select, const QString &value)
{
    const auto &options = optionsOf(select);
    const auto picked
        = std::ranges::find_if(options, [&value](const auto &option) { return optionValue(*option) == value; });
    return picked != options.end() ? std::distance(options.begin(), picked) : -1;
}

} // namespace

bool isControl(const Element &element)
{
    return element.tag == u"input" || element.tag == u"select" || element.tag == u"textarea";
}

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

QSizeF controlSizeOf(const Node &node)
{
    if (!node.box->generatedBox.isEmpty()) {
        return {};
    }
    const ComputedStyle &style = node.box->style;
    if (isTextArea(*node.element)) {
        return TextArea::preferredSize(style);
    }
    if (node.editor != nullptr) {
        return TextField::preferredSize(style);
    }
    if (node.element->tag == u"select") {
        // As wide as the widest option, so that it stays the same whatever is picked.
        const QFontMetricsF metrics(style.font);
        double widest = 0;
        for (const auto &option : optionsOf(*node.element)) {
            widest = std::max(widest, metrics.horizontalAdvance(textOf(*option)));
        }
        return {std::ceil(widest), lineHeightOf(style)};
    }
    return {};
}

void PageControls::add(Node &node)
{
    const auto requestAction = [this, &node](const QString &attribute) {
        if (const auto request = Request::writtenFor(*node.element, attribute)) {
            Q_EMIT actionRequested(*request);
        }
    };
    connect(node.item, &ElementItem::clicked, &m_page.screen, [this, requestAction, &node] {
        // The action can take the element away.
        if (const QString sound = wordFor(*node.element, u"click-sound"_s); !sound.isEmpty()) {
            Q_EMIT soundWanted(sound);
        }
        requestAction(u"on-click"_s);
    });
    connect(node.item, &ElementItem::doubleClicked, &m_page.screen,
            [requestAction] { requestAction(u"on-double-click"_s); });
    connect(node.item, &ElementItem::rightClicked, &m_page.screen, [requestAction, &node](QPointF position) {
        if (node.editor != nullptr) {
            node.editor->goTo(position);
        }
        requestAction(u"on-right-click"_s);
    });
    connect(node.item, &ElementItem::stepped, &m_page.screen, [this, &node](int steps) {
        const QString through = wordFor(*node.element, u"scroll-through"_s);
        // The action can take the element away.
        const auto request = Request::ofPlayer(through + (steps > 0 ? u".next"_s : u".previous"_s));
        for (int step = std::abs(steps); step > 0; --step) {
            Q_EMIT actionRequested(request);
        }
    });
    connect(node.item, &ElementItem::pulledAway, &m_page.screen, [this, &node](QPointF start, QPointF pointer) {
        Q_EMIT pulledAway(wordFor(*node.element, u"drag"_s), start, pointer);
    });
    const Element &element = *node.element;
    const QString type = element.attributes.value(u"type"_s, u"text"_s);
    const bool isCheckbox = element.tag == u"input" && type == u"checkbox";
    const bool isSelect = element.tag == u"select";
    node.isOverlay = element.tag == u"options" || isBesideElement(node);
    node.box->anchor = node.isOverlay && !isBesideElement(node) ? Box::Anchor::BorderBox : Box::Anchor::Positioned;
    if (node.isOverlay) {
        node.item->setParentItem(&m_page.screen);
    }
    if (!element.attributes.value(u"resize"_s).isEmpty()) {
        addGrip(node);
    }
    if (element.attributes.contains(u"move"_s)) {
        addMovable(node);
    }
    if (isTextArea(element)) {
        addTextArea(node);
    } else if (isRange(element)) {
        addSlider(node);
    } else if (element.tag == u"input" && !isCheckbox) {
        addTextField(node, type == u"password");
    } else if (isCheckbox || isSelect || isOption(element)) {
        node.item->setInteractive(true, true);
        connect(node.item, &ElementItem::clicked, &m_page.screen, [this, &node, isCheckbox, isSelect] {
            if (isCheckbox) {
                choose(node, Argument::ofPlayer(node.element->states.testFlag(State::Checked) ? QString() : u"true"_s));
            } else if (isSelect) {
                toggleList(node);
            } else {
                const Node &select = *m_page.nodes.find(node.box->parent->parent);
                closeList();
                pick(select, *node.element);
            }
        });
    } else if (isLabel(element)) {
        connect(node.item, &ElementItem::clicked, &m_page.screen, [this, &node] { clickLabel(node); });
    }
}

void PageControls::clickLabel(const Node &label)
{
    const auto control = std::ranges::find_if(m_page.nodes, [&label](const auto &node) {
        return isControl(*node->element) && node->box->generatedBox.isEmpty() && label.item->isAncestorOf(node->item);
    });
    if (control != m_page.nodes.end()) {
        (*control)->item->click();
    }
}

// What fields and areas have in common: the keyboard goes to the text, which shows the focus of the element around it.
void PageControls::addEditor(Node &node, TextEditor &editor)
{
    node.editor = &editor;
    QQuickItem &item = editor.item();
    node.item->setInteractive(true, true);
    node.item->setActiveFocusOnTab(false);
    connect(node.item, &ElementItem::clicked, &item, [&item] { item.forceActiveFocus(Qt::MouseFocusReason); });
    connect(&item, &QQuickItem::activeFocusChanged, &m_page.screen,
            [&node](bool hasFocus) { node.item->setFocus(hasFocus, true); });
}

void PageControls::addTextField(Node &node, bool isPassword)
{
    auto *field = new TextField(isPassword, node.item);
    field->setReadOnly(node.element->attributes.contains(u"readonly"_s));
    addEditor(node, *field);
    connect(field, &TextField::textEdited, &m_page.screen, [this, &node] { write(node); });
    connect(field, &TextField::textChanged, &m_page.screen,
            [&node] { node.item->setState(State::PlaceholderShown, node.editor->content().isEmpty()); });
    connect(field, &TextField::textSelected, &m_page.screen, [this, &node](qsizetype start, qsizetype length) {
        // What lies beside the selected words or the cursor goes with them.
        if (std::ranges::any_of(m_page.nodes, [](const auto &other) { return isBesideElement(*other); })) {
            m_page.showsAgain = true;
            m_page.screen.polish();
        }
        Q_EMIT textSelected(node.element->attributes.value(u"bind"_s), start, length);
    });
    connect(field, &TextField::tabPressed, this, &PageControls::tabPressed);
    connect(field, &TextField::accepted, &m_page.screen, [this, &node] {
        if (const auto request = Request::writtenFor(*node.element, u"on-submit"_s)) {
            Q_EMIT actionRequested(*request);
        }
    });
}

void PageControls::addTextArea(Node &node)
{
    auto *area = new TextArea(node.item);
    addEditor(node, *area);
    connect(area, &TextArea::textChanged, &m_page.screen, [this, &node] {
        node.item->setState(State::PlaceholderShown, node.editor->content().isEmpty());
        write(node);
    });
}

void PageControls::addSlider(Node &node)
{
    node.item->setInteractive(true, true);
    node.item->setTracksPointer(true);
    connect(node.item, &ElementItem::pointerMoved, &m_page.screen,
            [this, &node](QPointF position) { slideTo(node, position); });
}

void PageControls::addThumb(Node &slider, Node &thumb)
{
    // The thumb sticks out of the track, so it takes the mouse for the slider.
    connect(thumb.item, &ElementItem::pointerMoved, &m_page.screen,
            [this, &slider](QPointF position) { slideTo(slider, position); });
}

void PageControls::write(const Node &editor)
{
    const QString name = editor.element->attributes.value(u"bind"_s);
    // Everywhere else the theme could read it.
    if (!name.isEmpty() && !m_page.model.isTyped(name)) {
        qCWarning(lcUi).noquote() << "nothing can be typed into" << name;
        return;
    }
    edit(editor, Argument::ofPlayer(editor.editor->content()));
}

void PageControls::choose(const Node &control, const Argument &value)
{
    const QString name = control.element->attributes.value(u"bind"_s);
    // What is typed there would be the theme's.
    if (!name.isEmpty() && (m_page.model.isTyped(name) || !m_page.model.has(name))) {
        qCWarning(lcUi).noquote() << "nothing can be chosen for" << name;
        return;
    }
    edit(control, value);
}

void PageControls::pick(const Node &select, const Element &option)
{
    if (option.source == nullptr) {
        return;
    }
    if (const auto value = Argument::writtenFor(option, optionValue(*option.source))) {
        choose(select, *value);
    }
}

void PageControls::edit(const Node &node, const Argument &value)
{
    const QString name = node.element->attributes.value(u"bind"_s);
    if (name.isEmpty()) {
        qCWarning(lcUi) << "a control without bind= cannot be changed";
        return;
    }
    if (m_page.valueOf(node) != value.shown()) {
        setValue(name, value.shown());
        Q_EMIT valueEdited(name, value);
    }
}

void PageControls::setValue(const QString &name, const QString &value)
{
    Model &model = m_page.model;
    Model::Entry &values = model.fields.contains(name) ? model.fields
        : model.searches.contains(name)                ? model.searches
                                                       : model.texts;
    if (values.contains(name) && values.value(name) == value) {
        return;
    }
    values.insert(name, value);
    m_page.needsRefresh = true;
    m_page.screen.polish();
    for (const auto &node : m_page.nodes) {
        if (node->element->attributes.value(u"bind"_s) == name && node->box->generatedBox.isEmpty()) {
            showValue(*node);
        }
    }
}

void PageControls::showValue(Node &node)
{
    const QString value = m_page.valueOf(node);
    if (node.editor != nullptr) {
        // Setting the same text again would move the cursor.
        if (node.editor->content() != value) {
            node.editor->setContent(value);
        }
        showColors(node);
    } else if (node.element->tag == u"select") {
        for (const auto &child : listOf(node)->box->children) {
            const Node *option = m_page.nodes.find(child.get());
            if (option != nullptr && child->generatedBox.isEmpty() && isOption(*option->element)) {
                option->item->setState(State::Checked, optionValue(*option->element) == value);
            }
        }
        showLabel(node);
    } else if (isRange(*node.element)) {
        // The thumb is placed with the other parts after the layout, which has nothing to do but notice that.
        m_page.needsLayout = true;
        m_page.screen.polish();
    } else {
        node.item->setState(State::Checked, !value.isEmpty() && value != u"false");
    }
}

void PageControls::showColors(const Node &field) const
{
    const QString list = field.element->attributes.value(u"colors"_s);
    if (list.isEmpty()) {
        return;
    }
    QList<ColoredText> colors;
    const QList<Model::Entry> entries = m_page.model.lists.value(list);
    for (const Model::Entry &entry : entries) {
        colors.append({.length = entry.value(u"length"_s).toLongLong(), .color = entry.value(u"color"_s)});
    }
    field.editor->setColors(colors);
}

void PageControls::showValues()
{
    for (const auto &node : m_page.nodes) {
        if (node->element->attributes.contains(u"bind"_s) && node->box->generatedBox.isEmpty()) {
            showValue(*node);
        }
    }
}

void PageControls::showTexts()
{
    for (const auto &node : m_page.nodes) {
        const QString name = node->element->attributes.value(u"bind"_s);
        // One without a value is about to go.
        if (node->editor != nullptr && m_page.model.has(name)) {
            showValue(*node);
        }
    }
}

void PageControls::showLabel(Node &select)
{
    const qsizetype picked = pickedIn(*select.element, m_page.valueOf(select));
    m_page.setText(*select.box->children.front(),
                   picked < 0 ? QString() : textOf(*optionsOf(*select.element).at(static_cast<std::size_t>(picked))));
}

Node *PageControls::listOf(const Node &select) const
{
    const auto list = std::ranges::find_if(select.box->children, [this](const auto &child) {
        const Node *node = m_page.nodes.find(child.get());
        return node != nullptr && node->element->tag == u"options";
    });
    return list != select.box->children.end() ? m_page.nodes.find(list->get()) : nullptr;
}

void PageControls::toggleList(Node &select)
{
    const bool opens = m_openSelect != &select;
    closeList();
    if (!opens) {
        return;
    }
    m_openSelect = &select;
    // The list takes the room above or below the element, whichever has more.
    const QRectF anchor = select.item->mapRectToItem(&m_page.screen, QRectF({0, 0}, select.item->size()));
    const Node &list = *listOf(select);
    list.box->heightLimit = std::max(anchor.top(), m_page.screen.height() - anchor.bottom());
    forgetLayout(*list.box);
    m_page.needsLayout = true;
    m_showsPicked = true;
    select.item->setState(State::Open, true);
    if (m_catcher == nullptr) {
        m_catcher = new ClickCatcher(&m_page.screen);
        connect(m_catcher, &ClickCatcher::clicked, this, &PageControls::closeList);
        constexpr double belowTheList = 999;
        m_catcher->setZ(belowTheList);
    }
    m_catcher->setSize(m_page.screen.size());
    m_catcher->setVisible(true);
}

void PageControls::closeList()
{
    if (Node *select = std::exchange(m_openSelect, nullptr)) {
        select->item->setState(State::Open, false);
        m_catcher->setVisible(false);
    }
}

void PageControls::pickOption(const Node &select, qsizetype index)
{
    const auto &options = optionsOf(*select.element);
    if (index >= 0 && std::cmp_less(index, options.size())) {
        pick(select, *options.at(static_cast<std::size_t>(index)));
        revealPicked(select, false);
    }
}

bool PageControls::pickByKey(const Node &select, int key)
{
    const auto &options = optionsOf(*select.element);
    const qsizetype current = pickedIn(*select.element, m_page.valueOf(select));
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

void PageControls::revealPicked(const Node &select, bool atOnce)
{
    Node *list = listOf(select);
    if (list == nullptr || list->scroller == nullptr || &select != m_openSelect) {
        return;
    }
    const auto picked = std::ranges::find_if(list->box->children, [this](const auto &child) {
        const Node *option = m_page.nodes.find(child.get());
        return option != nullptr && option->element->states.testFlag(State::Checked);
    });
    if (picked == list->box->children.end()) {
        return;
    }
    const QRectF place = (*picked)->rect;
    if (atOnce) {
        list->scroller->jumpTo({0, place.center().y() - (list->box->rect.height() / 2)});
    } else {
        list->scroller->reveal(place, m_page.now());
        m_page.requestFrame();
    }
}

void PageControls::selectText(const QString &name, qsizetype start, qsizetype length)
{
    for (const auto &node : m_page.nodes) {
        if (node->editor != nullptr && node->element->attributes.value(u"bind"_s) == name) {
            node->editor->selectText(start, length);
        }
    }
}

// Below its element, or above it where there is no room.
void PageControls::placeList(const Node &list) const
{
    const ElementItem &select = *m_page.nodes.find(list.box->parent)->item;
    const QRectF anchor = select.mapRectToItem(&m_page.screen, QRectF({0, 0}, select.size()));
    const double listHeight = list.item->height();
    const bool fitsBelow = anchor.bottom() + listHeight <= m_page.screen.height();
    const double left = std::max(0.0, std::min(anchor.left(), m_page.screen.width() - list.item->width()));
    const double top = fitsBelow ? anchor.bottom() : std::max(0.0, anchor.top() - listHeight);
    list.item->setPosition(onPixels(QPointF(left, top), pixelRatioOf(m_page.screen)));
}

std::optional<QRectF> PageControls::areaOf(const QString &id) const
{
    const Node *node = m_page.nodes.findId(id);
    return node != nullptr && node->item->isVisible()
        ? std::optional(node->item->mapRectToItem(&m_page.screen, QRectF({0, 0}, node->item->size())))
        : std::nullopt;
}

void PageControls::placeBesideElement(const Node &node) const
{
    const auto &attributes = node.element->attributes;
    const QString id = attributes.value(u"next-to"_s);
    const std::optional<QRectF> anchor = areaOf(id);
    if (!anchor) {
        return;
    }
    Surroundings around{.anchor = *anchor, .page = QRectF({0, 0}, m_page.screen.size()), .avoided = {}, .distance = 0};
    if (const Node &field = *m_page.nodes.findId(id); field.editor != nullptr) {
        if (const auto selected = field.editor->selectionArea()) {
            // As tall as the whole field, whose edge would be covered otherwise.
            const QRectF area = field.editor->item().mapRectToItem(&m_page.screen, *selected);
            around.avoided.append(*anchor);
            around.anchor.setLeft(area.left());
            around.anchor.setRight(area.right());
        }
    }
    const QStringList avoided = attributes.value(u"avoid"_s).split(u' ', Qt::SkipEmptyParts);
    for (const QString &other : avoided) {
        if (const auto area = areaOf(other)) {
            around.avoided.append(*area);
        }
    }
    const ComputedStyle &style = node.box->style;
    if (const auto distance = readLength(style.variables.value(u"--distance"_s), m_page.units())) {
        around.distance = distance->resolveOrZero(0);
    }
    node.item->setPosition(onPixels(placeBeside(node.item->size(), around), pixelRatioOf(m_page.screen)));
}

void PageControls::placeOverlays()
{
    for (const auto &node : m_page.nodes) {
        if (!node->isOverlay || !node->item->isVisible()) {
            continue;
        }
        if (isBesideElement(*node)) {
            placeBesideElement(*node);
        } else {
            placeList(*node);
        }
    }
    if (std::exchange(m_showsPicked, false) && m_openSelect != nullptr) {
        revealPicked(*m_openSelect, true);
    }
}

void PageControls::placeParts()
{
    for (const auto &node : m_page.nodes) {
        const Box &box = *node->box;
        if (box.generatedBox == thumbBox) {
            const Node &slider = *m_page.nodes.find(box.parent);
            const RangeValues values = RangeValues::of(*slider.element);
            const double value = values.valueOf(m_page.valueOf(slider));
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

// It changes the size of the element around it, whose edge it is.
void PageControls::addGrip(Node &node)
{
    struct Hold
    {
        QPointF pointer;
        QSizeF size;
    };
    const auto hold = std::make_shared<Hold>();
    connect(node.item, &ElementItem::pointerPressed, &m_page.screen, [&node, hold](QPointF pointer) {
        const Box *around = node.box->parent;
        *hold = {.pointer = pointer, .size = around != nullptr ? around->rect.size() : QSizeF()};
    });
    connect(node.item, &ElementItem::pointerMoved, &m_page.screen, [this, &node, hold](QPointF pointer) {
        const QString edge = node.element->attributes.value(u"edge"_s);
        const bool isUpright = edge == u"top" || edge == u"bottom";
        const bool growsBackwards = edge == u"left" || edge == u"top";
        const QPointF distance = pointer - hold->pointer;
        const double moved = isUpright ? distance.y() : distance.x();
        if (moved == 0) {
            return;
        }
        // In parts of the window, so that it fits when that has another size.
        constexpr double percent = 100;
        constexpr int digits = 2;
        const QSizeF window = m_page.screen.size();
        const double whole = isUpright ? window.height() : window.width();
        const double size = (isUpright ? hold->size.height() : hold->size.width()) + (growsBackwards ? -moved : moved);
        const double share = std::clamp(size / whole, 0.0, 1.0) * percent;
        Q_EMIT variableEdited(wordFor(*node.element, u"resize"_s),
                              QString::number(share, 'f', digits) + (isUpright ? u"vh"_s : u"vw"_s));
    });
    connect(node.item, &ElementItem::doubleClicked, &m_page.screen,
            [this, &node] { Q_EMIT variableEdited(wordFor(*node.element, u"resize"_s), {}); });
}

// It stays inside of the element around it, and there until the page places it again.
void PageControls::addMovable(Node &node)
{
    struct Start
    {
        QPointF position;
        QRectF area;
    };
    const auto start = std::make_shared<std::optional<Start>>();
    connect(node.item, &ElementItem::moved, &m_page.screen, [&node, start](QPointF distance) {
        QQuickItem &item = *node.item;
        const QQuickItem &around = *item.parentItem();
        if (!*start) {
            *start
                = Start{.position = item.position(), .area = item.mapRectToItem(&around, QRectF({0, 0}, item.size()))};
        }
        const QRectF &area = (*start)->area;
        const QPointF wanted = area.topLeft() + around.mapFromScene(distance) - around.mapFromScene({0, 0});
        const QPointF place(std::max(0.0, std::min(wanted.x(), around.width() - area.width())),
                            std::max(0.0, std::min(wanted.y(), around.height() - area.height())));
        item.setPosition((*start)->position + place - area.topLeft());
    });
    connect(node.item, &ElementItem::moveEnded, &m_page.screen, [this, &node, start] {
        start->reset();
        const QQuickItem &item = *node.item;
        const QRectF area = item.mapRectToItem(item.parentItem(), QRectF({0, 0}, item.size()));
        const auto percentOf = [](double place, double room) {
            constexpr double whole = 100;
            return room > 0 ? std::clamp(place / room, 0.0, 1.0) * whole : 0.0;
        };
        const QPointF percent(percentOf(area.left(), item.parentItem()->width() - area.width()),
                              percentOf(area.top(), item.parentItem()->height() - area.height()));
        const Element *source = node.element->source;
        if (const auto name = Argument::writtenFor(
                *node.element, source != nullptr ? source->attributes.value(u"move"_s) : QString())) {
            Q_EMIT moved(*name, percent);
        }
    });
}

void PageControls::slideTo(Node &slider, QPointF position)
{
    // Pressing the thumb gave the focus to the thumb.
    if (!slider.item->hasActiveFocus()) {
        slider.item->forceActiveFocus(Qt::MouseFocusReason);
    }
    const Node *thumb = m_page.partOf(slider, thumbBox);
    const double thumbWidth = thumb != nullptr ? thumb->box->rect.width() : 0;
    const double usable = slider.item->width() - thumbWidth;
    if (usable <= 0) {
        return;
    }
    // The middle of the thumb follows the mouse.
    const double fraction = (slider.item->mapFromScene(position).x() - (thumbWidth / 2)) / usable;
    const RangeValues values = RangeValues::of(*slider.element);
    choose(slider, Argument::ofPlayer(values.textOf(values.atFraction(fraction))));
}

bool PageControls::slideByKey(const Node &slider, int key)
{
    constexpr double page = 10;
    const RangeValues values = RangeValues::of(*slider.element);
    const double value = values.valueOf(m_page.valueOf(slider));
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
    choose(slider, Argument::ofPlayer(values.textOf(values.snapped(wanted))));
    return true;
}

bool PageControls::useKey(int key)
{
    const auto focused = std::ranges::find_if(m_page.nodes, [](const auto &node) {
        const Element &element = *node->element;
        return (element.tag == u"select" || isRange(element)) && element.states.testFlag(State::Focus);
    });
    if (focused != m_page.nodes.end()) {
        const Node &control = **focused;
        if (isRange(*control.element) ? slideByKey(control, key) : pickByKey(control, key)) {
            return true;
        }
    }
    if (m_openSelect != nullptr && key == Qt::Key_Escape) {
        closeList();
        return true;
    }
    return false;
}

void PageControls::forget(const NodeSet &gone)
{
    if (gone.contains(m_openSelect)) {
        closeList();
    }
}

} // namespace ao::ui

#include "moc_pagecontrols.cpp"
