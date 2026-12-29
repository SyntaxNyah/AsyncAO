// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/chattext.h"
#include "app/connections.h"
#include "app/courtroom.h"
#include "app/courtroompage.h"
#include "app/hotkeys.h"
#include "app/media.h"
#include "app/panelwindow.h"
#include "app/pictures.h"
#include "app/room.h"
#include "courtroomserver.h"
#include "input.h"
#include "ui/elementitem.h"
#include "ui/embeddeditem.h"
#include "ui/theme.h"

#include <QBuffer>
#include <QClipboard>
#include <QDesktopServices>
#include <QDir>
#include <QDirIterator>
#include <QFile>
#include <QFontMetricsF>
#include <QImage>
#include <QPointer>
#include <QQuickWindow>
#include <QRegularExpression>
#include <QScopeGuard>
#include <QSignalSpy>
#include <QTemporaryDir>
#include <QTest>
#include <QWebSocket>
#include <QWebSocketServer>

#include <algorithm>
#include <memory>

using namespace Qt::StringLiterals;
using ao::app::CourtroomPage;
using ao::app::stubs::CourtroomTest;
using ao::app::stubs::windowSize;
using ao::ui::Screen;

// In place of the message, to see the letters it gets.
class LettersProbe : public ao::ui::EmbeddedItem
{
public:
    void applyStyle(const ao::ui::ComputedStyle &style) override { size = style.font.pixelSize(); }

    int size = 0;
};

class CourtroomPageTest : public CourtroomTest
{
    Q_OBJECT

public:
    // Instead of the browser.
    Q_INVOKABLE void takePage(const QUrl &page) { m_opened.append(page.toString()); }

private Q_SLOTS:
    void initTestCase() { loadDefaultTheme(); }
    void init() { enter(); }
    void cleanup() { leave(); }

    void aMessageIsShown();
    void aMessageHasItsColor();
    void stylesCanBeTurnedOff();
    void aCharacterBringsItsChatbox();
    void aChatboxWithoutSizesHasThoseOfTheTheme();
    void longNamesGetAWiderChatbox();
    void chosenNamesCanBeTurnedOff();
    void anOwnMessageIsLoggedOnceHoweverItShows();
    void aMessageFollowsItsWholeStyle();
    void anEmptyThemeWorks();
    void everySearchShowsItsText();
    void theChosenEmoteIsSent();
    void hotkeysCanBeButtonsAnywhere();
    void onlyThePlayerSendsMessages();
    void noActionTakesAMessage();
    void theThemeGetsNothingTyped();
    void hotkeysLeaveTheDraftAlone();
    void hotkeysCanDoAllThatTheyOffer();
    void emotesAreChosenByTheirButtons();
    void theEmoteUnderTheMouseIsShown();
    void aHeldPreviewShowsEveryPicture();
    void thePreviewHasAWindowOfItsOwn();
    void anotherCharacterBringsItsEmotes();
    void whoWatchesCannotSpeak();
    void theStageGoesOnWithoutItsScreen();
    void aMissingCharacterShowsThePictureOfTheTheme();
    void oocIsReadAndWritten();
    void linksInOocOpen();
    void logAndOocAreCopied();
    void linksInTheLogOpen();
    void wordsCallThePlayer();
    void moderatorsAreCalled();
    void theNextCommandStartsAnew();
    void theLogTellsWhatHappened();
    void ownMessagesWaitInTheLog();
    void noOwnMessageKeepsWaitingInTheLog();
    void theLogTakesManyMessages();
    void theShownameIsThePlayers();
    void aThemeCanPutAnythingIntoOnePanel();
    void aPanelWindowHasAllThatTheCourtroomHas();

private:
    [[nodiscard]] QString chosen() const;
    // The lines of the log with their kinds.
    [[nodiscard]] QStringList log() const;

    // The question before a link opens, once it is there.
    [[nodiscard]] ao::ui::Screen *question() const;
    [[nodiscard]] QString askedFor() const;
    void answer(const QString &button);

    QStringList m_opened;
};

QStringList CourtroomPageTest::log() const
{
    const ao::ui::Model model = m_page->model();
    QStringList lines;
    for (const ao::ui::Model::Entry &line : model.lists.value(u"log"_s)) {
        QString text = line.value(u"text"_s);
        const QList<ao::ui::Model::Entry> parts = model.lists.value(u"log."_s + line.value(u"id"_s));
        if (parts.size() > 1) {
            text.clear();
            for (const ao::ui::Model::Entry &part : parts) {
                text += u'<' + part.value(u"color"_s) + u'>' + part.value(u"text"_s);
            }
        }
        QString kind;
        for (const QString &flag : {u"shout"_s, u"song"_s, u"silence"_s, u"own"_s, u"waiting"_s}) {
            kind += line.value(flag).isEmpty() ? QString() : u' ' + flag;
        }
        lines.append(line.value(u"name"_s) + kind + u": "_s + text);
    }
    return lines;
}

QString CourtroomPageTest::chosen() const
{
    const QList<ao::ui::Model::Entry> emotes = m_page->model().lists.value(u"emotes"_s);
    QStringList names;
    for (const ao::ui::Model::Entry &emote : emotes) {
        names.append((emote.value(u"on"_s).isEmpty() ? QString() : u"*"_s) + emote.value(u"name"_s));
    }
    return names.join(u' ');
}

void CourtroomPageTest::aMessageIsShown()
{
    send(u"MS#1#-#Phoenix#normal#Hello there#def#1#0#0#0#0#0#0#0#0#Nicky#-1#0#0#%"_s);
    QTRY_COMPARE(text(u"chat.name"_s), u"Nicky"_s);
    QTRY_VERIFY(!text(u"chat.finished"_s).isEmpty());
    QCOMPARE(m_courtroom->stage().text().text.text, u"Hello there"_s);
    QTRY_COMPARE(m_courtroom->viewports().scene.layers().size(), 2);
    // It fills the stage of the page.
    QCOMPARE(m_courtroom->viewports().scene.parentItem(), m_screen->item(u"viewport"_s));
    QVERIFY(m_courtroom->viewports().scene.width() > 600);
    QCOMPARE(m_courtroom->viewports().scene.size(), m_screen->item(u"viewport"_s)->size());
}

void CourtroomPageTest::aMessageHasItsColor()
{
    send(u"MS#1#-#Phoenix#normal#HHHH#def#1#0#0#0#0#0#0#0#2#Nicky#-1#0#0#%"_s);
    QTRY_VERIFY(!text(u"chat.finished"_s).isEmpty());
    const auto isRedThere = [this] {
        const auto *message = m_screen->item(u"message"_s);
        const QRect area = message->mapRectToScene(message->boundingRect()).toRect();
        const QImage shown = m_window->grabWindow().copy(area);
        for (int y = 0; y < shown.height(); ++y) {
            for (int x = 0; x < shown.width(); ++x) {
                if (shown.pixelColor(x, y) == QColor(247, 0, 57)) {
                    return true;
                }
            }
        }
        return false;
    };
    QTRY_VERIFY(isRedThere());
}

