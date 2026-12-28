// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include <QString>
#include <QStringList>

namespace ao::values {

// What the player typed to find a name. The words can stand anywhere in the name and in any order, whatever the case.
class Search
{
public:
    Search() = default;
    explicit Search(const QString &text);

    // Then it finds everything.
    [[nodiscard]] bool isEmpty() const { return m_words.isEmpty(); }
    [[nodiscard]] bool finds(const QString &name) const;
    // Where the first of the words stands in it; -1 for none.
    [[nodiscard]] qsizetype indexIn(const QString &text) const;
    // Such names are what the player most likely means, so they come before the others.
    [[nodiscard]] bool isStartOf(const QString &name) const;

private:
    QString m_text;
    QStringList m_words;
};

} // namespace ao::values
