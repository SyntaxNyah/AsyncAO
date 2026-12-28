// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "ui/markup.h"
#include "ui/state.h"

#include <QList>
#include <QString>
#include <QStringList>

#include <expected>
#include <map>
#include <memory>
#include <utility>
#include <vector>

namespace ao::ui {

// How a selector part relates to the one before it.
enum class Combinator {
    Descendant,
    Child,
    NextSibling,
    LaterSibling,
};

// "[type]", "[type=checkbox]", "[lang|=en i]" and the like.
struct AttributeTest
{
    enum class Operator {
        Exists,
        Equals,
        // ~=: one of the words separated by spaces.
        ContainsWord,
        // |=: the value, or the value followed by a dash.
        EqualsOrDashed,
        StartsWith,
        EndsWith,
        Contains,
    };

    QString name;
    Operator op = Operator::Exists;
    QString value;
    bool ignoresCase = false;
};

// "an+b" of :nth-child() and the other pseudo-classes that count siblings.
struct ChildTest
{
    int step = 0;
    int offset = 1;
    bool countsFromEnd = false;
    // Only elements with the same tag are counted.
    bool countsOfType = false;
};

// What a rule can style besides the element: ::before and ::after, which show their `content`, and the parts of a
// control.
inline constexpr QStringView beforeBox = u"before";
inline constexpr QStringView afterBox = u"after";
inline constexpr QStringView placeholderBox = u"placeholder";
inline constexpr QStringView thumbBox = u"thumb";
// Of everything that scrolls: the track along its edge, and the part of it that shows the place.
inline constexpr QStringView scrollbarBox = u"scrollbar";
inline constexpr QStringView scrollbarThumbBox = u"scrollbar-thumb";
// The same for scrolling to the side.
inline constexpr QStringView scrollbarXBox = u"scrollbar-x";
inline constexpr QStringView scrollbarXThumbBox = u"scrollbar-x-thumb";
// No box, but the selected text in fields.
inline constexpr QStringView selectionBox = u"selection";
[[nodiscard]] const QStringList &generatedBoxNames();

struct Selector;

// What :is(), :where(), :not(), :has() and & hold. The list is shared, so that & does not copy what is around it.
struct NestedSelectors
{
    enum class Kind {
        Any,
        // :not()
        None,
        // :has() looks for one inside the element or after it.
        Inside,
    };
    Kind kind = Kind::Any;
    bool dependsOnStates = false;
    int specificity = 0;
    std::shared_ptr<const std::vector<Selector>> selectors;
};

// One part of a selector, such as "button.primary:hover".
struct SelectorPart
{
    QString tag;
    QString id;
    QStringList classes;
    QList<AttributeTest> attributes;
    States states;
    bool isRoot = false;
    bool isEmpty = false;
    // In :has(), the element that has something.
    bool isScope = false;
    QList<ChildTest> childTests;
    std::vector<NestedSelectors> nested;
    // Whether anything in it can change while the element is on screen without the element changing.
    bool dependsOnStates = false;
    Combinator combinator = Combinator::Descendant;
};

// A list of parts, such as ".card:hover .title".
struct Selector
{
    QList<SelectorPart> parts;
    int specificity = 0;
    // How many parts it takes to check it, with everything nested in it.
    int weight = 0;
    // Which generated box this is for: "before", "after", or empty for the element itself.
    QString generatedBox;
    // Of that box alone, as in "::scrollbar-thumb:hover".
    States generatedStates;
};

// Selectors that stand for what & means in a nested rule.
using ParentSelectors = std::shared_ptr<const std::vector<Selector>>;

// Selectors with this much to check, as :is() inside :is() makes, are refused so that matching stays quick.
constexpr int largestSelectorWeight = 256;

// A comma-separated list. Pseudo-elements are only allowed when asked for. Inside a rule, selectors that do not name
// & are taken to start with it.
[[nodiscard]] std::expected<std::vector<Selector>, QString> parseSelectors(const QString &text, bool allowsGeneratedBox,
                                                                           const ParentSelectors &parent = nullptr);

// Whether the states count, or only what stays the same as long as the element is there.
enum class Compare {
    Everything,
    AllButStates,
};

// Remembers for selectors such as ".a ~ .b" which siblings were looked at, so that a long list is only gone through
// once. To be cleared whenever elements change.
class SiblingMatches
{
public:
    struct Known
    {
        // Every sibling up to this position was looked at, and the first that matched; 0 when none did.
        int checked = 0;
        int first = 0;
    };

    [[nodiscard]] Known &of(const Element *parent, const SelectorPart *part) { return m_known[{parent, part}]; }
    void clear() { m_known.clear(); }

private:
    // References to its values stay valid while others are added.
    std::map<std::pair<const Element *, const SelectorPart *>, Known> m_known;
};

// Inside :has(), the scope is the element that has something.
[[nodiscard]] bool matchesPart(const SelectorPart &part, const Element &element, Compare compare,
                               const Element *scope = nullptr, SiblingMatches *known = nullptr);
[[nodiscard]] bool matchesSelector(const Selector &selector, const Element &element, Compare compare,
                                   const Element *scope = nullptr, SiblingMatches *known = nullptr);
// Only what the element says about itself: its tag, id, classes and attributes.
[[nodiscard]] bool matchesElement(const SelectorPart &part, const Element &element);
[[nodiscard]] bool hasInside(const NestedSelectors &wanted, const Element &element, Compare compare);

} // namespace ao::ui
