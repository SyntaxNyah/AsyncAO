// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "courtroomserver.h"
#include "input.h"
#include "ui/elementitem.h"

#include <QTest>

#include <memory>

using namespace Qt::StringLiterals;
using ao::app::CourtroomPage;
using ao::app::stubs::CourtroomTest;
using ao::app::stubs::windowSize;
using ao::ui::Screen;

namespace {

// Where the fields stand in a message of the player.
constexpr qsizetype flipField = 12;
constexpr qsizetype partnerField = 16;
constexpr qsizetype offsetField = 17;
constexpr int stepsUp = 5;

const QString allFeatures = u"cccc_ic_support#flipping#effects#y_offset"_s;

} // namespace

class PairPartTest : public CourtroomTest
{
    Q_OBJECT

private Q_SLOTS:
    void initTestCase() { loadDefaultTheme(); }
    void cleanup() { leave(); }

    void theChoicesAreSent();
    void theChoicesStay();
    void onesOwnCharacterIsNoPartner();
    void aPartnerWhoIsGoneIsDropped();
    void lockedAxesStay();
    void thePreviewShowsBoth();
    void thePlayerIsPulledInThePreview();
    void theSearchFindsNames();
    void onlyWhatTheServerHasIsOffered_data();
    void onlyWhatTheServerHasIsOffered();
    void iconsAreShown();
    void badInputDoesNoHarm();
    void anEmptyThemeWorks();
    void aLongListStaysQuick();

private:
    // As Phoenix, with the pairing panel open.
    void openPairing(const QString &features = allFeatures);
    void changeCharacters(const QStringList &names);
    void press(Qt::Key key, const QString &slider, int times = 1);
    void type(const QString &text);
    // What the list shows, with a star at the partner.
    [[nodiscard]] QString listed() const;
    [[nodiscard]] QStringList say();
};

void PairPartTest::openPairing(const QString &features)
{
    enter(features);
    m_web->serve(u"/base/characters/maya/(a)happy.png"_s, ao::app::stubs::picture(Qt::red));
    send(u"PV#1#CID#0#%"_s);
    QTRY_VERIFY(!m_courtroom->emotes().isEmpty());
    m_places->put(u"pairing"_s, ao::app::PanelPlaces::Place::Tab);
    m_places->choose(u"pairing"_s);
    m_screen->ensurePolished();
}

void PairPartTest::changeCharacters(const QStringList &names)
{
    send(u"SI#%1#0#0#%"_s.arg(names.size()));
    send(u"SC#%1#%"_s.arg(names.join(u'#')));
    QTRY_COMPARE(m_room->characters(), names);
}

void PairPartTest::press(Qt::Key key, const QString &slider, int times)
{
    click(slider);
    for (int i = 0; i < times; ++i) {
        QTest::keyClick(m_window.get(), key);
    }
}

void PairPartTest::type(const QString &text)
{
    click(u"pairing-search"_s);
    for (const char letter : text.toLatin1()) {
        QTest::keyClick(m_window.get(), letter);
    }
}

QString PairPartTest::listed() const
{
    QStringList names;
    for (const ao::ui::Model::Entry &entry : m_page->model().lists.value(u"pairing"_s)) {
        names.append((entry.value(u"on"_s).isEmpty() ? QString() : u"*"_s) + entry.value(u"name"_s));
    }
    return names.join(u' ');
}

QStringList PairPartTest::say()
{
    m_courtroom->say();
    if (!QTest::qWaitFor([this] { return !lastSaid().isEmpty(); })) {
        return {};
    }
    return lastSaid();
}

void PairPartTest::theChoicesAreSent()
{
    openPairing();
    click(u"pairing-1"_s);
    QCOMPARE(listed(), u"*Maya Phoenix"_s);
    QCOMPARE(text(u"pairing.partner"_s), u"Maya"_s);

    // A click moves the thumb to the mouse, so each count starts at an end.
    press(Qt::Key_End, u"pairing-x"_s);
    QCOMPARE(text(u"pairing.x"_s), u"100"_s);
    press(Qt::Key_Home, u"pairing-x"_s);
    for (int i = 0; i < stepsUp; ++i) {
        QTest::keyClick(m_window.get(), Qt::Key_Right);
    }
    press(Qt::Key_End, u"pairing-y"_s);
    for (int i = 0; i < stepsUp; ++i) {
        QTest::keyClick(m_window.get(), Qt::Key_Down);
    }
    QCOMPARE(text(u"pairing.x"_s), u"-95"_s);
    QCOMPARE(text(u"pairing.y"_s), u"95"_s);
    click(u"pairing-behind"_s);
    click(u"pairing-flip"_s);

    const QStringList said = say();
    QCOMPARE(said.value(flipField), u"1"_s);
    QCOMPARE(said.value(partnerField), u"1^1"_s);
    QCOMPARE(said.value(offsetField), u"-95&-95"_s);
}