void CourtroomPageTest::aCharacterBringsItsChatbox()
{
    m_web->serve(u"/base/characters/maya/char.ini"_s, "[Options]\nchat=Kurain\n[Emotions]\nnumber=1\n1=A#-#a#0\n");
    m_web->serve(u"/base/misc/kurain/chatbox.png"_s, ao::app::stubs::picture(QColor(120, 0, 90)));
    m_web->serve(u"/base/misc/kurain/sticker/maya.png"_s, ao::app::stubs::picture(QColor(0, 0, 250)));
    m_web->serve(u"/base/misc/kurain/courtroom_design.ini"_s,
                 "ao2_chatbox = 64, 96, 128, 48\nshowname = 32, 0, 64, 12\nmessage = 0, 24, 128, 24\n");
    m_web->serve(u"/base/misc/kurain/chat_config.ini"_s, "c0 = 0, 255, 0\nc2 = 1, 2, 3\n");
    const QString message = u"MS#1#-#%1#a#Hello#def#1#0#0#0#0#0#0#0#0#Someone#-1#0#0#%"_s;
    send(message.arg(u"Maya"));
    QTRY_COMPARE(text(u"chat.shown"_s), u"true"_s);
    m_screen->ensurePolished();
    QVERIFY(text(u"box"_s).endsWith(u"/misc/kurain/chatbox.png"));

    // The items themselves lie on whole pixels.
    const auto placeOf = [this](const QString &id) { return m_screen->areaOf(id).value_or(QRectF()); };
    const QRectF stage = placeOf(u"viewport"_s);
    const auto isAt = [&stage](const QRectF &place, double left, double top, double width, double height) {
        constexpr double tolerance = 1;
        return std::abs(place.left() - stage.left() - left * stage.width()) < tolerance
            && std::abs(place.top() - stage.top() - top * stage.height()) < tolerance
            && std::abs(place.width() - width * stage.width()) < tolerance
            && std::abs(place.height() - height * stage.height()) < tolerance;
    };
    QVERIFY(isAt(placeOf(u"chatbox"_s), 0.25, 0.5, 0.5, 0.25));
    QVERIFY(isAt(placeOf(u"chat-name"_s), 0.375, 0.5, 0.25, 0.0625));
    QVERIFY(isAt(placeOf(u"message"_s), 0.25, 0.625, 0.5, 0.125));
    QCOMPARE(text(u"box.red"_s), u"#010203"_s);
    QCOMPARE(text(u"box.blue"_s), u"inherit"_s);
    const auto isGreenThere = [this] {
        const QImage shown = m_window->grabWindow();
        for (int y = 0; y < shown.height(); ++y) {
            for (int x = 0; x < shown.width(); ++x) {
                if (shown.pixelColor(x, y) == QColor(0, 255, 0)) {
                    return true;
                }
            }
        }
        return false;
    };
    QTRY_COMPARE(text(u"sticker"_s), u"true"_s);
    m_screen->ensurePolished();
    QCOMPARE(placeOf(u"sticker"_s), stage);
    QTRY_VERIFY(isGreenThere());

    // Whoever brings none has that of the theme, and so does everyone when the player wants that.
    send(message.arg(u"Phoenix"));
    QTRY_COMPARE(text(u"box"_s), QString());
    m_screen->ensurePolished();
    QVERIFY(!isAt(placeOf(u"chatbox"_s), 0.25, 0.5, 0.5, 0.25));
    m_settings->ownChatboxes.set(false);
    QSignalSpy began(&m_courtroom->stage(), &ao::stage::Stage::began);
    send(message.arg(u"Maya"));
    QTRY_COMPARE(began.count(), 1);
    QCOMPARE(text(u"box"_s), QString());
}

void CourtroomPageTest::aChatboxWithoutSizesHasThoseOfTheTheme()
{
    m_web->serve(u"/base/characters/maya/char.ini"_s, "[Options]\nchat=Plain\n[Emotions]\nnumber=1\n1=A#-#a#0\n");
    m_web->serve(u"/base/characters/phoenix/char.ini"_s, "[Options]\nchat=Large\n[Emotions]\nnumber=1\n1=A#-#a#0\n");
    m_web->serve(u"/base/misc/plain/chat.png"_s, ao::app::stubs::picture(Qt::red));
    m_web->serve(u"/base/misc/large/chat.png"_s, ao::app::stubs::picture(Qt::red));
    m_web->serve(u"/base/misc/large/courtroom_fonts.ini"_s, "message = 18\n");
    // It goes with the screen.
    auto *message = new LettersProbe;
    message->setParent(m_screen);
    m_screen->embed(u"message"_s, *message);
    const auto sizeFor = [this, message](const QString &character, const QString &folder) {
        send(u"MS#1#-#%1#a#Hello#def#1#0#0#0#0#0#0#0#0#Someone#-1#0#0#%"_s.arg(character));
        [&] { QTRY_VERIFY(text(u"box"_s).contains(folder)); }();
        m_screen->ensurePolished();
        return message->size;
    };
    QCOMPARE(sizeFor(u"Maya"_s, u"/plain/"_s), 20);
    // 18 points of AO2's scene, which is 192 pixels high.
    const double stage = m_screen->areaOf(u"viewport"_s).value_or(QRectF()).height();
    QCOMPARE(sizeFor(u"Phoenix"_s, u"/large/"_s), qRound(stage * 24 / 192));
}

void CourtroomPageTest::longNamesGetAWiderChatbox()
{
    m_web->serve(u"/base/characters/maya/char.ini"_s, "[Options]\nchat=kurain\n");
    for (const QString &name : {u"chat"_s, u"chatmed"_s, u"chatbig"_s, u"chatblank"_s}) {
        m_web->serve(u"/base/misc/kurain/%1.png"_s.arg(name), ao::app::stubs::picture(Qt::red));
    }
    // What a name needs depends on the fonts of the computer.
    QFont font;
    font.setPixelSize(12);
    const int width = qCeil(QFontMetricsF(font).horizontalAdvance(u"Phoenix"_s)) - 3;
    m_web->serve(u"/base/misc/kurain/courtroom_design.ini"_s,
                 "showname = 0, 0, " + QByteArray::number(width) + ", 15\nshowname_extra_width = 5\n");
    m_web->serve(u"/base/misc/kurain/courtroom_fonts.ini"_s, "showname = 9\n");
    const QString message = u"MS#1#-#Maya#a#Hello#def#1#0#0#0#0#0#0#0#0#%1#-1#0#0#%"_s;
    const QList<std::pair<QString, QString>> expected{{u"Al"_s, u"chat.png"_s},
                                                      {u"Phoenix"_s, u"chatmed.png"_s},
                                                      {u"The Judge of the District Court"_s, u"chatbig.png"_s},
                                                      {u" "_s, u"chatblank.png"_s}};
    for (const auto &[name, file] : expected) {
        send(message.arg(name));
        QTRY_COMPARE(text(u"box"_s).section(u'/', -1), file);
    }
}

void CourtroomPageTest::stylesCanBeTurnedOff()
{
    const auto isUsual = [this] {
        return std::ranges::all_of(m_courtroom->viewports().scene.layers(),
                                   [](const auto &layer) { return layer.look.isUsual(); });
    };
    const QString styled = u"MEX#scale=50###%"_s;
    const QString message = u"MS#1#-#Phoenix#normal#%1#def#1#0#0#0#0#0#0#0#0#Nicky#-1#0#0#%"_s;
    send(styled);
    send(message.arg(u"One"));
    QTRY_VERIFY(!isUsual());

    m_settings->showsStyles.set(false);
    send(styled);
    send(message.arg(u"Two"));
    QTRY_COMPARE(m_courtroom->stage().text().text.text, u"Two"_s);
    QTRY_VERIFY(isUsual());
}

void CourtroomPageTest::chosenNamesCanBeTurnedOff()
{
    const QString message = u"MS#1#-#Phoenix#normal#%1#def#1#0#0#0#0#0#0#0#0#Nicky#-1#0#0#%"_s;
    send(message.arg(u"One"));
    QTRY_COMPARE(text(u"chat.name"_s), u"Nicky"_s);
    m_settings->showsShownames.set(false);
    send(message.arg(u"Two"));
    QTRY_COMPARE(text(u"chat.name"_s), u"Nick"_s);
    QCOMPARE(m_courtroom->log().constLast().name, u"Nick"_s);
}

void CourtroomPageTest::anOwnMessageIsLoggedOnceHoweverItShows()
{
    m_settings->showsStyles.set(false);
    m_settings->showsShownames.set(false);
    send(u"PV#1#CID#0#%"_s);
    QTRY_VERIFY(!m_courtroom->emotes().isEmpty());
    send(u"MS#1#-#Phoenix#normal#Mine#def#1#0#0#0#0#0#0#0#0#Nicky#-1#0#0#%"_s);
    QTRY_COMPARE(m_courtroom->stage().text().text.text, u"Mine"_s);
    QCOMPARE(m_courtroom->log().size(), 1);
    QVERIFY(!m_courtroom->log().constFirst().isWaiting);
    QVERIFY(m_courtroom->log().constFirst().isOwn);
}

