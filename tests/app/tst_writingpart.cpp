// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "courtroomserver.h"
#include "input.h"

#include <cstdint>

using namespace Qt::StringLiterals;
using ao::app::stubs::CourtroomTest;

namespace {

const QString allFeatures = u"cccc_ic_support#deskmod#flipping#looping_sfx#additive#effects#custom_blips"_s;

// The places of these in the message to the server.
enum Field : std::uint8_t { Text = 4, Sound = 6, Modifier = 7, Color = 14, Immediate = 18, Additive = 24 };

} // namespace

// The color of the text, how it follows the last one and the preanimation, and what the server allows.
class WritingPartTest : public CourtroomTest
{
    Q_OBJECT

private Q_SLOTS:
    void initTestCase() { loadDefaultTheme(); }
    void cleanup() { leave(); }

    void theWholeTextHasAColor();
    void selectedWordsGetAColor();
    void theFieldShowsTheColors();
    void additiveTextGoesOn();
    void textComesWithThePreanimation();
    void aServerThatKnowsNoneOfIt();
    void theServerCanMute();
    void noticesWaitForThePlayer();

private:
    void play(const QString &features = allFeatures);
    // What the server gets when the player presses Enter.
    [[nodiscard]] QStringList said();
    // The colors in the field: "red 5".
    [[nodiscard]] QStringList colors() const;
};

void WritingPartTest::play(const QString &features)
{
    enter(features);
    send(u"PV#1#CID#0#%"_s);
    QTRY_VERIFY(!m_courtroom->emotes().isEmpty());
    m_screen->ensurePolished();
}

QStringList WritingPartTest::said()
{
    const qsizetype before = m_received->size();
    // Longer than the pause in which a second Enter is the same one.
    QTest::qWait(350);
    Q_EMIT m_screen->actionRequested(written(u"say"_s));
    return QTest::qWaitFor([this, before] { return m_received->size() > before; }) ? lastSaid() : QStringList();
}

QStringList WritingPartTest::colors() const
{
    QStringList all;
    const auto parts = m_page->model().lists.value(u"say.colors"_s);
    for (const auto &part : parts) {
        const QString color = part.value(u"color"_s);
        const QString name = color.startsWith(u"var(--chat-") ? color.sliced(11).section(u',', 0, 0) : color;
        all.append(name + u' ' + part.value(u"length"_s));
    }
    return all;
}

void WritingPartTest::theWholeTextHasAColor()
{
    play();
    m_courtroom->write(u"Hello"_s);
    QCOMPARE(colors(), QStringList());
    click(u"color"_s);
    click(u"color-red"_s);
    QCOMPARE(text(u"color"_s), u"red"_s);
    QCOMPARE(text(u"color.open"_s), QString());
    QCOMPARE(colors(), QStringList{u"red 5"_s});
    QCOMPARE(said().value(Field::Color), u"2"_s);
    // As in AO2-Client it stays for the next one.
    send(u"MS#1#-#Phoenix#normal#Hello#def#1#0#0#0#0#0#0#0#2#Nick#-1#0#0#%"_s);
    QTRY_COMPARE(text(u"say"_s), QString());
    QCOMPARE(text(u"color"_s), u"red"_s);

    Q_EMIT m_screen->actionRequested(written(u"color.pick( Green )"_s));
    QCOMPARE(text(u"color"_s), u"green"_s);
    for (const QString &next : {u"red"_s, u"orange"_s}) {
        Q_EMIT m_screen->actionRequested(written(u"color.next"_s));
        QCOMPARE(text(u"color"_s), next);
    }
    for (const QString &previous : {u"red"_s, u"green"_s, u"white"_s, u"grey"_s}) {
        Q_EMIT m_screen->actionRequested(written(u"color.previous"_s));
        QCOMPARE(text(u"color"_s), previous);
    }
    Q_EMIT m_screen->actionRequested(written(u"color.pick(green)"_s));
    for (const QString &wrong : {u"rainbow"_s, u"mauve"_s, QString()}) {
        Q_EMIT m_screen->actionRequested(written(u"color.pick(%1)"_s.arg(wrong)));
        QCOMPARE(text(u"color"_s), u"green"_s);
    }
}

void WritingPartTest::selectedWordsGetAColor()
{
    play();
    m_screen->focus(u"say"_s);
    QTRY_COMPARE(m_screen->focusedId(), u"say"_s);
    for (const char letter : QByteArray("not guilty")) {
        QTest::keyClick(m_window.get(), letter);
    }
    QTest::keyClick(m_window.get(), Qt::Key_Left, Qt::ControlModifier | Qt::ShiftModifier);
    QCOMPARE(m_courtroom->selectedText(), u"guilty"_s);
    click(u"color"_s);
    QCOMPARE(text(u"color.selected"_s), u"true"_s);
    click(u"color-orange"_s);
    QCOMPARE(text(u"say"_s), u"not |guilty|"_s);
    QCOMPARE(text(u"color"_s), u"white"_s);
    QCOMPARE(colors(), (QStringList{u"inherit 4"_s, u"code 1"_s, u"orange 6"_s, u"code 1"_s}));
    const QStringList message = said();
    QCOMPARE(message.value(Field::Text), u"not |guilty|"_s);
    // The words stay selected, so scrolling gives them the next color.
    Q_EMIT m_screen->actionRequested(written(u"color.previous"_s));
    QCOMPARE(text(u"say"_s), u"not ~guilty~"_s);
    QCOMPARE(text(u"color"_s), u"white"_s);
    QCOMPARE(message.value(Field::Color), u"0"_s);
}

