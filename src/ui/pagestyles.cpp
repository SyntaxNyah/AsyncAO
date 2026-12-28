// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "ui/pagestyles.h"

#include "ui/pagecontrols.h"

#include <QLoggingCategory>
#include <QTextOption>

#include <algorithm>
#include <utility>

namespace ao::ui {

using namespace Qt::StringLiterals;

namespace {

Q_STATIC_LOGGING_CATEGORY(lcUi, "ao.ui", QtInfoMsg)

} // namespace

PageStyles::PageStyles(Page &page) : m_page(page)
{
    m_initialStyle.faces = page.theme->faces;
    m_initialStyle.font.setPixelSize(usualFontSize);
    m_initialStyle.font.setHintingPreference(QFont::PreferNoHinting);
}

SharedStyles::Pointer PageStyles::sharedStyleOf(const Box &box, States generatedStates, const SharedStyle *before)
{
    const Node *parent = m_page.nodes.find(box.parent);
    const StyleSheet &sheet = m_page.theme->styles;
    const bool isGenerated = !box.generatedBox.isEmpty();
    SharedStyles::Key key{.rules = sheet.matchingRules(
                              *box.element, m_page.environment(), box.generatedBox, generatedStates,
                              [this, &box](const ContainerQuery &query) { return containerSizeFor(box, query); },
                              &m_page.siblingMatches),
                          .ownStyle = {},
                          .inheritedId = parent != nullptr ? parent->style->inheritedId : 0,
                          .isGenerated = isGenerated};
    if (!isGenerated) {
        key.ownStyle = box.element->attributes.value(u"style"_s);
        if (box.parent == nullptr && !m_page.variables.isEmpty()) {
            key.ownStyle += u';' + m_page.variables;
        }
    }
    if (SharedStyles::Pointer shared = m_sharedStyles.find(key)) {
        return shared;
    }

    auto style = std::make_shared<SharedStyle>();
    style->declarations = sheet.declarationsOf(
        key.rules,
        key.ownStyle.isEmpty() ? DeclarationBlock() : parseDeclarations(key.ownStyle).value_or(DeclarationBlock()));
    const ComputedStyle &parentStyle = parent != nullptr ? parent->motion.target() : m_initialStyle;
    style->computed = computeStyle(style->declarations, parentStyle, m_page.units(), m_problems);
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

std::optional<QSizeF> PageStyles::containerSizeFor(const Box &box, const ContainerQuery &query) const
{
    for (const Box *around = box.parent; around != nullptr; around = around->parent) {
        const Node *node = m_page.nodes.find(around);
        const ContainerType type = node != nullptr ? node->style->computed.containerType : ContainerType::Normal;
        const bool answers = type == ContainerType::Size || (type == ContainerType::InlineSize && !query.asksForHeight);
        if (answers && (query.name.isEmpty() || node->style->computed.containerNames.contains(query.name))) {
            return node->containerSize.isValid() ? std::optional(node->containerSize / m_page.zoom) : std::nullopt;
        }
    }
    return std::nullopt;
}

void PageStyles::styleNode(Node &node)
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
    node.motion.setTarget(after, m_page.now());
    node.style = std::move(style);
    startAnimations(node);
    // The first layout shows a new one anyway.
    if (!isNew || node.motion.isRunning()) {
        startMoving(node);
    }
    node.isOutdated = true;
    node.box->style = node.motion.styleAt(m_page.now());
    if (changesLayout) {
        m_page.needsLayout = true;
        if (changesLetters) {
            updateText(node);
        }
        forgetLayout(*node.box);
    }
}

// Text is only shaped again when it has to be, because that is what takes long.
void PageStyles::updateText(Node &node)
{
    const ComputedStyle &style = node.box->style;
    node.box->controlSize = controlSizeOf(node);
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
                // A line that still fits would keep the letters of the other font.
                child->text->clearLayout();
            }
            child->text->setTextOption(option);
        }
    }
}

void PageStyles::styleWithParts(Node &node)
{
    node.changedForChildren = false;
    styleNode(node);
    for (const auto &child : node.box->children) {
        if (!child->generatedBox.isEmpty()) {
            styleNode(*m_page.nodes.find(child.get()));
        }
    }
}

void PageStyles::styleInside(const Box &box)
{
    for (const auto &child : box.children) {
        if (Node *node = m_page.nodes.find(child.get()); node != nullptr) {
            styleNode(*node);
        } else if (child->element != nullptr && child->element->isUnfilled) {
            styleUnfilled(*child);
        }
        styleInside(*child);
    }
}

