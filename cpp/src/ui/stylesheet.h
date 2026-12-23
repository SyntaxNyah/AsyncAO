#pragma once

#include "ui/loaderror.h"
#include "ui/markup.h"
#include "ui/style.h"

#include <QHash>
#include <QList>
#include <QString>
#include <QStringList>

#include <expected>
#include <optional>

namespace ao::ui {

// How a selector part relates to the one before it.
enum class Combinator {
    Descendant,
    Child,
    NextSibling,
    LaterSibling,
};

// "[type]" or "[type=checkbox]".
struct AttributeTest
{
    QString name;
    // Without one, any value will do.
    std::optional<QString> value;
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
    bool isLastChild = false;
    bool isFirstChild = false;
    Combinator combinator = Combinator::Descendant;
};

struct Rule
{
    QList<SelectorPart> selector;
    // Which generated box this is for, or empty for the element itself.
    QString generatedBox;
    bool isBase = false;
    int specificity = 0;
    std::optional<double> maximumViewportWidth;
    Declarations declarations;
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

// What a rule can style besides the element: ::before and ::after, which show their `content`, and the parts of a
// control.
inline constexpr QStringView beforeBox = u"before";
inline constexpr QStringView afterBox = u"after";
inline constexpr QStringView placeholderBox = u"placeholder";
inline constexpr QStringView thumbBox = u"thumb";
[[nodiscard]] const QStringList &generatedBoxNames();

// A theme's style rules, in the order in which later ones win.
class StyleSheet
{
public:
    [[nodiscard]] std::expected<void, LoadError> add(const QString &file, const QString &source);
    // The rules so far are only for what a theme says nothing about; whatever comes later wins.
    void useAsBase();
    void sortBySpecificity();

    // The rules that apply to an element, or to its generated "before" or "after" box, weakest first.
    [[nodiscard]] QList<qsizetype> matchingRules(const Element &element, double viewportWidth,
                                                 QStringView generatedBox = {}) const;
    [[nodiscard]] Declarations declarationsOf(const QList<qsizetype> &rules) const;
    [[nodiscard]] Declarations declarationsFor(const Element &element, double viewportWidth,
                                               QStringView generatedBox = {}) const
    {
        return declarationsOf(matchingRules(element, viewportWidth, generatedBox));
    }
    // Whether other @media rules apply at the new width.
    [[nodiscard]] bool changesBetween(double oldWidth, double newWidth) const;
    // Whether a state of the element can change how it or another one looks.
    [[nodiscard]] bool hasStateRules(const Element &element) const;
    // Whether it can change how elements inside or after it look, as in ".card:hover .title".
    [[nodiscard]] bool hasStateRulesForOthers(const Element &element) const;
    // Whether the element can have this generated box, in some state or at some width.
    [[nodiscard]] bool hasGeneratedBox(const Element &element, QStringView name) const;
    [[nodiscard]] QList<Keyframe> keyframes(const QString &name) const { return m_keyframes.value(name); }
    // In the order in which they were added.
    [[nodiscard]] const QList<FontFaceRule> &fontFaces() const { return m_fontFaces; }

private:
    friend class StyleSheetParser;

    void findGeneratedBoxRules();

    QList<Rule> m_rules;
    // The places of those that are for generated boxes.
    QList<qsizetype> m_generatedBoxRules;
    QHash<QString, QList<Keyframe>> m_keyframes;
    QList<FontFaceRule> m_fontFaces;
};

// Or the first piece that is not a declaration.
[[nodiscard]] std::expected<Declarations, QString> parseDeclarations(const QString &source);

} // namespace ao::ui
