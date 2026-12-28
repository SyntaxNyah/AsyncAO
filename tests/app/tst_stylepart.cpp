// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "courtroomserver.h"
#include "input.h"

#include <QTest>

using namespace Qt::StringLiterals;
using ao::app::stubs::CourtroomTest;

class StylePartTest : public CourtroomTest
{
    Q_OBJECT

private Q_SLOTS:
    void initTestCase() { loadDefaultTheme(); }
    void cleanup() { leave(); }

    void theChoicesAreSent();
    void colorsAreChosenByTheirHue();
    void theLookStays();
    void aSecondColorNeedsPaint();
    void glitchesKeepTheirColors();
    void theLookCanBeTakenBack();
    void aServerWithoutLooksGetsNone();
    void thePreviewShowsTheCharacterOnTheStage();
    void aWayIsDrawn();
    void onlyTheSelectedWordsMove();
    void badInputDoesNoHarm();

private:
    // As Phoenix, with the panel open.
    void openStyle(const QString &features = u"cccc_ic_support#message_extras"_s);
    void act(const QString &action);
    void change(const QString &name, const QString &value);
    // The packet with the look that went out right before the message.
    [[nodiscard]] QString say();
};

void StylePartTest::openStyle(const QString &features)
{
    enter(features);
    send(u"PV#1#CID#0#%"_s);
    QTRY_VERIFY(!m_courtroom->emotes().isEmpty());
    m_places->put(u"style"_s, ao::app::PanelPlaces::Place::Tab);
    m_places->choose(u"style"_s);
    m_screen->ensurePolished();
}

void StylePartTest::act(const QString &action)
{
    Q_EMIT m_screen->actionRequested(written(action));
    m_screen->ensurePolished();
}

void StylePartTest::change(const QString &name, const QString &value)
{
    Q_EMIT m_screen->valueEdited(name, typed(value));
    m_screen->ensurePolished();
}

QString StylePartTest::say()
{
    m_received->clear();
    m_courtroom->write(u"Hello"_s);
    m_courtroom->say();
    if (!QTest::qWaitFor([this] { return !lastSaid().isEmpty(); })) {
        return u"nothing"_s;
    }
    const QString first = m_received->constFirst().constFirst().toString();
    return first.startsWith(u"MEX") ? first : QString();
}

void StylePartTest::theChoicesAreSent()
{
    openStyle();
    click(u"style-tint-ff8c28"_s);
    QVERIFY(!text(u"look.tint.ff8c28"_s).isEmpty());
    change(u"look.scale"_s, u"70"_s);
    change(u"look.glow"_s, u"true"_s);
    change(u"look.motion"_s, u"sway"_s);
    change(u"look.letters"_s, u"wave"_s);
    QCOMPARE(say(), u"MEX#tint=ff8c28;glow;scale=70;motion=sway#0.5.wave#%"_s);
}

void StylePartTest::colorsAreChosenByTheirHue()
{
    openStyle();
    change(u"look.outline.hue"_s, u"120"_s);
    QCOMPARE(say(), u"MEX#outline=00ff00##%"_s);
}

void StylePartTest::theLookStays()
{
    openStyle();
    change(u"look.spin"_s, u"true"_s);
    change(u"look.letters"_s, u"blink"_s);
    const QString file = m_folder->filePath(u"settings.json"_s);
    QTRY_COMPARE(ao::config::Settings(file).look(), u"spin"_s);
    QTRY_COMPARE(ao::config::Settings(file).letterEffect(), u"blink"_s);
}

void StylePartTest::aSecondColorNeedsPaint()
{
    openStyle();
    QVERIFY(m_screen->item(u"style-split"_s) == nullptr);
    act(u"look.tint(ff4646)"_s);
    change(u"look.paint"_s, u"true"_s);
    QVERIFY(m_screen->item(u"style-split"_s) != nullptr);
    change(u"look.split"_s, u"true"_s);
    act(u"look.split.color(508cff)"_s);
    change(u"look.split.from"_s, u"45"_s);
    QCOMPARE(m_settings->look(), u"tint=ff4646;filter=grayscale;split=45.508cff"_s);
    change(u"look.split.hue"_s, u"120"_s);
    QCOMPARE(m_settings->look(), u"tint=ff4646;filter=grayscale;split=45.00ff00"_s);
    QCOMPARE(text(u"look.split.hue"_s), u"120"_s);
    change(u"look.split"_s, u"false"_s);
    QCOMPARE(m_settings->look(), u"tint=ff4646;filter=grayscale"_s);
}

void StylePartTest::glitchesKeepTheirColors()
{
    openStyle();
    change(u"look.glitch"_s, u"torn"_s);
    QVERIFY(!text(u"look.glitch-colors.none"_s).isEmpty());
    act(u"look.glitch-colors(3cff3c.ff28dc)"_s);
    QCOMPARE(m_settings->look(), u"glitch=torn.3cff3c.ff28dc"_s);
    change(u"look.glitch"_s, u"echo"_s);
    QCOMPARE(m_settings->look(), u"glitch=echo.3cff3c.ff28dc"_s);
    act(u"look.glitch-colors()"_s);
    QCOMPARE(m_settings->look(), u"glitch=echo"_s);
    change(u"look.glitch"_s, {});
    QCOMPARE(m_settings->look(), QString());
}

void StylePartTest::theLookCanBeTakenBack()
{
    openStyle();
    QVERIFY(m_screen->item(u"style-reset"_s) == nullptr);
    change(u"look.mirror"_s, u"true"_s);
    change(u"look.letters"_s, u"shake"_s);
    click(u"style-reset"_s);
    QCOMPARE(m_settings->look(), QString());
    QCOMPARE(say(), QString());
}

