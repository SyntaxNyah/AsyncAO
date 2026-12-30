// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include <QByteArray>
#include <QHash>
#include <QString>
#include <QStringList>

#include <expected>

namespace ao::media {

// What a file is, which decides the formats it can have.
enum class Group {
    // The name already says it all, as for char.ini or a song.
    Exact,
    CharacterIcon,
    Sprite,
    EmoteButton,
    Background,
    // Everything else that is a picture.
    Picture,
    Sound,
    Blip,
};

inline size_t qHash(Group group, size_t seed = 0) noexcept
{
    return ::qHash(static_cast<int>(group), seed);
}

// The file that lists a server's formats, next to its characters folder.
inline constexpr QLatin1StringView formatListName{"extensions.json"};

using FormatLists = QHash<Group, QStringList>;

// Reads an extensions.json. What it does not know is left out.
[[nodiscard]] std::expected<FormatLists, QString> parseFormatLists(const QByteArray &json);

// Every format of a group, best first, with the dot. An exact name has one: nothing.
[[nodiscard]] QStringList everyFormat(Group group);

// The formats of one server.
class Formats
{
public:
    // Those the server lists, as it lists them. For a group it does not list: every format, those that were found most
    // often on the server first.
    [[nodiscard]] QStringList of(Group group) const;

    void setLists(const FormatLists &lists) { m_lists = lists; }
    void countFound(Group group, const QString &format) { ++m_found[group][format]; }

private:
    FormatLists m_lists;
    QHash<Group, QHash<QString, int>> m_found;
};

} // namespace ao::media
