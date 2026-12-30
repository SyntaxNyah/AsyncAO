// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "courtroomserver.h"
#include "input.h"

#include <QRegularExpression>
#include <QTest>

using namespace Qt::StringLiterals;
using ao::app::stubs::CourtroomTest;
using ao::app::stubs::picture;

class PositionPartTest : public CourtroomTest
{
    Q_OBJECT

private Q_SLOTS:
    void initTestCase() { loadDefaultTheme(); }
    void cleanup() { leave(); }

    void theBackgroundSaysWhichThereAre();
    void theServerCanSayWhichThereAre();
    void theNextOneComesAfterTheLast();
    void theServerHearsOnlyOfTheLastOne();
    void thePlayerCanGoBack();
    void aPositionCanBeNamed();
    void theServerMovesThePlayer();
    void theServerIsToldAtOnce();
    void aNewBackgroundHasOtherPlaces();
    void thePanelsKeepTheirRoom();

private:
    // As Phoenix, who usually stands at "def".
    void play();
    void openList();
    [[nodiscard]] QStringList names() const;
    // The position in the next message.
    [[nodiscard]] QString sent();
};

void PositionPartTest::play()
{
    enter();
    send(u"PV#1#CID#0#%"_s);
    QTRY_COMPARE(text(u"position"_s), u"def"_s);
}

void PositionPartTest::openList()
{
    click(u"position"_s);
    QTRY_VERIFY(text(u"position.searching"_s).isEmpty());
    m_screen->ensurePolished();
}

QStringList PositionPartTest::names() const
{
    QStringList names;
    const auto entries = m_page->model().lists.value(u"position.list"_s);
    for (const auto &entry : entries) {
        names.append(entry.value(u"name"_s) + (entry.value(u"on"_s).isEmpty() ? QString() : u"!"_s));
    }
    return names;
}

QString PositionPartTest::sent()
{
    constexpr qsizetype position = 5;
    m_received->clear();
    m_courtroom->write(u"Hello"_s);
    m_courtroom->say();
    if (!QTest::qWaitFor([this] { return !lastSaid().isEmpty(); })) {
        return u"nothing"_s;
    }
    return lastSaid().value(position);
}

void PositionPartTest::theBackgroundSaysWhichThereAre()
{
    play();
    m_web->serve(u"/base/background/hall/defenseempty.png"_s, picture(Qt::blue));
    m_web->serve(u"/base/background/hall/wit.png"_s, picture(Qt::red));
    m_web->serve(u"/base/background/hall/roof.png"_s, picture(Qt::red));
    m_web->serve(u"/base/background/hall/design.ini"_s, "positions=roof, cellar\n");
    send(u"BN#hall#%"_s);
    QTRY_VERIFY(m_courtroom->stage().backgroundFile().positions().contains(u"roof"_s));
    QVERIFY(names().isEmpty());
    openList();
    // There is no picture of the cellar, and none for the prosecution.
    QCOMPARE(names(), (QStringList{u"def!"_s, u"wit"_s, u"roof"_s}));
    QVERIFY(m_page->model()
                .lists.value(u"position.list"_s)
                .constFirst()
                .value(u"picture"_s)
                .endsWith(u"/background/hall/defenseempty"));

    click(u"position-roof"_s);
    QCOMPARE(text(u"position"_s), u"roof"_s);
    QVERIFY(text(u"position.open"_s).isEmpty());
    QCOMPARE(sent(), u"roof"_s);
}

void PositionPartTest::theServerCanSayWhichThereAre()
{
    play();
    send(u"SD#def*balcony**:*def#%"_s);
    QTRY_COMPARE(m_room->positions().size(), 3);
    openList();
    QCOMPARE(names(), (QStringList{u"def!"_s, u"balcony"_s, u":"_s}));
    // Until the background is another one.
    send(u"BN#court#%"_s);
    QTRY_VERIFY(m_room->positions().isEmpty());
}

void PositionPartTest::theNextOneComesAfterTheLast()
{
    play();
    m_web->serve(u"/base/background/hall/defenseempty.png"_s, picture(Qt::blue));
    m_web->serve(u"/base/background/hall/wit.png"_s, picture(Qt::red));
    send(u"BN#hall#%"_s);
    QTRY_COMPARE(m_room->background().name, u"hall"_s);
    // Nobody has asked yet which there are.
    Q_EMIT m_screen->actionRequested(written(u"position.next"_s));
    QTRY_COMPARE(text(u"position"_s), u"wit"_s);
    Q_EMIT m_screen->actionRequested(written(u"position.next"_s));
    QTRY_COMPARE(text(u"position"_s), u"def"_s);
}

void PositionPartTest::theServerHearsOnlyOfTheLastOne()
{
    play();
    send(u"SD#def*wit*jud#%"_s);
    QTRY_COMPARE(m_room->positions().size(), 3);
    m_courtroom->setOocName(u"Nick"_s);
    m_received->clear();
    const auto go = [this](const QString &action) { Q_EMIT m_screen->actionRequested(written(action)); };
    for (int round = 0; round < 20; ++round) {
        go(u"position.next"_s);
    }
    go(u"position.previous"_s);
    QTRY_COMPARE(text(u"position"_s), u"wit"_s);
    go(u"position.previous"_s);
    go(u"position.previous"_s);
    QCOMPARE(text(u"position"_s), u"jud"_s);
    QTRY_COMPARE(m_received->size(), 1);
    // Nothing follows.
    QTest::qWait(700);
    QCOMPARE(m_received->size(), 1);
    QCOMPARE(m_received->constFirst().constFirst().toString(), u"CT#Nick#/pos jud#%"_s);
}

