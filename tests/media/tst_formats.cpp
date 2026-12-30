// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "media/formats.h"

#include <QRandomGenerator>
#include <QTest>

using namespace Qt::StringLiterals;
using namespace ao::media;

class FormatsTest : public QObject
{
    Q_OBJECT

private Q_SLOTS:
    void aServersListIsUsedAsWritten();
    void whatWasFoundGoesFirst();
    void anExactNameHasNoFormat();
    void whatIsNoList_data();
    void whatIsNoList();
    void damageNeverCrashes();
};

namespace {

constexpr const char *list = R"({"charicon_extensions": [".png"], "emote_extensions": [".GIF", ".webp.animated",
    ".webp.static", ".png", ".exe", 5], "background_extensions": [], "sfx_extensions": [".wav"], "other": 1})";

} // namespace

void FormatsTest::aServersListIsUsedAsWritten()
{
    const auto lists = parseFormatLists(list);
    QVERIFY(lists);
    Formats formats;
    formats.setLists(*lists);
    formats.countFound(Group::Sprite, u".png"_s);

    QCOMPARE(formats.of(Group::CharacterIcon), QStringList{u".png"_s});
    QCOMPARE(formats.of(Group::Sprite), QStringList({u".gif"_s, u".webp"_s, u".png"_s}));
    QCOMPARE(formats.of(Group::Sound), QStringList{u".wav"_s});
    QCOMPARE(formats.of(Group::Background), everyFormat(Group::Background));
}

void FormatsTest::whatWasFoundGoesFirst()
{
    Formats formats;
    formats.countFound(Group::Sprite, u".gif"_s);
    formats.countFound(Group::Sprite, u".png"_s);
    formats.countFound(Group::Sprite, u".png"_s);

    const QStringList order = formats.of(Group::Sprite);
    QCOMPARE(order.first(3), QStringList({u".png"_s, u".gif"_s, u".webp"_s}));
    QCOMPARE(formats.of(Group::Background), everyFormat(Group::Background));
}

void FormatsTest::anExactNameHasNoFormat()
{
    QCOMPARE(Formats().of(Group::Exact), QStringList{QString()});
}

void FormatsTest::whatIsNoList_data()
{
    QTest::addColumn<QByteArray>("json");
    QTest::newRow("empty") << QByteArray();
    QTest::newRow("a page") << QByteArray("<html>not found</html>");
    QTest::newRow("an array") << QByteArray("[]");
}

void FormatsTest::whatIsNoList()
{
    QFETCH(const QByteArray, json);

    QVERIFY(!parseFormatLists(json));
}

void FormatsTest::damageNeverCrashes()
{
    constexpr int rounds = 3000;
    constexpr quint32 seed = 11;
    QRandomGenerator random(seed);
    for (int round = 0; round < rounds; ++round) {
        QByteArray json(list);
        for (int change = random.bounded(1, 6); change > 0; --change) {
            json[random.bounded(json.size())] = static_cast<char>(random.bounded(256));
        }
        if (const auto lists = parseFormatLists(json)) {
            for (const QStringList &formats : *lists) {
                QVERIFY(!formats.isEmpty());
            }
        }
    }
}

QTEST_GUILESS_MAIN(FormatsTest)
#include "tst_formats.moc"
