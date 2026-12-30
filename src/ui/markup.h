// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "ui/condition.h"
#include "ui/loaderror.h"
#include "ui/state.h"

#include <QHash>
#include <QString>
#include <QStringList>

#include <expected>
#include <memory>
#include <optional>
#include <vector>

namespace ao::ui {

// Where an element stands among the elements of its parent, counted from 1.
struct SiblingPosition
{
    int index = 1;
    int fromEnd = 1;
    // Its position among the siblings with the same tag, from 1.
    int ofType = 1;
    int ofTypeFromEnd = 1;
    // The element before it, so that walking back does not search the list each time.
    const struct Element *previous = nullptr;
};

// The entry of a <repeat> that an element shows.
struct RepeatEntry
{
    // The <repeat> in the theme.
    const struct Element *repeat = nullptr;
    // Its name in the theme with a dot, such as "c.".
    QString prefix;
    // The name of the list in the model.
    QString list;
    QHash<QString, QString> values;
    // The entry of the <repeat> around this one.
    std::shared_ptr<RepeatEntry> around;
};

// One element of a theme's markup, or a piece of text when the tag is empty.
struct Element
{
    QString tag;
    QString id;
    QStringList classes;
    QHash<QString, QString> attributes;
    // The if= attribute, read once the theme is loaded.
    std::optional<Condition> condition;
    QString text;
    // The text before spaces and line breaks were run together, for white-space that keeps them.
    QString asWritten;
    // Whether there are spaces between it and what is before it, and between its end and what is inside it.
    bool followsSpace = false;
    bool endsInSpace = false;
    int line = 0;
    // Changes while the element is on screen.
    States states;
    // What it was filled in from, to find it again when the values have changed.
    const Element *source = nullptr;
    Element *parent = nullptr;
    // The innermost one, if any.
    std::shared_ptr<RepeatEntry> entry;
    // With the attribute "lazy": its children are only filled in close to the view.
    bool isUnfilled = false;
    // Stands for everything that a <repeat> makes, until it is known which of its entries are new.
    bool isOutline = false;
    std::vector<std::unique_ptr<Element>> children;

    [[nodiscard]] bool isText() const { return tag.isEmpty(); }
    Element &append(std::unique_ptr<Element> child);
    Element &insert(std::size_t index, std::unique_ptr<Element> child);
    void insert(std::size_t index, std::vector<std::unique_ptr<Element>> added);
    // The indexes go up.
    [[nodiscard]] std::vector<std::unique_ptr<Element>> takeChildren(const std::vector<std::size_t> &indexes);
    // Of an element with a parent. All siblings are counted at once, and again after the children change.
    [[nodiscard]] const SiblingPosition &siblingPosition() const;

private:
    // Changes with every insertion and removal, which makes the positions of the children stale.
    unsigned m_childrenRevision = 1;
    mutable unsigned m_positionRevision = 0;
    mutable SiblingPosition m_position;
};

// What picking an <option> gives: its value=, or else the text in it.
[[nodiscard]] QString optionValue(const Element &option);

// Everything that works through elements calls itself for those inside, and the stack has an end.
constexpr int deepestElement = 100;

// The result is an element without a tag name that holds everything in the file.
[[nodiscard]] std::expected<std::unique_ptr<Element>, LoadError> parseMarkup(const QString &file,
                                                                             const QString &source);

} // namespace ao::ui