void PositionPartTest::thePlayerCanGoBack()
{
    play();
    openList();
    QVERIFY(m_screen->item(u"position-usual"_s) == nullptr);
    m_courtroom->setPosition(u"jud"_s);
    m_screen->ensurePolished();
    QVERIFY(m_courtroom->isJudge());
    click(u"position-usual"_s);
    QCOMPARE(text(u"position"_s), u"def"_s);
    QVERIFY(!m_courtroom->isJudge());
}

void PositionPartTest::aPositionCanBeNamed()
{
    play();
    Q_EMIT m_screen->actionRequested(written(u"position.use( hld )"_s));
    QCOMPARE(text(u"position"_s), u"hld"_s);
    QCOMPARE(sent(), u"hld"_s);
}

void PositionPartTest::theServerMovesThePlayer()
{
    play();
    send(u"SP#pro#%"_s);
    QTRY_COMPARE(text(u"position"_s), u"pro"_s);
    QCOMPARE(sent(), u"pro"_s);
    send(u"BN#court#wit#%"_s);
    QTRY_COMPARE(text(u"position"_s), u"wit"_s);
    // Another character stands where it usually does.
    send(u"PV#1#CID#1#%"_s);
    QTRY_VERIFY(text(u"position.changed"_s).isEmpty());
}

void PositionPartTest::theServerIsToldAtOnce()
{
    const auto commands = [this] {
        QStringList texts;
        for (const QList<QVariant> &frame : std::as_const(*m_received)) {
            if (const QString text = frame.constFirst().toString(); text.startsWith(u"CT#")) {
                texts.append(text);
            }
        }
        return texts;
    };
    play();
    m_web->serve(u"/base/background/hall/wit.png"_s, picture(Qt::red));
    send(u"BN#hall#%"_s);
    QTRY_COMPARE(m_room->background().name, u"hall"_s);
    m_courtroom->setOocName(u"Nick"_s);
    openList();
    QTRY_VERIFY(m_screen->item(u"position-wit"_s) != nullptr);
    m_received->clear();
    click(u"position-wit"_s);
    QTRY_COMPARE(commands(), QStringList{u"CT#Nick#/pos wit#%"_s});
    // The server can have another one, so the same one again counts as well.
    openList();
    click(u"position-wit"_s);
    QTRY_COMPARE(commands().size(), 2);

    // The server knows where it has moved the player itself.
    send(u"SP#pro#%"_s);
    QTRY_COMPARE(text(u"position"_s), u"pro"_s);
    m_courtroom->setOocName({});
    m_received->clear();
    openList();
    click(u"position-usual"_s);
    QTRY_COMPARE(commands().size(), 1);
    // Servers want a name.
    static const QRegularExpression named(u"^CT#AsyncAO\\d+#/pos def#%$"_s);
    QVERIFY2(named.match(commands().constFirst()).hasMatch(), qPrintable(commands().constFirst()));
}

void PositionPartTest::aNewBackgroundHasOtherPlaces()
{
    play();
    openList();
    QCOMPARE(names(), QStringList{u"def!"_s});
    m_web->serve(u"/base/background/beach/jud.png"_s, picture(Qt::yellow));
    send(u"BN#beach#%"_s);
    QTRY_VERIFY(text(u"position.open"_s).isEmpty());
    openList();
    QTRY_COMPARE(names(), QStringList{u"jud"_s});
}

// The judge's buttons come and go above them.
void PositionPartTest::thePanelsKeepTheirRoom()
{
    enter();
    // They nearly fill the side of this window when nothing limits them.
    constexpr int emotes = 66;
    constexpr QSize window(1920, 1040);
    QByteArray character = "[Emotions]\nnumber=" + QByteArray::number(emotes) + '\n';
    for (int i = 1; i <= emotes; ++i) {
        character += QByteArray::number(i) + "=Emote#-#normal#0#1\n";
    }
    m_web->serve(u"/base/characters/phoenix/char.ini"_s, character);
    m_web->serve(u"/base/background/hall/judgestand.png"_s, picture(Qt::blue));
    m_web->serve(u"/base/background/hall/witnessempty.png"_s, picture(Qt::red));
    send(u"PV#1#CID#0#%"_s);
    send(u"BN#hall#%"_s);
    QTRY_COMPARE(m_room->background().name, u"hall"_s);
    m_window->resize(window);
    m_screen->setSize(window);
    const auto part = [this] {
        m_screen->ensurePolished();
        const auto *panels = m_screen->item(u"tabbed"_s);
        return panels->height() / panels->parentItem()->height();
    };
    constexpr double enough = 0.4;
    QTRY_VERIFY(m_screen->item(u"emote-65"_s) != nullptr);
    QVERIFY2(part() > enough, qPrintable(QString::number(part())));
    for (const QString &position : {u"jud"_s, u"wit"_s}) {
        openList();
        click(u"position-"_s + position);
        QTRY_COMPARE(text(u"position"_s), position);
        QVERIFY2(part() > enough, qPrintable(QString::number(part())));
    }
}

QTEST_MAIN(PositionPartTest)

#include "tst_positionpart.moc"
