// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "media/mount.h"

#include <algorithm>

namespace ao::media {

namespace {

constexpr qsizetype longestPath = 1024;
constexpr qsizetype deepestPath = 32;

bool isSafeName(QStringView name)
{
    return !name.isEmpty() && name != u"." && name != u".." && std::ranges::none_of(name, [](QChar c) {
        return c == u'\\' || c == u':' || c.category() == QChar::Other_Control;
    });
}

} // namespace

std::optional<FoldedPath> folded(const QString &path)
{
    if (path.size() > longestPath) {
        return std::nullopt;
    }
    const QList<QStringView> names = QStringView(path).split(u'/');
    if (names.size() > deepestPath || !std::ranges::all_of(names, isSafeName)) {
        return std::nullopt;
    }
    const QString lower = path.toLower();
    const qsizetype slash = lower.lastIndexOf(u'/');
    return FoldedPath{.folder = lower.first(qMax(slash, qsizetype{0})), .name = lower.sliced(slash + 1)};
}

} // namespace ao::media

#include "moc_mount.cpp"
