#include "app/servertext.h"

#include <QCoreApplication>
#include <QLocale>
#include <QStringList>
#include <QUrl>

namespace ao::app {

using namespace Qt::StringLiterals;

namespace {

// A word with a link in it, such as "(https://example.org)."
struct LinkedWord
{
    QString before;
    QString address;
    QString after;
};

LinkedWord splitWord(const QString &word)
{
    constexpr QStringView wraps = u"()[]<>\"'";
    constexpr QStringView tails = u"()[]<>\"'.,;!?";
    qsizetype start = 0;
    qsizetype end = word.size();
    while (start < end && wraps.contains(word.at(start))) {
        ++start;
    }
    while (end > start && tails.contains(word.at(end - 1))) {
        --end;
    }
    const QString inner = word.sliced(start, end - start);
    const bool isLink = inner.startsWith(u"http://") || inner.startsWith(u"https://") || inner.startsWith(u"www.");
    if (!isLink) {
        return {.before = word, .address = {}, .after = {}};
    }
    return {.before = word.first(start), .address = inner, .after = word.sliced(end)};
}

QUrl urlOf(const QString &address)
{
    const bool hasScheme = address.startsWith(u"http://") || address.startsWith(u"https://");
    return QUrl(hasScheme ? address : u"https://"_s + address);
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
    const QStringList all = spaced.split(u'\n');
    for (const QString &line : all) {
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
        const QStringList all = sentence.split(u' ', Qt::SkipEmptyParts);
        for (const QString &word : all) {
            const LinkedWord parts = splitWord(word);
            if (parts.address.isEmpty()) {
                words.append(word);
                others.append(word);
                continue;
            }
            QString host = urlOf(parts.address).host();
            constexpr QStringView commonStart = u"www.";
            if (host.startsWith(commonStart)) {
                host = host.sliced(commonStart.size());
            }
            words.append(parts.before + host + parts.after);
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
        const QStringList all = line.split(u' ', Qt::SkipEmptyParts);
        for (const QString &word : all) {
            const QUrl url = urlOf(splitWord(word).address);
            const bool isLink = url.isValid() && !url.host().isEmpty();
            words.append({.text = word, .link = isLink ? url.toString() : QString(), .startsLine = startsLine});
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