void CourtroomPageTest::aMessageFollowsItsWholeStyle()
{
    ao::app::ChatText text(m_window->contentItem());
    text.setZ(1);
    text.setSize({200, 200});
    ao::ui::ComputedStyle style;
    style.font.setPixelSize(20);
    style.color = Qt::white;
    style.lineHeight = 60;
    style.textAlignment = Qt::AlignRight;
    style.textShadows = {{.offset = {0, 100}, .color = Qt::red}};
    text.applyStyle(style);
    text.show({.isVisible = true, .showname = {}, .before = {}, .text = {.text = u"HH"_s}, .shown = 2});
    QImage shown = m_window->grabWindow().copy(0, 0, 200, 200);
    const auto areaOf = [&shown](const QColor &color) {
        QRect area;
        for (int y = 0; y < shown.height(); ++y) {
            for (int x = 0; x < shown.width(); ++x) {
                area |= shown.pixelColor(x, y) == color ? QRect(x, y, 1, 1) : QRect();
            }
        }
        return area;
    };
    const QRect letters = areaOf(Qt::white);
    // In the middle of a line of 60, on the right.
    QVERIFY(letters.top() > 15 && letters.bottom() < 45);
    QVERIFY(letters.left() > 100);
    QCOMPARE(areaOf(Qt::red), letters.translated(0, 100));
}

void CourtroomPageTest::anEmptyThemeWorks()
{
    delete std::exchange(m_screen, nullptr);
    const QTemporaryDir folder;
    const auto theme = ao::app::stubs::emptyTheme(folder, u"courtroom"_s);
    QVERIFY2(theme.has_value(), theme.has_value() ? "" : qPrintable(theme.error().message));
    m_screen = new Screen(*theme, u"courtroom"_s, {}, m_window->contentItem());
    m_page = new CourtroomPage(*m_screen, m_courtroom, m_places, *m_pictures, *m_hotkeys);
    m_screen->setSize(windowSize);
    m_screen->ensurePolished();
    send(u"MS#1#-#Phoenix#normal#Hello#def#1#0#0#0#0#0#0#0#0#Nicky#-1#0#0#%"_s);
    send(u"CT#Maya#Hi#%"_s);
    QTRY_VERIFY(!text(u"chat.finished"_s).isEmpty());
    for (const QString &action : {u"emote(1)"_s, u"say"_s, u"ooc-say"_s}) {
        Q_EMIT m_screen->actionRequested(written(action));
        m_screen->ensurePolished();
    }
    (void)m_window->grabWindow();
}

void CourtroomPageTest::onlyThePlayerSendsMessages()
{
    send(u"PV#1#CID#0#%"_s);
    QTRY_COMPARE(chosen(), u"*Normal Point"_s);
    m_courtroom->setOocName(u"Nick"_s);
    m_received->clear();
    // A theme gives them words of its own, and things that others wrote.
    for (const QString &name : {u"say"_s, u"ooc-say"_s}) {
        QTest::ignoreMessage(QtWarningMsg, QRegularExpression(name + u" does not take"_s));
        Q_EMIT m_screen->actionRequested(written(name + u"(/pm 5 hello)"_s));
        QTest::ignoreMessage(QtWarningMsg, QRegularExpression(name + u" does not take"_s));
        Q_EMIT m_screen->actionRequested(clickedIn(u"ooc"_s, u"text"_s, name, u"others wrote it"_s));
    }
    Q_EMIT m_screen->actionRequested(ao::ui::Request::ofPlayer(u"ooc-say"_s, u"/coinflip"_s));
    QTRY_VERIFY(!m_received->isEmpty());
    QCOMPARE(m_received->size(), 1);
    QCOMPARE(m_received->constFirst().constFirst().toString(), u"CT#Nick#/coinflip#%"_s);
}

// Whatever a theme gives an action, none takes the text of a message.
void CourtroomPageTest::noActionTakesAMessage()
{
    send(u"PV#1#CID#0#%"_s);
    QTRY_COMPARE(chosen(), u"*Normal Point"_s);
    m_received->clear();
    const QString secret = u"others wrote it"_s;
    const QStringList refused{u"position.pick"_s,
                              u"position.use"_s,
                              u"sounds.play"_s,
                              u"sounds.pick"_s,
                              u"areas.go"_s,
                              u"music.play"_s,
                              u"command.open"_s,
                              u"command.pick"_s,
                              u"players.choose"_s,
                              u"pair.layout"_s,
                              u"server.setting.clear"_s,
                              u"color.pick"_s,
                              u"evidence.pictures.pick"_s,
                              u"evidence.files.load"_s,
                              u"ooc.hint.take"_s};
    for (const QString &name : refused) {
        for (const QString &list : {u"ooc"_s, u"log"_s, u"log.1"_s}) {
            QTest::ignoreMessage(QtWarningMsg, QRegularExpression(name + u" does not take"_s));
            Q_EMIT m_screen->actionRequested(clickedIn(list, u"text"_s, name, secret));
        }
    }
    const QList<const ao::app::Handlers *> pages = m_page->findChildren<const ao::app::Handlers *>();
    for (const QString &name : refused) {
        QVERIFY2(std::ranges::any_of(pages, [&name](const auto *page) { return page->knowsAction(name); }),
                 qPrintable(name));
    }
    QTest::qWait(100);
    QCOMPARE(m_received->size(), 0);
}

void CourtroomPageTest::theThemeGetsNothingTyped()
{
    QVERIFY(!typeEverywhere(*m_screen).isEmpty());
    QCOMPARE(readableIn(m_page->model()), QStringList());
}

void CourtroomPageTest::hotkeysLeaveTheDraftAlone()
{
    send(u"PV#1#CID#0#%"_s);
    QTRY_COMPARE(chosen(), u"*Normal Point"_s);
    m_courtroom->write(u"My draft"_s);
    Q_EMIT m_screen->actionRequested(written(u"emote.use(point)"_s));
    Q_EMIT m_screen->actionRequested(written(u"emote.use(2)"_s));
    QCOMPARE(chosen(), u"Normal *Point"_s);
    Q_EMIT m_screen->actionRequested(written(u"shouts.use(objection)"_s));
    Q_EMIT m_screen->actionRequested(written(u"shouts.use(objection)"_s));
    Q_EMIT m_screen->actionRequested(ao::ui::Request::ofPlayer(u"say"_s, u"Take (that)"_s));
    QTRY_VERIFY(!lastSaid().isEmpty());
    QCOMPARE(lastSaid().first(11).join(u'|'), u"1|pointing|Phoenix|point|Take (that)|def|sfx-objection|1|0|3|2"_s);
    send(u"MS#1#pointing#Phoenix#point#Take (that)#def#sfx-objection#1#0#3#2#0#0#0#0#Nick#-1#0#0#%"_s);
    QTRY_COMPARE(m_courtroom->shout(), ao2::ShoutModifier::none);
    QCOMPARE(m_courtroom->text(), u"My draft"_s);
}

void CourtroomPageTest::hotkeysCanDoAllThatTheyOffer()
{
    const QList<const ao::app::Handlers *> pages = m_page->findChildren<const ao::app::Handlers *>();
    for (const ao::app::Hotkeys::Action &action : ao::app::Hotkeys::actions((*m_theme)->info.panels)) {
        const QString name = action.id.section(u'(', 0, 0);
        // These belong to the hotkeys themselves and to the window.
        if (name != u"wait" && name != u"open" && name != u"server.add-player") {
            QVERIFY2(std::ranges::any_of(pages, [&name](const auto *page) { return page->knowsAction(name); }),
                     qPrintable(name));
        }
    }
}

