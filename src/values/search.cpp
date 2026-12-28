// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "values/search.h"

#include <algorithm>

namespace ao::values {

Search::Search(const QString &text) : m_text(text.simplified()), m_words(m_text.split(u' ', Qt::SkipEmptyParts)) { }

bool Search::finds(const QString &name) const
{
    return std::ranges::all_of(m_words,
                               [&name](const QString &word) { return name.contains(word, Qt::CaseInsensitive); });
}

qsizetype Search::indexIn(const QString &text) const
{
    for (const QString &word : m_words) {
        if (const qsizetype index = text.indexOf(word, 0, Qt::CaseInsensitive); index >= 0) {
            return index;
        }
    }
    return -1;
}

bool Search::isStartOf(const QString &name) const
{
    return name.startsWith(m_text, Qt::CaseInsensitive);
}

} // namespace ao::values