// An element that has no item yet only needs its style for its place.
void PageStyles::styleUnfilled(Box &box)
{
    const SharedStyles::Pointer style = sharedStyleOf(box, {}, nullptr);
    if (!haveSameLayout(box.style, style->computed)) {
        m_page.needsLayout = true;
        forgetLayout(box);
    }
    box.style = style->computed;
}

void PageStyles::needRestyle(Node &node, bool reachesSiblings)
{
    Node *around = reachesSiblings ? m_page.nodes.find(node.box->parent) : nullptr;
    m_restyled.push_back(around != nullptr ? around : &node);
}

std::vector<Node *> PageStyles::takeRestyled()
{
    std::vector<Node *> outermost = std::exchange(m_restyled, {});
    const NodeSet all(outermost.begin(), outermost.end());
    NodeSet done;
    std::erase_if(outermost, [&](const Node *node) {
        for (const Node *around = m_page.nodes.find(node->box->parent); around != nullptr;
             around = m_page.nodes.find(around->box->parent)) {
            if (all.contains(around)) {
                return true;
            }
        }
        return !done.insert(node).second;
    });
    return outermost;
}

// It can be empty now, or not any more, and what is inside has other neighbours.
void PageStyles::changedChildren(Node &node)
{
    if (!std::exchange(node.hasOtherChildren, true)) {
        m_withOtherChildren.push_back(&node);
    }
    changedInside(node);
}

// Only where a rule asks for the place of an element among the others, or whether there are any.
void PageStyles::restyleOtherChildren()
{
    const StyleSheet &sheet = m_page.theme->styles;
    for (Node *node : std::exchange(m_withOtherChildren, {})) {
        node->hasOtherChildren = false;
        const Element &element = *node->element;
        if (sheet.dependsOnChildren(element)) {
            needRestyle(*node, sheet.matterToSiblings(element, element.classes, {element.id}));
        }
    }
}

void PageStyles::changedInside(Node &node)
{
    const StyleSheet &sheet = m_page.theme->styles;
    if (!sheet.looksInside()) {
        return;
    }
    for (Node *around = &node; around != nullptr; around = m_page.nodes.find(around->box->parent)) {
        if (around->hasChangedInside) {
            return;
        }
        markChangedInside(*around);
        if (sheet.looksAhead() && around->box->parent != nullptr) {
            for (const auto &sibling : around->box->parent->children) {
                if (Node *beside = m_page.nodes.find(sibling.get()); beside != nullptr) {
                    markChangedInside(*beside);
                }
            }
        }
    }
}

void PageStyles::markChangedInside(Node &node)
{
    if (!std::exchange(node.hasChangedInside, true)) {
        m_changedInside.push_back(&node);
    }
}

void PageStyles::readAnswersInside()
{
    for (const auto &node : m_page.nodes) {
        node->answersInside = m_page.theme->styles.answersInside(*node->element);
    }
}