void PairPartTest::theChoicesStay()
{
    openPairing();
    click(u"pairing-1"_s);
    press(Qt::Key_End, u"pairing-x"_s);
    click(u"pairing-flip"_s);
    QCOMPARE(say().value(partnerField), u"1^0"_s);

    send(u"MS#1#-#Phoenix#normal##def#1#0#0#0#0#0#0#0#0#Nick#-1#0#0#%"_s);
    send(u"BN#gs4#%"_s);
    m_room->wear(u"Maya"_s);
    QTRY_COMPARE(m_courtroom->character(), u"Maya"_s);
    QCOMPARE(text(u"pairing.partner"_s), u"Maya"_s);
    QCOMPARE(text(u"pairing.x"_s), u"100"_s);
    QCOMPARE(text(u"pairing.flipped"_s), u"true"_s);

    // The page opened again shows the same.
    delete m_screen;
    openPage();
    QCOMPARE(text(u"pairing.partner"_s), u"Maya"_s);
    // It is still open.
    click(u"pairing-center"_s);
    QCOMPARE(text(u"pairing.x"_s), u"0"_s);
    // Choosing the partner again ends it.
    click(u"pairing-1"_s);
    QCOMPARE(text(u"pairing.partner"_s), QString());
    QCOMPARE(listed(), u"Maya Phoenix"_s);
    click(u"pairing-1"_s);
    click(u"pairing-stop"_s);
    QCOMPARE(text(u"pairing.partner"_s), QString());
}

void PairPartTest::onesOwnCharacterIsNoPartner()
{
    openPairing();
    click(u"pairing-0"_s);
    QCOMPARE(text(u"pairing.self"_s), u"true"_s);
    QCOMPARE(say().value(partnerField), u"-1"_s);
}

void PairPartTest::aPartnerWhoIsGoneIsDropped()
{
    openPairing();
    click(u"pairing-1"_s);
    changeCharacters({u"Phoenix"_s, u"Maya"_s, u"Edgeworth"_s});
    QCOMPARE(listed(), u"Edgeworth *Maya Phoenix"_s);

    changeCharacters({u"Phoenix"_s, u"Edgeworth"_s});
    QCOMPARE(text(u"pairing.partner"_s), QString());
    QCOMPARE(listed(), u"Edgeworth Phoenix"_s);
    QCOMPARE(say().value(partnerField), u"-1"_s);
}

void PairPartTest::lockedAxesStay()
{
    openPairing();
    press(Qt::Key_End, u"pairing-x"_s);
    click(u"pairing-lock-x"_s);
    QCOMPARE(text(u"pairing.x.locked"_s), u"true"_s);
    press(Qt::Key_Home, u"pairing-x"_s);
    press(Qt::Key_End, u"pairing-y"_s);
    QCOMPARE(text(u"pairing.x"_s), u"100"_s);
    QCOMPARE(text(u"pairing.y"_s), u"100"_s);
    click(u"pairing-lock-x"_s);
    click(u"pairing-lock-y"_s);
    press(Qt::Key_Home, u"pairing-x"_s);
    press(Qt::Key_Home, u"pairing-y"_s);
    QCOMPARE(text(u"pairing.x"_s), u"-100"_s);
    QCOMPARE(text(u"pairing.y"_s), u"100"_s);
    // This is meant for both, and the lock stays.
    click(u"pairing-center"_s);
    QCOMPARE(text(u"pairing.x"_s) + text(u"pairing.y"_s), u"00"_s);
    QCOMPARE(text(u"pairing.y.locked"_s), u"true"_s);
}