void StylePartTest::aServerWithoutLooksGetsNone()
{
    openStyle(u"cccc_ic_support"_s);
    QVERIFY(text(u"look.known"_s).isEmpty());
    change(u"look.mirror"_s, u"true"_s);
    QCOMPARE(say(), QString());
}

void StylePartTest::thePreviewShowsTheCharacterOnTheStage()
{
    openStyle();
    // The only place with a picture.
    send(u"BN#court#def#%"_s);
    const auto *place = m_screen->item(u"style-preview"_s);
    QVERIFY(place != nullptr);
    const auto shows = [&place](const QString &look) {
        const auto *view = qobject_cast<ao::viewport::Viewport *>(place->childItems().value(0));
        // The background is behind the character, and keeps its look.
        return view != nullptr && view->layers().size() == 2 && !view->layers().constFirst().picture.isEmpty()
            && view->layers().constFirst().look.isUsual() && !view->layers().constLast().picture.isEmpty()
            && ao::look::writeLook(view->layers().constLast().look) == look;
    };
    QTRY_VERIFY(shows({}));
    change(u"look.shadow"_s, u"true"_s);
    QTRY_VERIFY(shows(u"shadow"_s));
}

void StylePartTest::aWayIsDrawn()
{
    openStyle();
    change(u"look.motion"_s, u"orbit"_s);
    m_screen->reveal(u"style-path"_s);
    QTRY_VERIFY(m_screen->boundingRect().contains(
        m_screen->item(u"style-path"_s)->mapRectToScene(m_screen->item(u"style-path"_s)->boundingRect())));
    // It scrolls there, which can take a moment.
    QPointF last;
    const auto rests = [&] {
        const QPointF now = m_screen->item(u"style-path"_s)->mapToScene({});
        return std::exchange(last, now) == now;
    };
    QVERIFY(QTest::qWaitFor(rests));
    const auto *field = m_screen->item(u"style-path"_s);
    const auto at = [field](double x, double y) {
        return field->mapToScene({field->width() * x, field->height() * y}).toPoint();
    };
    QTest::mousePress(m_window.get(), Qt::LeftButton, {}, at(0.5, 0.5));
    QTest::mouseMove(m_window.get(), at(0.25, 0.5));
    QTest::mouseMove(m_window.get(), at(0.25, 0.9999));
    QTest::mouseRelease(m_window.get(), Qt::LeftButton, {}, at(0.25, 0.9999));
    // It takes the place of the movement.
    QCOMPARE(m_settings->look(), u"path=88484f"_s);
    m_screen->ensurePolished();
    QCOMPARE(m_page->model().lists.value(u"look.path"_s).size(), 3);
    QCOMPARE(text(u"look.motion"_s), QString());
    act(u"look.path.clear"_s);
    QCOMPARE(m_settings->look(), QString());
}

void StylePartTest::onlyTheSelectedWordsMove()
{
    openStyle();
    m_screen->focus(u"say"_s);
    m_screen->ensurePolished();
    QTRY_COMPARE(m_screen->focusedId(), u"say"_s);
    for (const char letter : "Hello big world"_ba) {
        QTest::keyClick(m_window.get(), letter);
    }
    m_screen->ensurePolished();
    QVERIFY(m_screen->item(u"style-words"_s) == nullptr);
    for (qsizetype i = 0; i < u" world"_s.size(); ++i) {
        QTest::keyClick(m_window.get(), Qt::Key_Left);
    }
    for (qsizetype i = 0; i < u"big"_s.size(); ++i) {
        QTest::keyClick(m_window.get(), Qt::Key_Left, Qt::ShiftModifier);
    }
    // The choice is made with the keyboard somewhere else.
    m_screen->focus({});
    m_screen->ensurePolished();
    QVERIFY(!text(u"look.selected"_s).isEmpty());
    QVERIFY(m_screen->item(u"style-words"_s) != nullptr);
    change(u"look.words"_s, u"shake"_s);
    change(u"look.letters"_s, u"wave"_s);
    QCOMPARE(text(u"look.words"_s), u"shake"_s);
    m_courtroom->write(u"Oh! Hello big world"_s);
    m_received->clear();
    m_courtroom->say();
    QTRY_VERIFY(!lastSaid().isEmpty());
    QCOMPARE(m_received->constFirst().constFirst().toString(), u"MEX##10.3.shake;0.19.wave#%"_s);

    act(u"look.words.remove(0)"_s);
    QVERIFY(m_courtroom->wordEffects().isEmpty());
    act(u"look.words.remove(5)"_s);
}

void StylePartTest::badInputDoesNoHarm()
{
    openStyle();
    for (const QString &action : {u"look.tint(nonsense)"_s, u"look.outline"_s, u"look.split.color(1)"_s,
                                  u"look.glitch-colors(1.2)"_s, u"look.tint(ff0000;spin)"_s}) {
        act(action);
    }
    change(u"look.scale"_s, u"huge"_s);
    change(u"look.tint.hue"_s, u"9999"_s);
    change(u"look.split.from"_s, u"-4"_s);
    change(u"look.letters"_s, u"dance"_s);
    QVERIFY(!m_courtroom->look().spins);
    QCOMPARE(m_courtroom->letterEffect(), ao::look::LetterEffect::None);
}

QTEST_MAIN(StylePartTest)

#include "tst_stylepart.moc"