void CourtroomPageTest::everySearchShowsItsText()
{
    for (const QString &of : {u"areas"_s, u"commands"_s, u"log"_s, u"music"_s, u"pairing"_s, u"players"_s,
                              u"server.settings"_s, u"sounds"_s}) {
        const QString name = of + u".search"_s;
        Q_EMIT m_screen->valueEdited(name, typed(u"a word"_s));
        QVERIFY2(text(name) == u"a word", qPrintable(name));
        Q_EMIT m_screen->actionRequested(written(name + u".clear"_s));
        QCOMPARE(text(name), QString());
    }
}

void CourtroomPageTest::hotkeysCanBeButtonsAnywhere()
{
    connect(m_hotkeys.get(), &ao::app::Hotkeys::requested, m_screen, &Screen::actionRequested);
    m_settings->hotkeys.set(QVariantList{
        QVariantMap{{u"steps"_s, QVariantList{QVariantMap{{u"do"_s, u"music.stop"_s}}}}},
        QVariantMap{{u"steps"_s, QVariantList{QVariantMap{{u"do"_s, u"ooc-say"_s}, {u"text"_s, u"/gas"_s}}}}}});
    m_hotkeys->setName(1, u"Gas"_s);
    m_screen->ensurePolished();
    // Only with a name.
    QVERIFY(m_screen->item(u"hotkey-button-0"_s) == nullptr);
    QVERIFY(m_screen->item(u"hotkey-button-1"_s) != nullptr);
    m_courtroom->setOocName(u"Nick"_s);
    m_received->clear();
    click(u"hotkey-button-1"_s);
    QTRY_COMPARE(m_received->size(), 1);
    QCOMPARE(m_received->constFirst().constFirst().toString(), u"CT#Nick#/gas#%"_s);

    // What lies under the others can still be clicked.
    click(u"open-evidence"_s);
    QTRY_VERIFY(m_screen->item(u"evidence-heading"_s) != nullptr);
    click(u"open-evidence"_s);
    QTRY_VERIFY(m_screen->item(u"evidence-heading"_s) == nullptr);

    // Over the scene, and out of the window.
    const auto areaOf = [this](const QString &id) {
        const auto *item = m_screen->item(id);
        return item->mapRectToItem(m_screen, QRectF({0, 0}, item->size()));
    };
    const auto pull = [this, &areaOf](QPoint to) {
        const QPoint from = areaOf(u"hotkey-button-1"_s).center().toPoint();
        QTest::mousePress(m_window.get(), Qt::LeftButton, {}, from);
        QTest::mouseMove(m_window.get(), (from + to) / 2);
        QTest::mouseMove(m_window.get(), to);
        QTest::mouseRelease(m_window.get(), Qt::LeftButton, {}, to);
        m_screen->ensurePolished();
    };
    const QPoint middle = areaOf(u"viewport"_s).center().toPoint();
    pull(middle);
    const QPointF distance = areaOf(u"hotkey-button-1"_s).center() - middle;
    QVERIFY2(distance.manhattanLength() < 4, qPrintable(QDebug::toString(distance)));
    pull({3000, 3000});
    QCOMPARE(m_hotkeys->list().constLast().place, QPointF(100, 100));
    const QRectF corner = areaOf(u"hotkey-button-1"_s);
    QVERIFY(QRectF({0, 0}, m_screen->size()).contains(corner));
    // Moving it is no click, and there it still works.
    QTest::qWait(50);
    QCOMPARE(m_received->size(), 1);
    click(u"hotkey-button-1"_s);
    QTRY_COMPARE(m_received->size(), 2);
    // Not in a locked layout.
    m_screen->setLayoutLocked(true);
    pull(middle);
    QCOMPARE(m_hotkeys->list().constLast().place, QPointF(100, 100));
    QCOMPARE(areaOf(u"hotkey-button-1"_s), corner);
}

void CourtroomPageTest::theChosenEmoteIsSent()
{
    send(u"PV#1#CID#0#%"_s);
    QTRY_COMPARE(chosen(), u"*Normal Point"_s);
    Q_EMIT m_screen->actionRequested(written(u"emote.next"_s));
    QCOMPARE(chosen(), u"Normal *Point"_s);
    Q_EMIT m_screen->actionRequested(written(u"emote.previous"_s));
    QCOMPARE(chosen(), u"*Normal Point"_s);
    Q_EMIT m_screen->actionRequested(written(u"emote.previous"_s));
    QCOMPARE(chosen(), u"Normal *Point"_s);
    Q_EMIT m_screen->actionRequested(written(u"emote.next"_s));
    QCOMPARE(chosen(), u"*Normal Point"_s);
    click(u"emote-2"_s);
    QCOMPARE(chosen(), u"Normal *Point"_s);
    QTRY_COMPARE(m_screen->focusedId(), u"say"_s);
    for (const char letter : QByteArray("Take that")) {
        QTest::keyClick(m_window.get(), letter);
    }
    QTest::keyClick(m_window.get(), Qt::Key_Return);
    QTRY_VERIFY(!lastSaid().isEmpty());
    QCOMPARE(lastSaid().first(11).join(u'|'), u"1|pointing|Phoenix|point|Take that|def|sfx-objection|1|0|3|0"_s);
    QCOMPARE(lastSaid().value(15), u"Nick"_s);

    // It stays until everyone has it.
    QCOMPARE(text(u"say"_s), u"Take that"_s);
    send(u"MS#1#pointing#Phoenix#point#Take that#def#sfx-objection#1#0#3#0#0#0#0#0#Nick#-1#0#0#%"_s);
    QTRY_COMPARE(text(u"say"_s), QString());
    QCOMPARE(text(u"preanimation"_s), QString());
}

void CourtroomPageTest::emotesAreChosenByTheirButtons()
{
    send(u"PV#1#CID#0#%"_s);
    QTRY_COMPARE(chosen(), u"*Normal Point"_s);
    QCOMPARE(text(u"preanimation"_s), QString());
    click(u"emote-2"_s);
    QCOMPARE(text(u"preanimation"_s), u"true"_s);
    click(u"emote-2"_s);
    QCOMPARE(text(u"preanimation"_s), QString());
    click(u"preanimation"_s);
    QCOMPARE(text(u"preanimation"_s), u"true"_s);
    click(u"emote-1"_s);
    QCOMPARE(text(u"preanimation"_s), QString());
}

void CourtroomPageTest::theEmoteUnderTheMouseIsShown()
{
    send(u"PV#1#CID#0#%"_s);
    QTRY_COMPARE(chosen(), u"*Normal Point"_s);
    const auto point = [this](const QString &id) {
        m_screen->ensurePolished();
        const auto *item = m_screen->item(id);
        QTest::mouseMove(m_window.get(), item->mapToScene(item->boundingRect().center()).toPoint());
        m_screen->ensurePolished();
    };
    point(u"say"_s);
    m_courtroom->setFlipped(true);
    point(u"emote-1"_s);
    // Not at once, for a mouse that only passes.
    QCOMPARE(text(u"emote.preview"_s), QString());
    QTRY_COMPARE(text(u"emote.preview.name"_s), u"Normal"_s);
    const auto layers = [this] {
        m_screen->ensurePolished();
        const auto *place = m_screen->item(u"emote-preview"_s);
        const auto *view
            = place != nullptr ? qobject_cast<ao::viewport::Viewport *>(place->childItems().value(0)) : nullptr;
        return view != nullptr ? view->layers() : QList<ao::viewport::Layer>();
    };
    QTRY_VERIFY(layers().size() == 1 && !layers().constFirst().picture.isEmpty());
    QVERIFY(layers().constFirst().isMirrored);
    // This one has no picture.
    point(u"emote-2"_s);
    QTRY_COMPARE(text(u"emote.preview.name"_s), u"Point"_s);
    QTRY_VERIFY(!text(u"emote.preview.missing"_s).isEmpty());
    // Nothing was chosen by it.
    QCOMPARE(chosen(), u"*Normal Point"_s);
    point(u"say"_s);
    QTRY_COMPARE(text(u"emote.preview"_s), QString());

    m_settings->showsEmotePreview.set(false);
    point(u"emote-1"_s);
    QTest::qWait(400);
    QCOMPARE(text(u"emote.preview"_s), QString());
}

