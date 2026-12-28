// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "courtroom/soundlist.h"

#include <QRandomGenerator>
#include <QTest>

using namespace Qt::StringLiterals;
using ao::courtroom::ListedSound;
using ao::courtroom::readSoundList;

class SoundListTest : public QObject
{
    Q_OBJECT

private Q_SLOTS:
    void eachLineIsASound();
    void anyFileCanBeRead();
};

void SoundListTest::eachLineIsASound()
{
    const QList<ListedSound> expected{{.sound = u"sfx-stab"_s, .title = u"Stab = 1"_s},
                                      {.sound = u"sfx-squee"_s, .title = u"sfx-squee"_s},
                                      {.sound = u"more/ding"_s, .title = u"more/ding"_s}};
    QCOMPARE(readSoundList("sfx-stab = Stab = 1\r\n\r\nsfx-squee\r\n=nothing\nmore/ding="), expected);
    QCOMPARE(readSoundList({}), QList<ListedSound>());
}

void SoundListTest::anyFileCanBeRead()
{
    constexpr int files = 300;
    constexpr int longest = 200;
    const QByteArray characters("ab =\r\n\0\xff\xc3#", 11);
    QRandomGenerator random(7);
    for (int file = 0; file < files; ++file) {
        QByteArray text;
        for (int i = random.bounded(longest); i > 0; --i) {
            text += characters.at(random.bounded(static_cast<int>(characters.size())));
        }
        const QList<ListedSound> sounds = readSoundList(text);
        for (const ListedSound &sound : sounds) {
            QVERIFY(!sound.sound.isEmpty() && !sound.title.isEmpty());
        }
    }
}

QTEST_GUILESS_MAIN(SoundListTest)
#include "tst_soundlist.moc"