void PairPartTest::thePreviewShowsBoth()
{
    openPairing();
    send(u"BN#court#def#%"_s);
    const auto layers = [this] {
        m_screen->ensurePolished();
        const auto *place = m_screen->item(u"pairing-preview"_s);
        const auto *view = qobject_cast<ao::viewport::Viewport *>(place->childItems().value(0));
        QList<ao::viewport::Layer> shown = view != nullptr ? view->layers() : QList<ao::viewport::Layer>();
        shown.removeIf([](const ao::viewport::Layer &layer) { return layer.picture.isEmpty(); });
        return shown;
    };
    QTRY_COMPARE(layers().size(), 2);
    // The background, the partner with the first emote of their file, and the player before them.
    click(u"pairing-1"_s);
    QTRY_COMPARE(layers().size(), 3);
    QVERIFY(layers().at(1).look.opacity < ao::look::Look::usual);
    QVERIFY(layers().at(2).look.isUsual());
    m_courtroom->setOffset({.x = 20, .y = -10});
    QCOMPARE(layers().at(2).offset, QPointF(0.2, -0.1));
    click(u"pairing-behind"_s);
    QCOMPARE(layers().at(1).offset, QPointF(0.2, -0.1));
    // Once they were on the stage, they are where they stood there.
    send(u"MS#1#-#Maya#happy#Hi#def#1#0#1#0#0#0#0#0#0##-1###30&5#0#0#0#%"_s);
    QTRY_COMPARE(layers().constLast().offset.x(), 0.3);
}

void PairPartTest::thePlayerIsPulledInThePreview()
{
    openPairing();
    const auto *place = m_screen->item(u"pairing-place"_s);
    const QRectF area = place->mapRectToScene(place->boundingRect());
    const auto at = [area](double x, double y) {
        return (area.topLeft() + QPointF(area.width() * x, area.height() * y)).toPoint();
    };
    QTest::mousePress(m_window.get(), Qt::LeftButton, {}, at(0.5, 0.5));
    QTest::mouseMove(m_window.get(), at(0.75, 0.25));
    const ao2::Offset offset = m_courtroom->pairing().offset;
    QVERIFY2(qAbs(offset.x - 25) <= 1 && qAbs(offset.y + 25) <= 1, qPrintable(u"%1 %2"_s.arg(offset.x).arg(offset.y)));
    QTest::mouseRelease(m_window.get(), Qt::LeftButton, {}, at(0.75, 0.25));

    QTest::keyClick(m_window.get(), Qt::Key_Right);
    QTest::keyClick(m_window.get(), Qt::Key_Up);
    QCOMPARE(m_courtroom->pairing().offset.x, offset.x + 1);
    QCOMPARE(m_courtroom->pairing().offset.y, offset.y - 1);
    click(u"pairing-lock-x"_s);
    QTest::mousePress(m_window.get(), Qt::LeftButton, {}, at(0.5, 0.5));
    QTest::mouseMove(m_window.get(), at(0.6, 0.6));
    QTest::mouseRelease(m_window.get(), Qt::LeftButton, {}, at(0.6, 0.6));
    QCOMPARE(m_courtroom->pairing().offset.x, offset.x + 1);
    QVERIFY(m_courtroom->pairing().offset.y > offset.y);
}

void PairPartTest::theSearchFindsNames()
{
    openPairing();
    changeCharacters({u"Phoenix"_s, u"Young Miles"_s, u"miles"_s, u"Apollo"_s});
    QCOMPARE(listed(), u"Apollo miles Phoenix Young Miles"_s);
    type(u"mil"_s);
    QCOMPARE(listed(), u"miles Young Miles"_s);
    click(u"pairing-1"_s);
    QCOMPARE(listed(), u"miles *Young Miles"_s);
    type(u"q"_s);
    QCOMPARE(listed(), QString());
    QCOMPARE(text(u"pairing.unfound"_s), u"true"_s);
    click(u"pairing-search-clear"_s);
    QCOMPARE(listed(), u"Apollo miles Phoenix *Young Miles"_s);
}

void PairPartTest::onlyWhatTheServerHasIsOffered_data()
{
    QTest::addColumn<QString>("features");
    QTest::addColumn<QStringList>("there");
    QTest::addColumn<QStringList>("missing");
    QTest::addColumn<QStringList>("sent");

    const QStringList all{u"pairing-1"_s, u"pairing-x"_s, u"pairing-y"_s, u"pairing-behind"_s, u"pairing-flip"_s};
    // Flip, partner and offset. A server of old has the character's number where the flip goes.
    QTest::newRow("nothing") << QString() << QStringList() << all << QStringList{u"0"_s, QString(), QString()};
    QTest::newRow("flipping only") << u"flipping"_s << QStringList{u"pairing-flip"_s} << all.first(4)
                                   << QStringList{u"1"_s, QString(), QString()};
    QTest::newRow("pairing only") << u"cccc_ic_support"_s << QStringList{u"pairing-1"_s, u"pairing-x"_s}
                                  << QStringList{u"pairing-y"_s, u"pairing-behind"_s, u"pairing-flip"_s}
                                  << QStringList{u"0"_s, u"1"_s, u"30"_s};
}

