#include "values/search.h"

#include <algorithm>

namespace ao::values {

Search::Search(const QString &text) : m_text(text.simplified()), m_words(m_text.split(u' ', Qt::SkipEmptyParts)) { }

bool Search::finds(const QString &name) const
{
    return std::ranges::all_of(m_words,
                               [&name](const QString &word) { return name.contains(word, Qt::CaseInsensitive); });
}

qsizetype Search::placeIn(const QString &text) const
{
    for (const QString &word : m_words) {
        if (const qsizetype place = text.indexOf(word, 0, Qt::CaseInsensitive); place >= 0) {
            return place;
        }
    }
    return -1;
}

bool Search::isStartOf(const QString &name) const
{
    return name.startsWith(m_text, Qt::CaseInsensitive);
}

} // namespace ao::values