void WritingPartTest::theFieldShowsTheColors()
{
    play();
    m_screen->focus(u"say"_s);
    QTRY_COMPARE(m_screen->focusedId(), u"say"_s);
    const auto has = [this](const QColor &color) {
        const auto *field = m_screen->item(u"say"_s);
        const QImage shown = m_window->grabWindow().copy(field->mapRectToScene(field->boundingRect()).toAlignedRect());
        for (int y = 0; y < shown.height(); ++y) {
            for (int x = 0; x < shown.width(); ++x) {
                if (shown.pixelColor(x, y) == color) {
                    return true;
                }
            }
        }
        return false;
    };
    const QColor red(247, 0, 57);
    const QColor green(0, 247, 0);
    for (const char letter : QByteArray("HH ~HH")) {
        QTest::keyClick(m_window.get(), letter);
    }
    QTRY_VERIFY(has(red));
    QVERIFY(!has(green));
    for (const char letter : QByteArray("~ `HH`")) {
        QTest::keyClick(m_window.get(), letter);
    }
    QTRY_VERIFY(has(green));
    QVERIFY(has(red));
    m_courtroom->write(u"HH HH"_s);
    QTRY_VERIFY(!has(red) && !has(green));
}

void WritingPartTest::additiveTextGoesOn()
{
    play();
    m_courtroom->write(u"and more"_s);
    click(u"additive"_s);
    QCOMPARE(text(u"say"_s), u" and more"_s);
    QCOMPARE(said().value(Field::Additive), u"1"_s);
    send(u"MS#1#-#Phoenix#normal#x#def#1#0#0#0#0#0#0#0#0#Nick#-1#0#0#%"_s);
    QTRY_COMPARE(text(u"say"_s), u" "_s);
    QCOMPARE(text(u"additive"_s), u"true"_s);
    click(u"additive"_s);
    QCOMPARE(said().value(Field::Additive), u"0"_s);
}

void WritingPartTest::textComesWithThePreanimation()
{
    play();
    click(u"immediate"_s);
    QCOMPARE(text(u"immediate"_s), QString());
    click(u"emote-2"_s);
    QStringList message = said();
    QCOMPARE(message.value(Field::Modifier), u"1"_s);
    QCOMPARE(message.value(Field::Immediate), u"0"_s);
    click(u"immediate"_s);
    message = said();
    QCOMPARE(message.value(Field::Modifier), u"0"_s);
    QCOMPARE(message.value(Field::Immediate), u"1"_s);
    QCOMPARE(message.value(Field::Sound), u"sfx-objection"_s);
    click(u"preanimation"_s);
    message = said();
    QCOMPARE(message.value(Field::Immediate), u"0"_s);
    QCOMPARE(message.value(Field::Sound), u"1"_s);
}

void WritingPartTest::aServerThatKnowsNoneOfIt()
{
    play(u"deskmod"_s);
    m_courtroom->setAdditive(true);
    m_courtroom->setImmediate(true);
    m_courtroom->setPlaysPreanimation(true);
    m_screen->ensurePolished();
    QVERIFY(m_screen->item(u"additive"_s) == nullptr);
    QVERIFY(m_screen->item(u"immediate"_s) == nullptr);
    QCOMPARE(said().value(Field::Modifier), u"1"_s);
}

void WritingPartTest::theServerCanMute()
{
    play();
    m_courtroom->write(u"Hello"_s);
    send(u"MU#0#%"_s);
    QTRY_COMPARE(text(u"muted"_s), u"true"_s);
    m_screen->ensurePolished();
    QVERIFY(m_screen->item(u"muted"_s) != nullptr);
    const qsizetype before = m_received->size();
    m_courtroom->say();
    m_courtroom->playSong(u"a.mp3"_s);
    m_courtroom->stopSong({});
    m_courtroom->announce(ao2::RTAnimation::guilty);
    QTest::qWait(100);
    QCOMPARE(m_received->size(), before);

    send(u"UM#0#%"_s);
    QTRY_COMPARE(text(u"muted"_s), QString());
    QTRY_COMPARE(m_screen->focusedId(), u"say"_s);
    QCOMPARE(said().value(Field::Text), u"Hello"_s);
}

void WritingPartTest::noticesWaitForThePlayer()
{
    play();
    const QSignalSpy calls(m_courtroom.get(), &ao::app::Courtroom::playerCalled);
    send(u"BB#Welcome!#%"_s);
    send(u"BB#The court is closed at six.#%"_s);
    QTRY_COMPARE(m_courtroom->notices().size(), 2);
    QCOMPARE(calls.size(), 2);
    QCOMPARE(text(u"notice"_s), u"Welcome!"_s);
    click(u"notice-close"_s);
    QCOMPARE(text(u"notice"_s), u"The court is closed at six."_s);
    click(u"notice-close"_s);
    m_screen->ensurePolished();
    QVERIFY(m_screen->item(u"notice"_s) == nullptr);
}

QTEST_MAIN(WritingPartTest)

#include "tst_writingpart.moc"