void CourtroomPageTest::thePreviewHasAWindowOfItsOwn()
{
    m_web->serve(u"/base/characters/phoenix/(a)point.png"_s, ao::app::stubs::picture(Qt::red));
    send(u"PV#1#CID#0#%"_s);
    QTRY_COMPARE(chosen(), u"*Normal Point"_s);
    Q_EMIT m_screen->actionRequested(written(u"emote.hold(2)"_s));
    QCOMPARE(text(u"emote.preview.name"_s), u"Point"_s);
    click(u"emote-preview-window"_s);
    // It leaves the courtroom. What was looked at goes on in the window.
    QCOMPARE(m_places->inWindows(), QStringList{u"emote"_s});
    const auto isInCourtroom = [this] {
        m_screen->ensurePolished();
        return m_screen->item(u"emote-preview"_s) != nullptr;
    };
    QVERIFY(!isInCourtroom());
    {
        ao::app::PanelWindow window(*m_theme, u"emote"_s, m_courtroom, m_places, *m_pictures, *m_hotkeys);
        window.show();
        Screen &page = window.page();
        const auto shown = [&page](const QString &name) { return page.model().texts.value(name); };
        QCOMPARE(shown(u"emote.preview.name"_s), u"Point"_s);
        page.ensurePolished();
        QVERIFY(page.item(u"emote-preview"_s) != nullptr);
        QVERIFY(page.item(u"emote-preview-window"_s) == nullptr);

        click(u"emote-1"_s);
        QCOMPARE(shown(u"emote.preview.name"_s), u"Normal"_s);
        Q_EMIT m_screen->actionRequested(written(u"emote.hold(2)"_s));
        QCOMPARE(shown(u"emote.preview.name"_s), u"Point"_s);
        Q_EMIT m_screen->pointedAt(clickedIn(u"emotes"_s, u"id"_s, u"look"_s, u"1"_s).argument());
        QTest::qWait(300);
        QCOMPARE(shown(u"emote.preview.name"_s), u"Point"_s);
        QVERIFY(!isInCourtroom());
        // Another character.
        m_room->wear(u"Nobody"_s);
        QTRY_COMPARE(shown(u"emote.preview.name"_s), QString());
        m_room->wear({});
        QTRY_COMPARE(shown(u"emote.preview.name"_s), u"Normal"_s);
        Q_EMIT m_screen->actionRequested(written(u"emote.hold(2)"_s));
        window.hide();
    }
    m_places->close(u"emote"_s);
    // It went with its window.
    QVERIFY(!isInCourtroom());
    QCOMPARE(text(u"emote.preview"_s), QString());
}

void CourtroomPageTest::aHeldPreviewShowsEveryPicture()
{
    m_web->serve(u"/base/characters/phoenix/pointing.png"_s, ao::app::stubs::picture(Qt::red));
    m_web->serve(u"/base/characters/phoenix/(c)point.png"_s, ao::app::stubs::picture(Qt::yellow));
    send(u"PV#1#CID#0#%"_s);
    QTRY_COMPARE(chosen(), u"*Normal Point"_s);
    const auto rightClick = [this](const QString &id) {
        m_screen->ensurePolished();
        const auto *item = m_screen->item(id);
        QTest::mouseClick(m_window.get(), Qt::RightButton, {},
                          item->mapToScene(item->boundingRect().center()).toPoint());
    };
    rightClick(u"emote-1"_s);
    QCOMPARE(text(u"emote.preview.name"_s), u"Normal"_s);
    QCOMPARE(text(u"emote.preview.idle"_s), u"true"_s);
    // It has none.
    QCOMPARE(text(u"emote.preview.can.preanimation"_s), QString());

    rightClick(u"emote-2"_s);
    QCOMPARE(text(u"emote.preview.name"_s), u"Point"_s);
    click(u"emote-play-preanimation"_s);
    QCOMPARE(text(u"emote.preview.preanimation"_s), u"true"_s);
    QCOMPARE(text(u"emote.preview.idle"_s), QString());
    QTRY_COMPARE(text(u"emote.preview.can.after"_s), u"true"_s);
    click(u"emote-play-after"_s);
    QCOMPARE(text(u"emote.preview.after"_s), u"true"_s);
    QCOMPARE(text(u"emote.preview.missing"_s), QString());
    // The mouse on another one changes nothing, and nothing was chosen.
    Q_EMIT m_screen->pointedAt(clickedIn(u"emotes"_s, u"id"_s, u"look"_s, u"1"_s).argument());
    Q_EMIT m_screen->pointedAt({});
    QCOMPARE(text(u"emote.preview.name"_s), u"Point"_s);
    QCOMPARE(chosen(), u"*Normal Point"_s);
    // It goes along with what is chosen, and shows the same kind of picture where the emote has it.
    click(u"emote-1"_s);
    QCOMPARE(text(u"emote.preview.name"_s), u"Normal"_s);
    QCOMPARE(text(u"emote.preview.idle"_s), u"true"_s);
    click(u"emote-play-talking"_s);
    click(u"emote-2"_s);
    QCOMPARE(text(u"emote.preview.name"_s), u"Point"_s);
    QCOMPARE(text(u"emote.preview.talking"_s), u"true"_s);
    click(u"emote-preview-close"_s);
    QCOMPARE(text(u"emote.preview"_s), QString());
    click(u"emote-1"_s);
    QCOMPARE(text(u"emote.preview"_s), QString());
}

void CourtroomPageTest::anotherCharacterBringsItsEmotes()
{
    send(u"PV#1#CID#0#%"_s);
    QTRY_COMPARE(chosen(), u"*Normal Point"_s);
    m_room->wear(u"Maya"_s);
    QTRY_COMPARE(chosen(), u"*Happy"_s);
    m_courtroom->say();
    QTRY_VERIFY(!lastSaid().isEmpty());
    QCOMPARE(lastSaid().first(6).join(u'|'), u"1|-|Maya|happy||wit"_s);
}

void CourtroomPageTest::whoWatchesCannotSpeak()
{
    m_courtroom->write(u"Hello"_s);
    m_courtroom->say();
    send(u"PV#1#CID#-1#%"_s);
    QTRY_VERIFY(m_room->hasEntered());
    m_courtroom->say();
    QTest::qWait(100);
    QVERIFY(lastSaid().isEmpty());
}

void CourtroomPageTest::theStageGoesOnWithoutItsScreen()
{
    delete m_screen;
    QVERIFY(m_courtroom->viewports().scene.parentItem() == nullptr);
    send(u"MS#1#-#Phoenix#normal#Hello there#def#1#0#0#0#0#0#0#0#0#Nicky#-1#0#0#%"_s);
    QTRY_VERIFY(m_courtroom->stage().text().isFinished);
    openPage();
    QCOMPARE(text(u"chat.name"_s), u"Nicky"_s);
    QCOMPARE(m_courtroom->viewports().scene.parentItem(), m_screen->item(u"viewport"_s));
}

