// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "ui/page.h"

#include <optional>
#include <vector>

namespace ao::ui {

// Works out how the elements of a page look, and does it again for those that a change reaches.
class PageStyles
{
public:
    explicit PageStyles(Page &page);
    ~PageStyles() = default;
    Q_DISABLE_COPY_MOVE(PageStyles)

    void styleNode(Node &node);
    // The element and the boxes that rules and controls added to it.
    void styleWithParts(Node &node);
    // Everything inside the box, but not the box itself.
    void styleInside(const Box &box);
    void styleUnfilled(Box &box);
    static void updateText(Node &node);

    // The element is another one, and with it what is inside; or everything beside it as well.
    void needRestyle(Node &node, bool reachesSiblings);
    // The outermost elements for which that was said since the last time.
    [[nodiscard]] std::vector<Node *> takeRestyled();
    // Something about the element or inside it is different, and a :has() around it may see that.
    void changedInside(Node &node);
    // Elements inside came or went.
    void changedChildren(Node &node);
    void restyleOtherChildren();
    // To be called for a page that was just built.
    void readAnswersInside();
    void restyleByAnswersInside();
    // Chooses @container rules by the new sizes, until these stay the same.
    void restyleInContainers();
    // Follows the size of the window and the settings of the system. Returns whether anything can look different.
    bool updateEnvironment();

    struct Advanced
    {
        // The nodes that look different now.
        std::vector<Node *> changed;
        bool isMoving = false;
    };
    // Moves transitions and animations on to this time.
    [[nodiscard]] Advanced advance(ScreenTime time);
    [[nodiscard]] bool movesInView() const;

    // To be called before these are deleted.
    void forget(const NodeSet &gone);

private:
    void markChangedInside(Node &node);
    [[nodiscard]] std::optional<QSizeF> containerSizeFor(const Box &box, const ContainerQuery &query) const;
    void restyle(bool isZoomed);
    [[nodiscard]] SharedStyles::Pointer sharedStyleOf(const Box &box, States generatedStates,
                                                      const SharedStyle *before);
    void startMoving(Node &node);
    void startAnimations(Node &node);
    void updateKeyframes(Node &node, bool isZoomed);
    [[nodiscard]] QList<StyledKeyframe> keyframesOf(const Node &node, const QString &animation);
    void advanceNode(Node &node, ScreenTime time);

    Page &m_page;
    ComputedStyle m_initialStyle;
    SharedStyles m_sharedStyles;
    QStringList m_problems;
    // What the styles were last worked out for.
    MediaEnvironment m_styled;
    double m_styledZoom = 1;
    std::vector<Node *> m_restyled;
    // The nodes with isMoving.
    std::vector<Node *> m_moving;
    // The nodes with hasChangedInside.
    std::vector<Node *> m_changedInside;
    // The nodes with hasOtherChildren.
    std::vector<Node *> m_withOtherChildren;
    // Once an element takes what is not inherited from its parent, every change of a parent is passed down.
    bool m_hasTakenFromParent = false;
    // While elements get the first look that is meant for them, nothing moves there from the look before.
    bool m_isFirstLook = false;
};

} // namespace ao::ui
