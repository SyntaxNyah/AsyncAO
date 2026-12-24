#include "courtroomserver.h"

#include <QTest>

using namespace Qt::StringLiterals;
using ao::app::stubs::CourtroomTest;

class StylePanelTest : public CourtroomTest
{
    Q_OBJECT

public:
    static void initMain() { useNoScreen(); }

private Q_SLOTS:
    void initTestCase() { loadDefaultTheme(); }
    void cleanup() { leave(); }

    void theChoicesAreSent();
    void theLookStays();
    void aSecondColorNeedsPaint();
    void glitchesKeepTheirColors();
    void theLookCanBeTakenBack();
    void aServerWithoutLooksGetsNone();
    void thePreviewShowsTheCharacter();
    void badInputDoesNoHarm();

private:
    // As Phoenix, with the panel open.
    void openStyle(const QString &features = u"cccc_ic_support#message_extras"_s);
    void act(const QString &action);
    void change(const QString &name, const QString &value);
    // The packet with the look that went out right before the message.
    [[nodiscard]] QString say();
};

void StylePanelTest::openStyle(const QString &features)
{
    enter(features);
    send(u"PV#1#CID#0#%"_s);
    QTRY_VERIFY(!m_courtroom->emotes().isEmpty());
    m_places->put(u"style"_s, ao::app::PanelPlaces::Place::Tab);
    m_places->choose(u"style"_s);
    m_screen->ensurePolished();
}

void StylePanelTest::act(const QString &action)
{
    Q_EMIT m_screen->actionRequested(action);
    m_screen->ensurePolished();
}

void StylePanelTest::change(const QString &name, const QString &value)
{
    Q_EMIT m_screen->valueEdited(name, value);
    m_screen->ensurePolished();
}

QString StylePanelTest::say()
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

void StylePanelTest::theChoicesAreSent()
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

void StylePanelTest::theLookStays()
{
    openStyle();
    change(u"look.spin"_s, u"true"_s);
    change(u"look.letters"_s, u"blink"_s);
    const QString file = m_folder->filePath(u"settings.json"_s);
    QTRY_COMPARE(ao::config::Settings(file).look(), u"spin"_s);
    QTRY_COMPARE(ao::config::Settings(file).letterEffect(), u"blink"_s);
}

void StylePanelTest::aSecondColorNeedsPaint()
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

void StylePanelTest::glitchesKeepTheirColors()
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

void StylePanelTest::theLookCanBeTakenBack()
{
    openStyle();
    QVERIFY(m_screen->item(u"style-reset"_s) == nullptr);
    change(u"look.mirror"_s, u"true"_s);
    change(u"look.letters"_s, u"shake"_s);
    click(u"style-reset"_s);
    QCOMPARE(m_settings->look(), QString());
    QCOMPARE(say(), QString());
}

void StylePanelTest::aServerWithoutLooksGetsNone()
{
    openStyle(u"cccc_ic_support"_s);
    QVERIFY(text(u"look.known"_s).isEmpty());
    change(u"look.mirror"_s, u"true"_s);
    QCOMPARE(say(), QString());
}

void StylePanelTest::thePreviewShowsTheCharacter()
{
    openStyle();
    const auto *place = m_screen->item(u"style-preview"_s);
    QVERIFY(place != nullptr);
    const auto shows = [&place](const QString &look) {
        const auto *view = qobject_cast<ao::viewport::Viewport *>(place->childItems().value(0));
        return view != nullptr && view->layers().size() == 1 && !view->layers().constFirst().picture.isEmpty()
            && ao::look::writeLook(view->layers().constFirst().look) == look;
    };
    QTRY_VERIFY(shows({}));
    change(u"look.shadow"_s, u"true"_s);
    QTRY_VERIFY(shows(u"shadow"_s));
}

void StylePanelTest::badInputDoesNoHarm()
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

QTEST_MAIN(StylePanelTest)

#include "tst_stylepanel.moc"