void CourtroomPageTest::aMissingCharacterShowsThePictureOfTheTheme()
{
    delete std::exchange(m_screen, nullptr);
    const QTemporaryDir folder;
    const auto write = [&folder](const QString &name, const QByteArray &content) {
        QFile file(folder.filePath(name));
        QVERIFY(file.open(QIODevice::WriteOnly) && file.write(content) == content.size());
    };
    write(u"gone.png"_s, ao::app::stubs::picture(Qt::magenta));
    write(u"layout.html"_s,
          R"(<html><head><meta name="missing-picture" content="gone.png"></head>)"
          R"(<body><screen name="courtroom"></screen></body></html>)");
    const auto theme = ao::ui::loadTheme(folder.path());
    QVERIFY2(theme.has_value(), theme.has_value() ? "" : qPrintable(theme.error().message));
    const QImage missing = (*theme)->missingPicture.image(0);
    m_screen = new Screen(*theme, u"courtroom"_s, {}, m_window->contentItem());
    m_page = new CourtroomPage(*m_screen, m_courtroom, m_places, *m_pictures, *m_hotkeys);
    send(u"MS#1#-#Nobody#nowhere#Hello there#def#1#0#0#0#0#0#0#0#0#Nicky#-1#0#0#%"_s);
    QTRY_VERIFY(std::ranges::any_of(m_courtroom->viewports().scene.layers(), [&missing](const auto &layer) {
        return layer.picture.image(0).cacheKey() == missing.cacheKey();
    }));
}

void CourtroomPageTest::oocIsReadAndWritten()
{
    const auto type = [this](const QByteArray &text) {
        for (const char letter : text) {
            QTest::keyClick(m_window.get(), letter);
        }
    };
    click(u"panel-ooc"_s);
    send(u"CT#Server#Welcome!\nBe nice.#1#%"_s);
    send(u"CT#Maya#hi#0#%"_s);
    QTRY_COMPARE(m_courtroom->oocLines().size(), 2);
    QTRY_VERIFY(m_screen->item(u"ooc-2"_s) != nullptr);
    QCOMPARE(m_courtroom->oocLines().at(0).text, u"Welcome!\nBe nice."_s);
    QVERIFY(m_courtroom->oocLines().at(0).isFromServer);

    // Without a name nothing is sent, and the name is what to write next.
    click(u"ooc-text"_s);
    type("/area 2");
    QTest::keyClick(m_window.get(), Qt::Key_Return);
    QTRY_COMPARE(m_screen->focusedId(), u"ooc-name"_s);
    QCOMPARE(text(u"ooc.text"_s), u"/area 2"_s);
    type("Nick");
    QCOMPARE(m_settings->oocName(), u"Nick"_s);
    click(u"ooc-text"_s);
    QTest::keyClick(m_window.get(), Qt::Key_Return);
    const auto wasSent = [this] {
        return std::ranges::any_of(*m_received, [](const QList<QVariant> &frame) {
            return frame.constFirst().toString() == u"CT#Nick#/area 2#%";
        });
    };
    QTRY_VERIFY(wasSent());
    QCOMPARE(text(u"ooc.text"_s), QString());

    for (int i = 0; i < 300; ++i) {
        send(u"CT#Maya#%1#0#%"_s.arg(i));
    }
    QTRY_COMPARE(m_courtroom->oocLines().constLast().text, u"299"_s);
    QCOMPARE(m_courtroom->oocLines().size(), 200);
}

ao::ui::Screen *CourtroomPageTest::question() const
{
    const QList<QQuickItem *> items = m_window->contentItem()->childItems();
    const auto screen = std::ranges::find_if(items, [](const QQuickItem *item) {
        const auto *page = qobject_cast<const ao::ui::Screen *>(item);
        return page != nullptr && page->isVisible() && page->model().texts.contains(u"link.address"_s);
    });
    return screen != items.end() ? qobject_cast<ao::ui::Screen *>(*screen) : nullptr;
}

QString CourtroomPageTest::askedFor() const
{
    (void)QTest::qWaitFor([this] { return question() != nullptr; });
    return question() != nullptr ? question()->model().texts.value(u"link.address"_s) : QString();
}

void CourtroomPageTest::answer(const QString &button)
{
    question()->ensurePolished();
    const auto *item = question()->item(button);
    QTest::mouseClick(m_window.get(), Qt::LeftButton, {}, item->mapToScene(item->boundingRect().center()).toPoint());
    QTRY_COMPARE(question(), nullptr);
}

void CourtroomPageTest::linksInTheLogOpen()
{
    QDesktopServices::setUrlHandler(u"https"_s, this, "takePage");
    const auto handlerGoes = qScopeGuard([] { QDesktopServices::unsetUrlHandler(u"https"_s); });
    m_opened.clear();
    send(u"MS#1#-#Phoenix#normal#https://example.com/\\c2red\\c0 x#def#1#0#0#0#0#0#0#0#0#N#-1#0#0#%"_s);
    QTRY_COMPARE(log().size(), 1);
    QStringList parts;
    for (const ao::ui::Model::Entry &part : m_page->model().lists.value(u"log.1"_s)) {
        parts.append(part.value(u"text"_s) + u'|' + part.value(u"link"_s));
    }
    const QString page = u"https://example.com/red"_s;
    QCOMPARE(parts, QStringList({u"https://example.com/|"_s + page, u"red|"_s + page, u" x|"_s}));
    m_screen->ensurePolished();
    const ao::ui::ElementItem *line = m_screen->item(u"log-1"_s);
    // After "N: ".
    QTest::mouseClick(m_window.get(), Qt::LeftButton, {}, line->mapToScene({80, 8}).toPoint());
    // The player sees where it leads first.
    QCOMPARE(askedFor(), page);
    QVERIFY(m_opened.isEmpty());
    answer(u"link-no"_s);
    QVERIFY(m_opened.isEmpty());
    Q_EMIT m_screen->actionRequested(clickedIn(u"log.1"_s, u"link"_s, u"link.open"_s, page));
    QCOMPARE(askedFor(), page);
    answer(u"link-yes"_s);
    QCOMPARE(m_opened, QStringList{page});
    // The address is no text of somebody else.
    QTest::ignoreMessage(QtWarningMsg, QRegularExpression(u"link.open does not take"_s));
    Q_EMIT m_screen->actionRequested(clickedIn(u"log.1"_s, u"text"_s, u"link.open"_s, page));
    for (const QString &other : {u"file:///C:/Windows/notepad.exe"_s, QString()}) {
        Q_EMIT m_screen->actionRequested(clickedIn(u"log.1"_s, u"link"_s, u"link.open"_s, other));
    }
    QTest::qWait(100);
    QCOMPARE(question(), nullptr);
}

void CourtroomPageTest::wordsCallThePlayer()
{
    m_settings->callwords.set(u"  , wright,Nick "_s);
    QSignalSpy called(m_courtroom.get(), &ao::app::Courtroom::playerCalled);
    const QString message = u"MS#1#-#Phoenix#normal#%1#def#1#0#0#0#0#0#0#0#0#N#-1#0#0#%"_s;
    send(message.arg(u"nothing here"_s));
    send(message.arg(u"Mr. WRIGHT and nick"_s));
    QTRY_COMPARE_WITH_TIMEOUT(log().size(), 2, 10000);
    const QList<ao::ui::Model::Entry> lines = m_page->model().lists.value(u"log"_s);
    QVERIFY(lines.at(0).value(u"called"_s).isEmpty());
    QVERIFY(!lines.at(1).value(u"called"_s).isEmpty());
    QCOMPARE(called.count(), 1);
    QCOMPARE(called.constFirst().constFirst().toString(), u"N: Mr. WRIGHT and nick"_s);
    QTRY_VERIFY(m_web->asked().join(u' ').contains(u"sfx-gallery"));
}

void CourtroomPageTest::moderatorsAreCalled()
{
    QSignalSpy called(m_courtroom.get(), &ao::app::Courtroom::playerCalled);
    send(u"ZZ#Somebody needs help#%"_s);
    QTRY_COMPARE(called.count(), 1);
    QCOMPARE(m_courtroom->oocLines().constLast().text, u"Somebody needs help"_s);
    m_settings->moderatorCalls.set(false);
    send(u"ZZ#Again#%"_s);
    QTRY_COMPARE(m_courtroom->oocLines().constLast().text, u"Again"_s);
    QCOMPARE(called.count(), 1);
}

