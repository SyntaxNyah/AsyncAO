// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/releasenotes.h"

#include <QTextBlock>
#include <QTextDocument>
#include <QTextList>

namespace ao::app {

QList<NoteBlock> readNotes(const QString &markdown)
{
    constexpr qsizetype mostBlocks = 200;
    QTextDocument document;
    document.setUndoRedoEnabled(false);
    // Without HTML, as it could ask for pictures.
    QTextDocument::MarkdownFeatures features(QTextDocument::MarkdownDialectGitHub);
    features.setFlag(QTextDocument::MarkdownNoHTML);
    document.setMarkdown(markdown, features);
    QList<NoteBlock> blocks;
    for (QTextBlock block = document.begin(); block.isValid() && blocks.size() < mostBlocks; block = block.next()) {
        // A picture leaves a character in its place.
        const QString text = block.text().remove(QChar::ObjectReplacementCharacter).simplified();
        if (text.isEmpty()) {
            continue;
        }
        NoteBlock::Kind kind = NoteBlock::Kind::Paragraph;
        if (block.blockFormat().headingLevel() > 0) {
            kind = NoteBlock::Kind::Heading;
        } else if (block.textList() != nullptr) {
            kind = NoteBlock::Kind::Item;
        }
        blocks.append({.kind = kind, .text = text});
    }
    return blocks;
}

} // namespace ao::app
