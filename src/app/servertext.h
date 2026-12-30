// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include <QDate>
#include <QList>
#include <QString>

namespace ao::app {

// A word of a server's description. The link is empty for one that is none.
struct Word
{
    QString text;
    QString link;
    bool startsLine = false;
};

// Without extra spaces and empty lines, and with a space between a colon and a link behind it.
[[nodiscard]] QString tidied(const QString &description);

// A tidied description for a single line. Links are only their host, and sentences that hold nothing but a link and
// its label are left out.
[[nodiscard]] QString onOneLine(const QString &tidiedText);

// Only links to web pages count as links.
[[nodiscard]] QList<Word> wordsOf(const QString &tidiedText);

// How long ago a day was, such as "yesterday" or "3 weeks ago".
[[nodiscard]] QString visitedWhen(QDate day, QDate today);

} // namespace ao::app
