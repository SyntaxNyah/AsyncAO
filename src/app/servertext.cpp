// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/servertext.h"

#include "app/links.h"

#include <QCoreApplication>
#include <QLocale>
#include <QStringList>
#include <QUrl>

#include <algorithm>

namespace ao::app {

using namespace Qt::StringLiterals;

namespace {

QString shortHostOf(const QUrl &page)
{
    constexpr QStringView commonStart = u"www.";
    const QString host = page.host();
    return host.startsWith(commonStart) ? host.sliced(commonStart.size()) : host;
}

QStringList sentencesOf(const QString &tidiedText)
{
    QStringList sentences;
    const QStringList lines = tidiedText.split(u'\n');
    for (const QString &line : lines) {
        qsizetype start = 0;
        for (qsizetype i = 0; i + 1 < line.size(); ++i) {
            if (QStringView(u".!?").contains(line.at(i)) && line.at(i + 1) == u' ') {
                sentences.append(line.sliced(start, i + 1 - start));
                start = i + 2;
            }
        }
        sentences.append(line.sliced(start));
    }
    return sentences;
}

QString text(const char *source, int count = -1)
{
    return QCoreApplication::translate("ServerText", source, nullptr, count);
}

} // namespace

QString tidied(const QString &description)
{
    QString spaced = description;
    spaced.replace(u":http://"_s, u": http://"_s).replace(u":https://"_s, u": https://"_s);
    QStringList lines;
    const QStringList allLines = spaced.split(u'\n');
    for (const QString &line : allLines) {
        if (const QString simple = line.simplified(); !simple.isEmpty()) {
            lines.append(simple);
        }
    }
    return lines.join(u'\n');
}

QString onOneLine(const QString &tidiedText)
{
    // Up to this length the words around a link are only its label, like "Our Discord:".
    constexpr qsizetype labelLength = 26;
    QString line;
    const QStringList sentences = sentencesOf(tidiedText);
    for (const QString &sentence : sentences) {
        QStringList words;
        QStringList others;
        const QStringList allWords = sentence.split(u' ', Qt::SkipEmptyParts);
        for (const QString &word : allWords) {
            QString shown;
            bool hasLink = false;
            const QList<TextPiece> pieces = findLinks(word);
            for (const TextPiece &piece : pieces) {
                const bool isLink = !piece.page.isEmpty();
                shown += isLink ? shortHostOf(piece.page) : piece.text;
                hasLink = hasLink || isLink;
            }
            words.append(shown);
            if (!hasLink) {
                others.append(word);
            }
        }
        const bool hasLink = others.size() != words.size();
        const bool isOnlyLabel = hasLink && !line.isEmpty() && others.join(u' ').size() < labelLength;
        if (others.isEmpty() || isOnlyLabel) {
            continue;
        }
        if (!line.isEmpty()) {
            line += QStringView(u".!?:,").contains(line.back()) ? u" "_s : u" · "_s;
        }
        line += words.join(u' ');
    }
    return line;
}

QList<Word> wordsOf(const QString &tidiedText)
{
    QList<Word> words;
    const QStringList lines = tidiedText.split(u'\n');
    for (const QString &line : lines) {
        bool startsLine = !words.isEmpty();
        const QStringList lineWords = line.split(u' ', Qt::SkipEmptyParts);
        for (const QString &word : lineWords) {
            const QList<TextPiece> pieces = findLinks(word);
            const auto link
                = std::ranges::find_if(pieces, [](const TextPiece &piece) { return !piece.page.isEmpty(); });
            words.append({.text = word,
                          .link = link != pieces.end() ? link->page.toString() : QString(),
                          .startsLine = startsLine});
            startsLine = false;
        }
    }
    return words;
}

QString visitedWhen(QDate day, QDate today)
{
    constexpr qint64 week = 7;
    constexpr qint64 mostWeeks = 5;
    const qint64 days = day.daysTo(today);
    if (days <= 0) {
        return text(QT_TRANSLATE_NOOP("ServerText", "today"));
    }
    if (days == 1) {
        return text(QT_TRANSLATE_NOOP("ServerText", "yesterday"));
    }
    if (days < week) {
        return text(QT_TRANSLATE_NOOP("ServerText", "%n days ago"), static_cast<int>(days));
    }
    if (days < 2 * week) {
        return text(QT_TRANSLATE_NOOP("ServerText", "last week"));
    }
    if (days < mostWeeks * week) {
        return text(QT_TRANSLATE_NOOP("ServerText", "%n weeks ago"), static_cast<int>(days / week));
    }
    const QString month = QLocale::c().toString(day, day.year() == today.year() ? u"MMMM" : u"MMMM yyyy");
    return text(QT_TRANSLATE_NOOP("ServerText", "in %1")).arg(month);
}

} // namespace ao::app
