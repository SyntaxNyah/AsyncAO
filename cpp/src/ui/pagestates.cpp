#include "ui/pagestates.h"

#include <utility>

namespace ao::ui {

using namespace Qt::StringLiterals;

void PageStates::follow(Node &node)
{
    QObject::connect(node.item, &ElementItem::underMouseChanged, &m_page.screen, [this, &node] {
        if (node.item->hasMouse()) {
            m_underMouse.insert(&node);
        } else {
            m_underMouse.erase(&node);
        }
        m_needsHover = true;
        m_page.screen.polish();
    });
    if (node.box->generatedBox.isEmpty()) {
        QObject::connect(node.item, &ElementItem::statesChanged, &m_page.screen,
                         [this, &node](States states) { onStatesChanged(node, states); });
    }
}

void PageStates::followPart(Node &part)
{
    part.item->setInteractive(true, true);
    part.item->setActiveFocusOnTab(false);
    part.item->setTracksPointer(true);
    QObject::connect(part.item, &ElementItem::statesChanged, &m_page.screen, [this, &part](States states) {
        part.generatedStates = states;
        m_styles.styleNode(part);
        if (m_page.needsLayout) {
            m_page.screen.polish();
        }
        m_page.requestFrame();
    });
}

void PageStates::onStatesChanged(Node &node, States states)
{
    const States before = std::exchange(node.element->states, states | (node.element->states & State::Disabled));
    m_page.siblingMatches.clear();
    const bool hasFocusChanged = states.testFlag(State::Focus) != before.testFlag(State::Focus);
    if (states.testFlag(State::Focus) && !before.testFlag(State::Focus)) {
        m_scrolling.reveal(*node.item);
    }
    m_styles.styleWithParts(node);
    if (m_page.theme->styles.looksInside()) {
        m_styles.changedInside(node);
        m_page.screen.polish();
    }
    if (node.box->parent != nullptr && m_page.theme->styles.hasStateRulesForSiblings(*node.element)) {
        m_styles.styleInside(*node.box->parent);
    } else if (node.changedForChildren || m_page.theme->styles.hasStateRulesForOthers(*node.element)) {
        m_styles.styleInside(*node.box);
    }
    if (m_page.needsLayout) {
        m_page.screen.polish();
    }
    m_page.requestFrame();
    if (hasFocusChanged) {
        showFocusWithin(node, states.testFlag(State::Focus));
    }
}

// The element and everything around it contains the focus.
void PageStates::showFocusWithin(const Node &node, bool hasFocus)
{
    for (const Box *box = node.box; box != nullptr; box = box->parent) {
        if (Node *around = m_page.nodes.find(box); around != nullptr) {
            around->item->setState(State::FocusWithin, hasFocus);
        }
    }
}

// Only the innermost item knows that the mouse is on it, and everything around it is hovered as well. Done once the
// mouse has both left the one and come to the other, so nothing blinks in between.
QStringList PageStates::updateHover()
{
    if (!std::exchange(m_needsHover, false)) {
        return {};
    }
    NodeSet hovered;
    for (const Node *node : m_underMouse) {
        for (const Box *box = node->box; box != nullptr; box = box->parent) {
            if (const Node *around = m_page.nodes.find(box); around != nullptr && around->item->reactsToState()) {
                hovered.insert(around);
            }
        }
    }
    const std::vector<const Node *> before = std::exchange(m_hovered, {hovered.begin(), hovered.end()});
    QStringList actions;
    for (const Node *node : before) {
        if (!hovered.contains(node)) {
            node->item->setState(State::Hover, false);
            actions.append(node->element->attributes.value(u"on-leave"_s));
        }
    }
    for (const Node *node : std::as_const(m_hovered)) {
        node->item->setState(State::Hover, true);
        if (std::ranges::find(before, node) == before.end()) {
            actions.append(node->element->attributes.value(u"on-enter"_s));
        }
    }
    actions.removeAll(QString());
    return actions;
}

void PageStates::forget(const NodeSet &gone)
{
    const auto isGone = [&gone](const Node *node) { return gone.contains(node); };
    std::erase_if(m_underMouse, isGone);
    std::erase_if(m_hovered, isGone);
}

} // namespace ao::ui
