// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "ui/loaderror.h"
#include "ui/markup.h"
#include "ui/mediaquery.h"
#include "ui/selector.h"
#include "ui/style.h"

#include <QBitArray>
#include <QHash>
#include <QList>
#include <QString>
#include <QStringList>

#include <expected>
#include <functional>
#include <memory>
#include <optional>
#include <vector>

namespace ao::ui {

// The declarations of a block; those marked !important win over every other one.
struct DeclarationBlock
{
    Declarations normal;
    Declarations important;
};

// What a @container rule asks the nearest element around that has this name and a "container-type".
struct ContainerQuery
{
    QString name;
    MediaQuery query;
    bool asksForHeight = false;
};

// The size of that element; nothing as long as there is none.
using ContainerSizes = std::function<std::optional<QSizeF>(const ContainerQuery &query)>;

struct Rule
{
    Selector selector;
    bool isBase = false;
    // What the @media rules around it ask for; without any, it always applies.
    std::shared_ptr<const MediaQuery> media;
    // The same for @container; all of them have to be true.
    std::vector<std::shared_ptr<const ContainerQuery>> containers;
    // The full name of its @layer.
    QString layer;
    // Later layers win over earlier ones, and rules outside of layers over all of them.
    int layerRank = 0;
    DeclarationBlock declarations;
};

struct Keyframe
{
    // From 0 at the start of the animation to 1 at its end.
    double position = 0;
    Declarations declarations;
};

// An @font-face rule, as written.
struct FontFaceRule
{
    Declarations descriptors;
    // Where it starts.
    int line = 0;
};

// A theme's style rules, in the order in which later ones win.
class StyleSheet
{
public:
    [[nodiscard]] std::expected<void, LoadError> add(const QString &file, const QString &source);
    // The rules so far are only for what a theme says nothing about; whatever comes later wins.
    void useAsBase();
    void sortBySpecificity();

    // What the answers of answersInside() are about.
    enum class Reach {
        Itself,
        // Also what is inside the element.
        Inside,
        // Also what comes after it.
        Beside,
    };

    // The rules that apply to an element, or to its generated "before" or "after" box, weakest first.
    [[nodiscard]] QList<qsizetype> matchingRules(const Element &element, const MediaEnvironment &environment,
                                                 QStringView generatedBox = {}, States generatedStates = {},
                                                 const ContainerSizes &containers = {},
                                                 SiblingMatches *known = nullptr) const;
    // The element's own declarations, from its style attribute, win over those of rules of the same importance.
    [[nodiscard]] Declarations declarationsOf(const QList<qsizetype> &rules, const DeclarationBlock &own = {}) const;
    [[nodiscard]] Declarations declarationsFor(const Element &element, const MediaEnvironment &environment,
                                               QStringView generatedBox = {}) const
    {
        return declarationsOf(matchingRules(element, environment, generatedBox));
    }
    // Whether other @media rules apply in the new environment.
    [[nodiscard]] bool changesBetween(const MediaEnvironment &before, const MediaEnvironment &after) const;
    [[nodiscard]] bool hasContainerRules() const { return m_hasContainerRules; }
    // Whether an element with "container-type" matters to a rule in a different way with another size.
    [[nodiscard]] bool changesBetween(QSizeF before, QSizeF after) const;
    // Whether there is a :has() at all, and one that looks at elements after its own.
    [[nodiscard]] bool looksInside() const { return !m_insideTests.empty(); }
    [[nodiscard]] bool looksAhead() const { return m_looksAhead; }
    // What every :has() says about the element, to find out later whether that has changed.
    [[nodiscard]] QBitArray answersInside(const Element &element) const;
    // How far a change from the one to the other reaches.
    [[nodiscard]] std::optional<Reach> reachOf(const QBitArray &before, const QBitArray &after) const;
    // Whether a state of the element can change how it or another one looks.
    [[nodiscard]] bool hasStateRules(const Element &element) const;
    // Whether it can change how elements inside or after it look, as in ".card:hover .title".
    [[nodiscard]] bool hasStateRulesForOthers(const Element &element) const;
    // The same for those after it only, as in "input:focus + .hint".
    [[nodiscard]] bool hasStateRulesForSiblings(const Element &element) const;
    // Whether its look or that of its children can change when a child comes or goes, apart from :has().
    [[nodiscard]] bool dependsOnChildren(const Element &element) const;
    // Whether other classes or another id of the element can change how elements after it look, as in ".on + .hint".
    // These are the ones it has and the ones it had.
    [[nodiscard]] bool matterToSiblings(const Element &element, const QStringList &classes,
                                        const QStringList &ids) const;
    // Whether the element can have this generated box, in some state or at some width.
    [[nodiscard]] bool hasGeneratedBox(const Element &element, QStringView name) const;
    [[nodiscard]] QList<Keyframe> keyframes(const QString &name) const { return m_keyframes.value(name); }
    // In the order in which they were added.
    [[nodiscard]] const QList<FontFaceRule> &fontFaces() const { return m_fontFaces; }

private:
    friend class StyleSheetParser;

    // Finds the rules that can apply to an element without looking at all of them. Each is in one place, by the first
    // of these that its last part asks for.
    struct RuleIndex
    {
        QHash<QString, QList<qsizetype>> byId;
        QHash<QString, QList<qsizetype>> byClass;
        QHash<QString, QList<qsizetype>> byTag;
        QList<qsizetype> others;
    };

    // A part of a selector with :has() in it.
    struct InsideTest
    {
        SelectorPart part;
        Reach reach = Reach::Itself;
    };

    void indexRules();
    void rankLayers();
    void addInsideTests(const QList<SelectorPart> &parts, Reach reachOfLast);
    // Weakest first. Everything else about the element still has to be compared.
    [[nodiscard]] QList<qsizetype> possibleRules(const Element &element, QStringView generatedBox) const;
    void takeBack(Declarations &declarations, const QList<qsizetype> &rules) const;

    QList<Rule> m_rules;
    // The keys are the names of the generated boxes.
    QHash<QString, RuleIndex> m_index;
    // The places of those that ask for a state somewhere.
    QList<qsizetype> m_stateRules;
    // The same for those that look from one element to another beside it.
    QList<qsizetype> m_siblingRules;
    // Parts of selectors with :first-child, "+" and the like, and those with :empty.
    std::vector<SelectorPart> m_placeTests;
    std::vector<SelectorPart> m_contentTests;
    std::vector<InsideTest> m_insideTests;
    bool m_looksAhead = false;
    bool m_hasContainerRules = false;
    // Their full names, in the order in which they were mentioned.
    QStringList m_layers;
    QHash<QString, QList<Keyframe>> m_keyframes;
    QList<FontFaceRule> m_fontFaces;
};

// Or the first piece that is not a declaration.
[[nodiscard]] std::expected<DeclarationBlock, QString> parseDeclarations(const QString &source);

} // namespace ao::ui
