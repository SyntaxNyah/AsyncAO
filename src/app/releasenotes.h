// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include <QList>
#include <QString>

namespace ao::app {

// A piece of the release notes, which are shown as plain text.
struct NoteBlock
{
    enum class Kind {
        Heading,
        Item,
        Paragraph,
    };

    Kind kind = Kind::Paragraph;
    QString text;
    bool operator==(const NoteBlock &) const = default;
};

// GitHub writes them in Markdown.
[[nodiscard]] QList<NoteBlock> readNotes(const QString &markdown);

} // namespace ao::app
