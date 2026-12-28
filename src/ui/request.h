// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "ui/markup.h"

#include <QList>
#include <QString>

#include <optional>
#include <utility>

namespace ao::ui {

// The entries of a list that the program puts into the model, by one of their values. A list that ends in a dot stands
// for all whose names start like that, such as "log.".
struct AllowedList
{
    // NOLINTNEXTLINE(google-explicit-constructor): lists of them are written as {{list, key}, {list}}.
    AllowedList(QString from, QString by = QStringLiteral("id")) : list(std::move(from)), key(std::move(by)) { }

    QString list;
    QString key;
};

// What comes from a page to the program. It is never a text that the theme has put together from values, because the
// theme could choose one that nobody else may see: it is a word of the theme's own file, the value of an entry that
// says from which list it is, or what the player wrote.
class Argument
{
public:
    Argument() = default;
    [[nodiscard]] static Argument ofPlayer(const QString &text);
    // As written in the theme for this element, such as "wit" or "{p.name}"; nothing for anything put together.
    [[nodiscard]] static std::optional<Argument> writtenFor(const Element &element, const QString &written);
    // Whether it is one of these, inside every <repeat> with one of the names in as=.
    [[nodiscard]] static bool isAllowed(const QString &written, const QStringList &repeats);

    [[nodiscard]] bool isEmpty() const { return m_text.isEmpty(); }
    // The text wherever it comes from, only for showing it on the page or in messages.
    [[nodiscard]] const QString &shown() const { return m_text; }
    // A word, or what the player wrote; nothing for the value of an entry.
    [[nodiscard]] std::optional<QString> text() const;
    // Only what the player wrote, or empty.
    [[nodiscard]] std::optional<QString> playerText() const;
    // Only the value of an entry that is offered.
    [[nodiscard]] std::optional<QString> entryOf(const QList<AllowedList> &offers) const;
    bool operator==(const Argument &) const = default;

private:
    enum class Source { Theme, Entry, Player };

    Source m_source = Source::Theme;
    QString m_text;
    QString m_list;
    QString m_key;
};

// An action that the player asks for, by a click or a key.
class Request
{
public:
    Request() = default;
    // From an attribute such as on-click="join({row.id})"; nothing when it has none, or one that is not allowed.
    [[nodiscard]] static std::optional<Request> writtenFor(const Element &element, const QString &attribute);
    // One that the player has chosen, such as "judge.defense(1)", or "say" with a text for it.
    [[nodiscard]] static Request ofPlayer(const QString &action, const QString &text = {});

    [[nodiscard]] const QString &name() const { return m_name; }
    [[nodiscard]] const Argument &argument() const { return m_argument; }

private:
    QString m_name;
    Argument m_argument;
};

// "press(3)" in its two parts.
struct ActionText
{
    QString name;
    QString argument;
};
[[nodiscard]] ActionText parseAction(const QString &text);

// The attribute as it stands in the theme; empty when it has a {value} in it.
[[nodiscard]] QString wordFor(const Element &element, const QString &attribute);

} // namespace ao::ui