void CourtroomPageTest::linksInOocOpen()
{
    QDesktopServices::setUrlHandler(u"https"_s, this, "takePage");
    const auto handlerGoes = qScopeGuard([] { QDesktopServices::unsetUrlHandler(u"https"_s); });
    m_opened.clear();
    click(u"panel-ooc"_s);
    send(u"CT#Server#\nRules:\nhttps://example.com/a_(b)?c=1.#1#%"_s);
    QTRY_VERIFY(m_screen->item(u"ooc-1"_s) != nullptr);
    m_screen->ensurePolished();
    const QQuickItem *line = m_screen->item(u"ooc-1"_s);
    // The name, an empty line, one with a word and one with the address.
    const double lineHeight = line->height() / 4;
    QCOMPARE_GT(lineHeight, 10);
    const QPointF start = line->mapToScene({0, 0});
    const auto clickAt = [this, start, lineHeight](double lines) {
        QTest::mouseClick(m_window.get(), Qt::LeftButton, {}, (start + QPointF(8, lines * lineHeight)).toPoint());
    };
    clickAt(2.5);
    QVERIFY(m_opened.isEmpty());
    clickAt(3.5);
    QCOMPARE(askedFor(), u"https://example.com/a_(b)?c=1"_s);
    QTest::keyClick(m_window.get(), Qt::Key_Escape);
    QTRY_COMPARE(question(), nullptr);
    clickAt(3.5);
    QCOMPARE(askedFor(), u"https://example.com/a_(b)?c=1"_s);
    // Nothing below it can be clicked.
    const QPointer<ao::ui::Screen> asked = question();
    clickAt(3.5);
    QTest::qWait(100);
    QVERIFY(asked != nullptr);
    QCOMPARE(question(), asked.get());
    answer(u"link-yes"_s);
    QCOMPARE(m_opened, QStringList{u"https://example.com/a_(b)?c=1"_s});
}

void CourtroomPageTest::logAndOocAreCopied()
{
    const auto copied = [this](const QString &from, const QString &to) {
        m_screen->ensurePolished();
        const QQuickItem *first = m_screen->item(from);
        const QQuickItem *last = m_screen->item(to);
        const QPoint start = first->mapToScene({1, 2}).toPoint();
        const QPoint end = last->mapToScene({last->width() - 1, last->height() - 2}).toPoint();
        QTest::mousePress(m_window.get(), Qt::LeftButton, {}, start);
        QTest::mouseMove(m_window.get(), end);
        QTest::mouseRelease(m_window.get(), Qt::LeftButton, {}, end);
        QGuiApplication::clipboard()->clear();
        QTest::keySequence(m_window.get(), QKeySequence::Copy);
        return QGuiApplication::clipboard()->text();
    };
    send(u"MC#songs/Trial.opus#1#Sis#1#0#0#%"_s);
    send(u"MC#songs/Other.opus#1#Sis#1#0#0#%"_s);
    QTRY_COMPARE(log().size(), 2);
    const auto lines = m_page->model().lists.value(u"log"_s);
    const auto idOf = [&lines](qsizetype i) { return u"log-"_s + lines.at(i).value(u"id"_s); };
    QTRY_VERIFY(m_screen->item(idOf(1)) != nullptr);
    QCOMPARE(copied(idOf(0), idOf(1)), u"Sis has played a song: Trial\nSis has played a song: Other"_s);

    click(u"panel-ooc"_s);
    send(u"CT#Server#Read https://example.com first.\nBe nice.#1#%"_s);
    send(u"CT#Maya#hi#0#%"_s);
    QTRY_VERIFY(m_screen->item(u"ooc-2"_s) != nullptr);
    QCOMPARE(copied(u"ooc-1"_s, u"ooc-2"_s), u"Server\nRead https://example.com first.\nBe nice.\nMaya\nhi"_s);
}

// While the program is busy, keys arrive before the page is drawn again.
void CourtroomPageTest::theNextCommandStartsAnew()
{
    m_courtroom->setOocName(u"Nick"_s);
    click(u"panel-ooc"_s);
    click(u"ooc-text"_s);
    for (const char letter : QByteArray("/login\r/gas\r")) {
        QTest::sendKeyEvent(QTest::Click, m_window.get(), letter == '\r' ? Qt::Key_Return : Qt::Key_unknown,
                            letter == '\r' ? QString() : QString(QLatin1Char(letter)), Qt::NoModifier);
    }
    const auto sent = [this] {
        QStringList texts;
        for (const QList<QVariant> &frame : std::as_const(*m_received)) {
            if (frame.constFirst().toString().startsWith(u"CT#")) {
                texts.append(frame.constFirst().toString());
            }
        }
        return texts;
    };
    QTRY_COMPARE(sent().size(), 2);
    QCOMPARE(sent(), (QStringList{u"CT#Nick#/login#%"_s, u"CT#Nick#/gas#%"_s}));
}

void CourtroomPageTest::theLogTellsWhatHappened()
{
    send(u"MS#1#-#Phoenix#normal#Some \\c2red\\c0 text#def#1#0#0#0#2#0#0#0#0##-1#0#0#%"_s);
    send(u"MS#1#-#Phoenix#normal##def#1#0#1#0#0#0#0#0#0#Maya#-1#0#0#%"_s);
    send(u"MS#1#-#Phoenix#normal# #def#1#0#1#0#0#0#0#0#0#Maya#-1#0#0#%"_s);
    QTRY_COMPARE_WITH_TIMEOUT(
        log(),
        QStringList({u"Nick shout: OBJECTION!"_s, u"Nick: <inherit>Some <var(--chat-red, inherit)>red<inherit> text"_s,
                     u"Maya: "_s}),
        10000);
    send(u"MC#songs/Trial.opus#1#Sis#1#0#0#%"_s);
    send(u"MC#~stop.mp3#1##1#0#0#%"_s);
    // Nobody asked for this one.
    send(u"MC#a.mp3#-1##1#0#0#%"_s);
    QTRY_COMPARE(log().size(), 5);
    QCOMPARE(log().sliced(3), QStringList({u"Sis song: Trial"_s, u"Maya silence: "_s}));

    // Many lines leave the newest in view, and the oldest go.
    for (int i = 0; i < 250; ++i) {
        send(u"MC#%1.mp3#1##1#0#0#%"_s.arg(i));
    }
    QTRY_COMPARE(log().constLast(), u"Maya song: 249"_s);
    QCOMPARE(log().size(), 200);
    m_screen->ensurePolished();
    const auto isInView = [this](const QString &id) {
        const auto *line = m_screen->item(id);
        const auto *panel = m_screen->item(u"log"_s);
        return line != nullptr && panel != nullptr
            && panel->mapRectToScene(panel->boundingRect()).contains(line->mapRectToScene(line->boundingRect()));
    };
    const QString newest = m_page->model().lists.value(u"log"_s).constLast().value(u"id"_s);
    QVERIFY(isInView(u"log-"_s + newest));
    // In its own part of the page.
    QVERIFY(m_screen->item(u"log"_s)->mapToScene({}).x() > m_courtroom->viewports().scene.mapToScene({}).x());
}

void CourtroomPageTest::noOwnMessageKeepsWaitingInTheLog()
{
    const auto waiting = [this] { return std::ranges::count_if(m_courtroom->log(), &ao::app::LogLine::isWaiting); };
    send(u"PV#1#CID#0#%"_s);
    QTRY_COMPARE(text(u"showname.usual"_s), u"Nick"_s);
    send(u"MS#1#-#Maya#happy#Longer than a moment#def#1#0#1#0#0#0#0#0#0##-1#0#0#%"_s);
    send(u"MS#1#-#Phoenix#normal#Me#def#1#0#0#0#0#0#0#0#0##-1#0#0#%"_s);
    QTRY_COMPARE(waiting(), 1);

    // Another character before it plays.
    send(u"PV#1#CID#1#%"_s);
    QTRY_COMPARE(m_room->character(), 1);
    QCOMPARE(waiting(), 1);
    QTRY_COMPARE(waiting(), 0);
    QCOMPARE(log().constLast(), u"Nick own: Me"_s);

    // More than the stage keeps: the first ones do not play, but they were said.
    constexpr int many = 210;
    for (int i = 0; i < many; ++i) {
        send(u"MS#1#-#Maya#happy#message %1#def#1#0#1#0#0#0#0#0#0##-1#0#0#%"_s.arg(i));
    }
    QTRY_COMPARE(m_courtroom->log().constLast().text, u"message 209"_s);
    QCOMPARE(waiting(), static_cast<qsizetype>(m_courtroom->stage().waiting()));
    const QList<ao::app::LogLine> lines = m_courtroom->log();
    for (int i = 0; i < many; ++i) {
        const QString said = u"message %1"_s.arg(i);
        QCOMPARE(std::ranges::count(lines, said, &ao::app::LogLine::text), 1);
    }
}

