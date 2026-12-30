// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "ui/theme.h"

#include <QDir>
#include <QDirIterator>
#include <QFile>
#include <QFileInfo>
#include <QRegularExpression>
#include <QTest>

// The examples in the guide for those who make themes.
namespace ao::app::stubs {

using namespace Qt::StringLiterals;

// With the line ends of the guide, which Git changes in other files on Windows.
inline QString read(const QString &path)
{
    QFile file(path);
    return file.open(QIODevice::ReadOnly) ? QString::fromUtf8(file.readAll()).replace(u"\r\n"_s, u"\n"_s) : QString();
}

inline QString guide()
{
    return read(u":/themes/default/README.md"_s);
}

inline bool write(const QString &path, const QString &text)
{
    QFile file(path);
    return QDir().mkpath(QFileInfo(path).path()) && file.open(QIODevice::WriteOnly) && file.write(text.toUtf8()) != -1;
}

// Does what an example says with the files of a theme: a block is a whole file, belongs under or in place of a line, or
// is cut out of the file.
inline void applyExample(const QString &example, const QString &folder)
{
    static const QRegularExpression block(
        uR"re((?:^|\. )`([^`\n]+)`(?:, (under|in place of) `([^`\n]+)`|, (without))?:[^\n]*\n\n```\w+\n(.*?)^```$)re"_s,
        QRegularExpression::MultilineOption | QRegularExpression::DotMatchesEverythingOption);
    int count = 0;
    for (const QRegularExpressionMatch &match : block.globalMatch(example)) {
        ++count;
        const QString path = folder + u'/' + match.captured(1);
        const QString place = match.captured(2);
        const QString line = match.captured(3);
        QString text = match.captured(5);
        if (!match.captured(4).isEmpty()) {
            QString file = read(path);
            QVERIFY2(file.count(text) == 1, qPrintable(text));
            text = file.remove(text);
        } else if (!place.isEmpty()) {
            QString file = read(path);
            QVERIFY2(file.count(line) == 1, qPrintable(line));
            text = file.replace(line, place == u"under"_s ? line + u'\n' + text : text);
        }
        QVERIFY2(write(path, text), qPrintable(path));
    }
    QCOMPARE(count, example.count(u"\n```\n"_s));
    QVERIFY(count > 0);
}

// The parts of a chapter, each beginning with its title.
inline QStringList partsOfGuide(const QString &chapter)
{
    const QString text = guide();
    const qsizetype start = text.indexOf(u"\n## %1\n"_s.arg(chapter));
    return start < 0 ? QStringList()
                     : text.sliced(start, text.indexOf(u"\n## "_s, start + 1) - start).split(u"\n### "_s).sliced(1);
}

// The files of its pictures.
inline QStringList picturesIn(const QString &text)
{
    static const QRegularExpression picture(uR"re(!\[[^\]]+\]\(([^)]+)\))re"_s);
    QStringList files;
    for (const QRegularExpressionMatch &match : picture.globalMatch(text)) {
        files.append(match.captured(1));
    }
    return files;
}

inline void copyStarter(const QString &folder)
{
    QDirIterator files(u":/themes/starter"_s, QDir::Files, QDirIterator::Subdirectories);
    while (files.hasNext()) {
        const QString file = files.next();
        const QString copy = folder + u'/' + file.sliced(u":/themes/starter/"_s.size());
        QVERIFY(QDir().mkpath(QFileInfo(copy).path()) && QFile::copy(file, copy));
        QVERIFY(QFile::setPermissions(copy, QFile::ReadOwner | QFile::WriteOwner));
    }
}

// A theme of its own, or a copy of Starter with what the example says.
inline void makeExample(const QString &example, const QString &folder)
{
    if (!example.contains(u"\n`layout.html`:"_s)) {
        copyStarter(folder);
    }
    applyExample(example, folder);
}

// A theme whose screen "snippet" shows the HTML and CSS of a part of the guide, in the styles of Starter.
inline void makeSnippet(const QString &part, const QString &boxes, const QString &folder)
{
    static const QRegularExpression block(uR"re(```(html|css)\n(.*?)```)re"_s,
                                          QRegularExpression::DotMatchesEverythingOption);
    QHash<QString, QString> blocks;
    for (const QRegularExpressionMatch &match : block.globalMatch(part)) {
        blocks[match.captured(1)] += match.captured(2);
    }
    QVERIFY(blocks.contains(u"html"_s) && blocks.contains(u"css"_s));
    copyStarter(folder);
    QVERIFY(
        write(folder + u"/layout.html"_s,
              u"<html><head><title>Snippet</title>"
              "<link rel=\"stylesheet\" href=\"styles/tokens.css\"><link rel=\"stylesheet\" href=\"styles/icons.css\">"
              "<link rel=\"stylesheet\" href=\"styles/controls.css\"><link rel=\"stylesheet\" href=\"snippet.css\">"
              "</head><body><screen name=\"snippet\">%1</screen></body></html>"_s.arg(blocks.value(u"html"_s))));
    QVERIFY(write(folder + u"/snippet.css"_s, u"screen { padding: 12px; }\n"_s + boxes + blocks.value(u"css"_s)));
}

// What the boxes of the chapter "Layout" look like.
inline QString boxesOfLayout()
{
    static const QRegularExpression rule(uR"re(^\.box \{ padding[^\n]+\n)re"_s, QRegularExpression::MultilineOption);
    return rule.match(guide()).captured();
}

} // namespace ao::app::stubs
