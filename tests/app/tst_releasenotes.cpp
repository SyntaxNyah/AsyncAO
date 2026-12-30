// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/releasenotes.h"

#include <QElapsedTimer>
#include <QRandomGenerator>
#include <QTest>

using namespace Qt::StringLiterals;
using ao::app::NoteBlock;
using ao::app::readNotes;

class ReleaseNotesTest : public QObject
{
    Q_OBJECT

private Q_SLOTS:
    void headingsAndItemsAreKept();
    void marksAreLeftOut();
    void theyAreCapped();
    void damagedNotesDoNoHarm();
    void deepNotesDoNoHarm_data();
    void deepNotesDoNoHarm();
};

void ReleaseNotesTest::headingsAndItemsAreKept()
{
    const auto blocks = readNotes(u"## New\r\n\r\n- one **bold**\r\n  and more\r\n* two\n\n12. twelve\n\nA `line`\n"
                                  "goes on.\n\n#4 is no heading\n"_s);

    const QList<NoteBlock> expected{
        {.kind = NoteBlock::Kind::Heading, .text = u"New"_s},
        {.kind = NoteBlock::Kind::Item, .text = u"one bold and more"_s},
        {.kind = NoteBlock::Kind::Item, .text = u"two"_s},
        {.kind = NoteBlock::Kind::Item, .text = u"twelve"_s},
        {.kind = NoteBlock::Kind::Paragraph, .text = u"A line goes on."_s},
        {.kind = NoteBlock::Kind::Paragraph, .text = u"#4 is no heading"_s},
    };
    QCOMPARE(blocks, expected);
}

void ReleaseNotesTest::marksAreLeftOut()
{
    const auto blocks
        = readNotes(u"See [the guide](https://a.example/guide).\n\n![a picture](https://a.example/a.png)\n\n"
                    "By *somebody*, <img src=\"https://a.example/b.png\"> and a_file_name\n"_s);
    QCOMPARE(blocks.size(), 2);
    QCOMPARE(blocks.at(0).text, u"See the guide."_s);
    QVERIFY(blocks.at(1).text.startsWith(u"By somebody,"));
    QVERIFY(blocks.at(1).text.endsWith(u"and a_file_name"));
}

void ReleaseNotesTest::theyAreCapped()
{
    QCOMPARE(readNotes(u"- item\n"_s.repeated(1000)).size(), 200);
}

void ReleaseNotesTest::damagedNotesDoNoHarm()
{
    constexpr quint32 seed = 20261225;
    constexpr int rounds = 1000;
    QRandomGenerator random(seed);
    const QString notes
        = u"# Title\n\n- item\n  - deeper\ntext **bold**\n1. one\n\n|a|b|\n|-|-|\n|1|2|\n\n```\ncode\n```\n"_s;
    for (int round = 0; round < rounds; ++round) {
        QString damaged = notes;
        for (int i = 0; i < 4; ++i) {
            damaged[random.bounded(damaged.size())] = notes.at(random.bounded(notes.size()));
        }
        QVERIFY(readNotes(damaged).size() <= 200);
    }
}

void ReleaseNotesTest::deepNotesDoNoHarm_data()
{
    QTest::addColumn<QString>("part");
    QTest::newRow("quotes") << u"> "_s;
    QTest::newRow("lists") << u"- "_s;
    QTest::newRow("brackets") << u"["_s;
    QTest::newRow("stars") << u"*a "_s;
    QTest::newRow("backquotes") << u"`a"_s;
    QTest::newRow("cells") << u"|-"_s;
}

void ReleaseNotesTest::deepNotesDoNoHarm()
{
    QFETCH(const QString, part);
    // The longest that the updater takes.
    constexpr qsizetype longest = qsizetype{64} * 1024;
    QElapsedTimer timer;
    timer.start();
    QVERIFY(readNotes(part.repeated(longest / part.size()) + u"x"_s).size() <= 200);
    // Far more than it takes, as sanitizers make it slow.
    QVERIFY2(timer.elapsed() < 10000, qPrintable(QString::number(timer.elapsed())));
}

QTEST_MAIN(ReleaseNotesTest)
#include "tst_releasenotes.moc"