void PageStyles::restyleByAnswersInside()
{
    const std::vector<Node *> changed = std::exchange(m_changedInside, {});
    for (Node *node : changed) {
        node->hasChangedInside = false;
        if (!node->box->generatedBox.isEmpty()) {
            continue;
        }
        const QBitArray before = std::exchange(node->answersInside, m_page.theme->styles.answersInside(*node->element));
        const auto reach = m_page.theme->styles.reachOf(before, node->answersInside);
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

void PageStyles::restyleInContainers()
{
    // Each round settles the containers one level further in.
    constexpr int mostRounds = 8;
    for (int round = 0; round < mostRounds && m_page.theme->styles.hasContainerRules(); ++round) {
        std::vector<std::pair<Node *, bool>> changed;
        for (const auto &node : m_page.nodes) {
            if (node->style->computed.containerType == ContainerType::Normal) {
                continue;
            }
            const QSizeF size = innerSizeOf(*node->box);
            const QSizeF before = std::exchange(node->containerSize, size);
            if (before != size && m_page.theme->styles.changesBetween(before / m_page.zoom, size / m_page.zoom)) {
                changed.emplace_back(node.get(), !before.isValid());
            }
        }
        for (const auto &[node, isFirst] : changed) {
            m_isFirstLook = isFirst;
            styleInside(*node->box);
        }
        m_isFirstLook = false;
        if (!std::exchange(m_page.needsLayout, false)) {
            return;
        }
        layoutBox(*m_page.rootBox, m_page.screen.size());
    }
}

bool PageStyles::updateEnvironment()
{
    const MediaEnvironment before = m_styled;
    const bool isZoomed = std::exchange(m_styledZoom, m_page.zoom) != m_page.zoom;
    const bool isOther = !before.viewport.isEmpty() && (isZoomed || before != m_page.environment());
    if (isOther) {
        restyle(isZoomed);
    }
    m_styled = m_page.environment();
    return isOther;
}

// For a new size of the window. Most elements do not care about it.
void PageStyles::restyle(bool isZoomed)
{
    if (isZoomed) {
        m_sharedStyles.keepOnly({});
    } else {
        m_sharedStyles.forgetViewport();
    }
    const bool changesRules = m_page.theme->styles.changesBetween(m_styled, m_page.environment());
    QSet<quint64> inheritedIds{0};
    // Parents come first, so what an element inherits is up to date when its turn comes.
    for (const auto &node : m_page.nodes) {
        const Node *parent = m_page.nodes.find(node->box->parent);
        const bool inheritsNewValues = parent != nullptr && parent->changedForChildren;
        node->changedForChildren = false;
        if (isZoomed || changesRules || inheritsNewValues || node->style->computed.dependsOnViewport) {
            styleNode(*node);
        }
        updateKeyframes(*node, isZoomed);
        inheritedIds.insert(node->style->inheritedId);
    }
    m_sharedStyles.keepOnly(inheritedIds);
}

void PageStyles::startMoving(Node &node)
{
    if (!std::exchange(node.isMoving, true)) {
        m_moving.push_back(&node);
    }
}

void PageStyles::startAnimations(Node &node)
{
    const QList<Animation> animations = node.motion.target().animations;
    for (const Animation &animation : animations) {
        if (!node.motion.hasAnimation(animation.name)) {
            node.motion.addAnimation(animation, keyframesOf(node, animation.name), m_page.now());
        }
    }
}

// For a new size of the window.
void PageStyles::updateKeyframes(Node &node, bool isZoomed)
{
    const QList<Animation> animations = node.motion.target().animations;
    for (const Animation &animation : animations) {
        if (isZoomed || node.motion.dependsOnViewport(animation.name)) {
            node.motion.setKeyframes(animation.name, keyframesOf(node, animation.name));
            startMoving(node);
        }
    }
}

QList<StyledKeyframe> PageStyles::keyframesOf(const Node &node, const QString &animation)
{
    QList<StyledKeyframe> keyframes;
    const auto frames = m_page.theme->styles.keyframes(animation);
    for (const Keyframe &keyframe : frames) {
        Declarations combined = node.style->declarations;
        combined.insert(keyframe.declarations);
        keyframes.append({.position = keyframe.position,
                          .properties = keyframe.declarations.keys(),
                          .style = computeStyle(combined, node.motion.target(), m_page.units(), m_problems)});
        if (keyframe.declarations.contains(u"animation-timing-function"_s)) {
            const ComputedStyle &style = keyframes.constLast().style;
            if (const auto found = std::ranges::find(style.animations, animation, &Animation::name);
                found != style.animations.end()) {
                keyframes.last().timing = found->timing;
            }
        }
    }
    return keyframes;
}

PageStyles::Advanced PageStyles::advance(ScreenTime time)
{
    Advanced result;
    const std::vector<Node *> moving = std::exchange(m_moving, {});
    for (Node *node : moving) {
        // What nobody sees can wait, unless it moves other elements or comes into view by itself.
        const bool canWait = node->isCulled && !node->isOutdated && node->motion.staysInPlace();
        if (canWait) {
            m_moving.push_back(node);
            continue;
        }
        advanceNode(*node, time);
        result.changed.push_back(node);
        if (node->isMoving) {
            result.isMoving = true;
            m_moving.push_back(node);
        }
    }
    return result;
}

void PageStyles::advanceNode(Node &node, ScreenTime time)
{
    const bool movesBoxes = node.motion.changesLayout();
    node.isMoving = node.motion.removeEnded(time);
    node.box->style = node.motion.styleAt(time);
    node.isOutdated = true;
    if (movesBoxes) {
        m_page.needsLayout = true;
        updateText(node);
        forgetLayout(*node.box);
    }
}

// Something can have come into view that waited while it was out of view.
bool PageStyles::movesInView() const
{
    return std::ranges::any_of(m_moving, [](const Node *node) { return !node->isCulled; });
}

void PageStyles::forget(const NodeSet &gone)
{
    const auto isGone = [&gone](const Node *node) { return gone.contains(node); };
    std::erase_if(m_restyled, isGone);
    std::erase_if(m_changedInside, isGone);
    std::erase_if(m_moving, isGone);
}

} // namespace ao::ui