// Every message has a list of its own beside the list of lines. One's own are listed before they play.
void CourtroomPageTest::theLogTakesManyMessages()
{
    send(u"PV#1#CID#0#%"_s);
    QTRY_COMPARE(text(u"showname.usual"_s), u"Nick"_s);
    constexpr int many = 250;
    for (int i = 0; i < many; ++i) {
        send(u"MS#1#-#Phoenix#normal#message %1#def#1#0#0#0#0#0#0#0#0##-1#0#0#%"_s.arg(i));
    }
    const auto lines = [this] { return m_page->model().lists.value(u"log"_s); };
    QTRY_VERIFY(!lines().isEmpty() && lines().constLast().value(u"text"_s) == u"message 249"_s);
    QCOMPARE(lines().size(), m_courtroom->log().size());
    for (const ao::ui::Model::Entry &line : lines()) {
        QVERIFY(m_page->model().lists.contains(u"log."_s + line.value(u"id"_s)));
    }
}

void CourtroomPageTest::ownMessagesWaitInTheLog()
{
    send(u"PV#1#CID#0#%"_s);
    QTRY_COMPARE(text(u"showname.usual"_s), u"Nick"_s);
    send(u"MS#1#-#Maya#happy#Longer than a moment#def#1#0#1#0#0#0#0#0#0##-1#0#0#%"_s);
    send(u"MS#1#-#Phoenix#normal#Me#def#1#0#0#0#0#0#0#0#0##-1#0#0#%"_s);
    QTRY_COMPARE(log(), QStringList({u"Maya: Longer than a moment"_s, u"Nick own waiting: Me"_s}));
    QTRY_COMPARE(log(), QStringList({u"Maya: Longer than a moment"_s, u"Nick own: Me"_s}));
}

void CourtroomPageTest::theShownameIsThePlayers()
{
    send(u"PV#1#CID#0#%"_s);
    QTRY_COMPARE(text(u"showname.usual"_s), u"Nick"_s);
    click(u"showname"_s);
    for (const char letter : QByteArray("Ace")) {
        QTest::keyClick(m_window.get(), letter);
    }
    QCOMPARE(m_settings->showname(), u"Ace"_s);
    m_courtroom->write(u"Hello"_s);
    m_courtroom->say();
    QTRY_COMPARE(lastSaid().value(15), u"Ace"_s);
    m_courtroom->playSong(u"a.mp3"_s);
    const auto wasSent = [this] {
        return std::ranges::any_of(*m_received, [](const QList<QVariant> &frame) {
            return frame.constFirst().toString() == u"MC#a.mp3#0#Ace#%";
        });
    };
    QTRY_VERIFY(wasSent());
}

// OOC and the volume in a panel that only this theme has.
void CourtroomPageTest::aThemeCanPutAnythingIntoOnePanel()
{
    const QTemporaryDir folder;
    const QDir source(u":/themes/default"_s);
    QDirIterator files(source.path(), QDir::Files, QDirIterator::Subdirectories);
    while (files.hasNext()) {
        QFile file(files.next());
        QVERIFY(file.open(QIODevice::ReadOnly));
        const QString name = source.relativeFilePath(file.fileName());
        QByteArray text = file.readAll();
        const QByteArray both = R"(<div class="talk" if="panel.talk"><module src="modules/ooc.html"></module>)"
                                R"(<module src="modules/volume.html"></module></div>)";
        if (name == u"screens/courtroom.html" || name == u"screens/panel.html") {
            const QByteArray log = R"(<module src="modules/log.html" if="panel.log"></module>)";
            QVERIFY(text.contains(log));
            text.replace(log, QByteArray(log + both));
        }
        if (name == u"layout.html") {
            const QByteArray panel = R"(<meta name="panel" content="talk" title="Talk and sound" size="420 600">)";
            text.replace("<head>", QByteArray("<head>" + panel));
        }
        const QString copy = folder.filePath(name);
        QVERIFY(QDir().mkpath(QFileInfo(copy).path()));
        QFile written(copy);
        QVERIFY(written.open(QIODevice::WriteOnly));
        written.write(text);
    }
    const auto original = std::exchange(m_theme, ao::ui::loadTheme(folder.path()));
    const auto restore = qScopeGuard([this, original] { m_theme = original; });
    QVERIFY2(m_theme.has_value(), m_theme.has_value() ? "" : qPrintable(m_theme.error().message));
    delete m_screen;
    openPage();

    const auto worksOn = [this](Screen &screen) {
        screen.ensurePolished();
        QVERIFY(screen.item(u"ooc-text"_s) != nullptr);
        QVERIFY(screen.item(u"volume-master"_s) != nullptr);
        Q_EMIT screen.valueEdited(u"ooc.text"_s, typed(u"hello"_s));
        QCOMPARE(m_courtroom->oocText(), u"hello"_s);
        m_courtroom->writeOoc({});
        const int volume = m_settings->masterVolume() == 30 ? 40 : 30;
        Q_EMIT screen.valueEdited(u"audio.master"_s, typed(QString::number(volume)));
        QCOMPARE(m_settings->masterVolume(), volume);
    };
    // The first that the theme names.
    QCOMPARE(text(u"panel"_s), u"talk"_s);
    worksOn(*m_screen);
    Q_EMIT m_screen->actionRequested(written(u"window(talk)"_s));
    QCOMPARE(m_places->inWindows(), QStringList{u"talk"_s});
    ao::app::PanelWindow window(*m_theme, u"talk"_s, m_courtroom, m_places, *m_pictures, *m_hotkeys);
    window.show();
    QVERIFY(window.title().startsWith(u"Talk and sound"));
    QCOMPARE(window.size(), QSize(420, 600));
    worksOn(window.page());
}

void CourtroomPageTest::aPanelWindowHasAllThatTheCourtroomHas()
{
    send(u"PV#1#CID#0#%"_s);
    QTRY_COMPARE(chosen(), u"*Normal Point"_s);
    ao::app::PanelWindow window(*m_theme, u"log"_s, m_courtroom, m_places, *m_pictures, *m_hotkeys);
    const auto &there = window.page().model();
    const auto &here = m_page->model();
    for (const QString &name : here.texts.keys()) {
        // Which tab is in front.
        QVERIFY2(there.texts.contains(name) || name.startsWith(u"panel."), qPrintable(name));
    }
    QCOMPARE(there.lists.value(u"emotes"_s), here.lists.value(u"emotes"_s));
    Q_EMIT window.page().actionRequested(written(u"emote(2)"_s));
    QCOMPARE(chosen(), u"Normal *Point"_s);
    Q_EMIT window.page().valueEdited(u"say"_s, typed(u"Hello"_s));
    QCOMPARE(text(u"say"_s), u"Hello"_s);
    // What the theme wants to see with an action.
    QCOMPARE(text(u"over.evidence"_s), QString());
    Q_EMIT window.page().actionRequested(written(u"evidence.open(0)"_s));
    QCOMPARE(text(u"over.evidence"_s), u"true"_s);
}

QTEST_MAIN(CourtroomPageTest)

#include "tst_courtroompage.moc"