void PairPartTest::onlyWhatTheServerHasIsOffered()
{
    QFETCH(QString, features);
    QFETCH(QStringList, there);
    QFETCH(QStringList, missing);
    QFETCH(QStringList, sent);
    openPairing(features);
    for (const QString &id : there) {
        QVERIFY2(m_screen->item(id) != nullptr, qPrintable(id));
    }
    for (const QString &id : missing) {
        QVERIFY2(m_screen->item(id) == nullptr, qPrintable(id));
    }
    // Chosen all the same, to see what the message leaves out.
    m_courtroom->choosePartner(1);
    m_courtroom->setOffset({.x = 30, .y = -40});
    m_courtroom->setFlipped(true);
    m_courtroom->setSpeakerInFront(false);
    const QStringList said = say();
    QCOMPARE(said.value(flipField), sent.at(0));
    QCOMPARE(said.value(partnerField), sent.at(1));
    QCOMPARE(said.value(offsetField), sent.at(2));
}

void PairPartTest::iconsAreShown()
{
    openPairing();
    m_web->serve(u"/base/characters/gumshoe/char_icon.png"_s, ao::app::stubs::picture(Qt::magenta));
    changeCharacters({u"Phoenix"_s, u"Gumshoe"_s});
    m_screen->ensurePolished();
    // Anywhere in the window, as a screen without a graphics card does not clip and place everything.
    const auto isShown = [this] {
        const QImage shown = m_window->grabWindow();
        for (int y = 0; y < shown.height(); ++y) {
            for (int x = 0; x < shown.width(); ++x) {
                if (shown.pixelColor(x, y) == QColor(Qt::magenta)) {
                    return true;
                }
            }
        }
        return false;
    };
    QTRY_VERIFY(isShown());
}

void PairPartTest::badInputDoesNoHarm()
{
    openPairing();
    for (const QString &action : {u"pairing.choose(99)"_s, u"pairing.choose(-1)"_s, u"pairing.choose(Maya)"_s,
                                  u"pairing.choose"_s, u"pairing.stop"_s, u"pairing.order"_s}) {
        Q_EMIT m_screen->actionRequested(written(action));
    }
    QCOMPARE(text(u"pairing.partner"_s), QString());
    Q_EMIT m_screen->valueEdited(u"pairing.x"_s, typed(u"100000"_s));
    Q_EMIT m_screen->valueEdited(u"pairing.y"_s, typed(u"-100000"_s));
    QCOMPARE(text(u"pairing.x"_s), u"100"_s);
    QCOMPARE(text(u"pairing.y"_s), u"-100"_s);
    changeCharacters({QString(), u"../.."_s, u"Phoenix"_s});
    m_screen->ensurePolished();
    (void)m_window->grabWindow();
}

void PairPartTest::anEmptyThemeWorks()
{
    openPairing();
    delete std::exchange(m_screen, nullptr);
    const QTemporaryDir folder;
    const auto theme = ao::app::stubs::emptyTheme(folder, u"courtroom"_s);
    QVERIFY2(theme.has_value(), theme.has_value() ? "" : qPrintable(theme.error().message));
    m_screen = new Screen(*theme, u"courtroom"_s, {}, m_window->contentItem());
    m_page = new CourtroomPage(*m_screen, m_courtroom, m_places, *m_pictures, *m_hotkeys);
    m_screen->setSize(windowSize);
    for (const QString &action : {u"pairing.choose(1)"_s, u"pairing.search.clear"_s, u"pairing.center"_s}) {
        Q_EMIT m_screen->actionRequested(written(action));
        m_screen->ensurePolished();
    }
    QCOMPARE(say().value(partnerField), u"1^0"_s);
}

void PairPartTest::aLongListStaysQuick()
{
    openPairing();
    constexpr int count = 4000;
    QStringList names{u"Phoenix"_s};
    for (int i = 1; i < count; ++i) {
        names.append(u"Witness %1"_s.arg(i));
    }
    changeCharacters(names);
    m_screen->ensurePolished();
    // Only what is in view is made.
    QVERIFY(m_screen->item(u"pairing-3999"_s) == nullptr);
    type(u"wit"_s);
    m_screen->ensurePolished();
    type(u" 3999"_s);
    m_screen->ensurePolished();
    click(u"pairing-3999"_s);
    m_screen->ensurePolished();
    QCOMPARE(say().value(partnerField), u"3999^0"_s);
}

QTEST_MAIN(PairPartTest)

#include "tst_pairpart.moc"
