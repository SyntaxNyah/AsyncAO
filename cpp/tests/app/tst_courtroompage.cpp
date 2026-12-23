#include "app/chattext.h"
#include "app/connections.h"
#include "app/courtroom.h"
#include "app/courtroompage.h"
#include "app/media.h"
#include "app/pictures.h"
#include "app/room.h"
#include "stubs.h"
#include "ui/elementitem.h"
#include "ui/theme.h"

#include <QBuffer>
#include <QImage>
#include <QQuickWindow>
#include <QSignalSpy>
#include <QTemporaryDir>
#include <QTest>
#include <QWebSocket>
#include <QWebSocketServer>

#include <algorithm>
#include <memory>

using namespace Qt::StringLiterals;
using ao::app::Connections;
using ao::app::Courtroom;
using ao::app::CourtroomPage;
using ao::app::Media;
using ao::app::Pictures;
using ao::app::Room;
using ao::app::stubs::PasswordStub;
using ao::app::stubs::WebStub;
using ao::config::Settings;
using ao::passwords::PasswordStore;
using ao::ui::Screen;

namespace {

constexpr QSize windowSize(1280, 720);

QByteArray picture(const QColor &color)
{
    QImage image(8, 8, QImage::Format_ARGB32);
    image.fill(color);
    QByteArray bytes;
    QBuffer buffer(&bytes);
    buffer.open(QIODevice::WriteOnly);
    image.save(&buffer, "PNG");
    return bytes;
}

} // namespace

// A server on this computer sends messages and gets those of the player.
class CourtroomPageTest : public QObject
{
    Q_OBJECT

public:
    static void initMain() { qputenv("QT_QPA_PLATFORM", "offscreen"); }

private Q_SLOTS:
    void initTestCase();
    void init();
    void cleanup();

    void aMessageIsShown();
    void aMessageHasItsColor();
    void aMessageFollowsItsWholeStyle();
    void anEmptyThemeWorks();
    void theChosenEmoteIsSent();
    void emotesAreChosenByTheirButtons();
    void anotherCharacterBringsItsEmotes();
    void whoWatchesCannotSpeak();
    void theStageGoesOnWithoutItsScreen();
    void oocIsReadAndWritten();

private:
    void openPage();
    void send(const QString &frame) { m_player->sendTextMessage(frame); }
    [[nodiscard]] QString text(const QString &name) const { return m_page->model().texts.value(name); }
    // The last message the server got from the player, in its parts.
    [[nodiscard]] QStringList lastSaid() const;
    [[nodiscard]] QString chosen() const;
    void click(const QString &id);

    std::unique_ptr<QTemporaryDir> m_folder;
    std::unique_ptr<Settings> m_settings;
    std::unique_ptr<PasswordStore> m_passwords;
    std::unique_ptr<WebStub> m_web;
    std::unique_ptr<QWebSocketServer> m_game;
    std::unique_ptr<QWebSocket> m_player;
    std::unique_ptr<QSignalSpy> m_received;
    std::unique_ptr<Connections> m_connections;
    std::unique_ptr<Media> m_media;
    std::unique_ptr<Pictures> m_pictures;
    std::unique_ptr<ao::audio::Player> m_sound;
    std::shared_ptr<Room> m_room;
    std::shared_ptr<Courtroom> m_courtroom;
    std::unique_ptr<QQuickWindow> m_window;
    // The screen belongs to the window, and the page to the screen.
    Screen *m_screen = nullptr;
    CourtroomPage *m_page = nullptr;
    ao::ui::LoadedTheme m_theme;
};

void CourtroomPageTest::initTestCase()
{
    m_theme = ao::ui::loadTheme(u":/themes/default"_s);
    QVERIFY2(m_theme.has_value(), m_theme.has_value() ? "" : qPrintable(m_theme.error().message));
}

void CourtroomPageTest::init()
{
    m_folder = std::make_unique<QTemporaryDir>();
    m_settings = std::make_unique<Settings>(m_folder->filePath(u"settings.json"_s));
    m_settings->proxyMode.set(ao::network::ProxyMode::Direct);
    m_passwords = std::make_unique<PasswordStore>(std::make_unique<PasswordStub>());
    m_web = std::make_unique<WebStub>();
    QVERIFY(m_web->isListening());
    m_web->answerWith({{.status = "404 Not Found", .body = {}}});
    m_web->serve(u"/base/characters/phoenix/char.ini"_s,
                 "[Options]\nshowname=Nick\nside=def\n[Emotions]\nnumber=2\n1=Normal#-#normal#0#1\n"
                 "2=Point#pointing#point#1#1\n[SoundN]\n2=sfx-objection\n[SoundT]\n2=3\n");
    m_web->serve(u"/base/characters/maya/char.ini"_s, "[Emotions]\nnumber=1\n1=Happy#-#happy#0#1\n");
    m_web->serve(u"/base/background/court/defenseempty.png"_s, picture(Qt::blue));
    m_web->serve(u"/base/characters/phoenix/(a)normal.png"_s, picture(Qt::green));
    m_game = std::make_unique<QWebSocketServer>(u"test"_s, QWebSocketServer::NonSecureMode);
    QVERIFY(m_game->listen(QHostAddress::LocalHost));
    m_connections = std::make_unique<Connections>();
    m_media = std::make_unique<Media>(*m_settings, *m_passwords, ao::media::MediaOptions(), QString());
    m_pictures = std::make_unique<Pictures>(m_media->manager());
    m_sound = std::make_unique<ao::audio::Player>(ao::audio::Player::Device::None);

    const QUrl url(u"ws://127.0.0.1:%1"_s.arg(m_game->serverPort()));
    m_room = std::make_shared<Room>(m_connections->create({.url = url, .proxy = {}, .hardwareId = u"id"_s}),
                                    ao::app::RoomServer{.url = url, .name = u"Court"_s, .listedName = {}});
    const QSignalSpy ready(m_room.get(), &Room::ready);
    m_room->open();
    QTRY_VERIFY(m_game->hasPendingConnections());
    m_player.reset(m_game->nextPendingConnection());
    m_received = std::make_unique<QSignalSpy>(m_player.get(), &QWebSocket::textMessageReceived);
    for (const QString &frame :
         {u"decryptor#34#%"_s, u"ID#1#akashi#1#%"_s, u"PN#2#100#%"_s, u"FL#cccc_ic_support#deskmod#flipping#%"_s,
          u"ASS#http://127.0.0.1:%1/base/#%"_s.arg(m_web->port()), u"SI#2#0#0#%"_s, u"SC#Phoenix#Maya#%"_s,
          u"SM#Lobby#a.mp3#%"_s, u"BN#court#%"_s, u"DONE#%"_s}) {
        send(frame);
    }
    QTRY_COMPARE(ready.size(), 1);
    m_media->useServer(m_room->assets().base());
    m_courtroom = std::make_shared<Courtroom>(m_room, *m_settings, m_media->manager(), *m_sound);
    m_window = std::make_unique<QQuickWindow>();
    m_window->resize(windowSize);
    openPage();
    m_window->show();
    QVERIFY(QTest::qWaitForWindowExposed(m_window.get()));
}

void CourtroomPageTest::openPage()
{
    m_screen = new Screen(*m_theme, u"courtroom"_s, {}, m_window->contentItem());
    m_page = new CourtroomPage(*m_screen, m_courtroom, *m_pictures);
    m_screen->setSize(windowSize);
    m_screen->ensurePolished();
}

void CourtroomPageTest::cleanup()
{
    m_window.reset();
    m_courtroom.reset();
    m_room.reset();
    m_sound.reset();
    m_pictures.reset();
    m_media.reset();
    m_connections.reset();
    m_received.reset();
    m_player.reset();
    m_game.reset();
    m_web.reset();
    m_passwords.reset();
    m_settings.reset();
}

QStringList CourtroomPageTest::lastSaid() const
{
    for (qsizetype i = m_received->size() - 1; i >= 0; --i) {
        const QString frame = m_received->at(i).constFirst().toString();
        if (frame.startsWith(u"MS#")) {
            return frame.split(u'#').sliced(1);
        }
    }
    return {};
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

void CourtroomPageTest::click(const QString &id)
{
    m_screen->ensurePolished();
    const auto *item = m_screen->item(id);
    QVERIFY2(item != nullptr, qPrintable(id));
    QTest::mouseClick(m_window.get(), Qt::LeftButton, {}, item->mapToScene(item->boundingRect().center()).toPoint());
}

void CourtroomPageTest::aMessageIsShown()
{
    send(u"MS#1#-#Phoenix#normal#Hello there#def#1#0#0#0#0#0#0#0#0#Nicky#-1#0#0#%"_s);
    QTRY_COMPARE(text(u"chat.name"_s), u"Nicky"_s);
    QTRY_VERIFY(!text(u"chat.finished"_s).isEmpty());
    QCOMPARE(m_courtroom->stage().text().text.text, u"Hello there"_s);
    QTRY_COMPARE(m_courtroom->viewport().layers().size(), 2);
    // It fills the stage of the page.
    QCOMPARE(m_courtroom->viewport().parentItem(), m_screen->item(u"viewport"_s));
    QVERIFY(m_courtroom->viewport().width() > 600);
    QCOMPARE(m_courtroom->viewport().size(), m_screen->item(u"viewport"_s)->size());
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
    text.followStyle(style);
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
    m_page = new CourtroomPage(*m_screen, m_courtroom, *m_pictures);
    m_screen->setSize(windowSize);
    m_screen->ensurePolished();
    send(u"MS#1#-#Phoenix#normal#Hello#def#1#0#0#0#0#0#0#0#0#Nicky#-1#0#0#%"_s);
    send(u"CT#Maya#Hi#%"_s);
    QTRY_VERIFY(!text(u"chat.finished"_s).isEmpty());
    for (const QString &action : {u"emote(1)"_s, u"preanimation"_s, u"say"_s, u"ooc-say"_s}) {
        Q_EMIT m_screen->actionRequested(action);
        m_screen->ensurePolished();
    }
    (void)m_window->grabWindow();
}

void CourtroomPageTest::theChosenEmoteIsSent()
{
    send(u"PV#1#CID#0#%"_s);
    QTRY_COMPARE(chosen(), u"*Normal Point"_s);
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
    QVERIFY(m_courtroom->viewport().parentItem() == nullptr);
    send(u"MS#1#-#Phoenix#normal#Hello there#def#1#0#0#0#0#0#0#0#0#Nicky#-1#0#0#%"_s);
    QTRY_VERIFY(m_courtroom->stage().text().isFinished);
    openPage();
    QCOMPARE(text(u"chat.name"_s), u"Nicky"_s);
    QCOMPARE(m_courtroom->viewport().parentItem(), m_screen->item(u"viewport"_s));
}

void CourtroomPageTest::oocIsReadAndWritten()
{
    const auto type = [this](const QByteArray &text) {
        for (const char letter : text) {
            QTest::keyClick(m_window.get(), letter);
        }
    };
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

QTEST_MAIN(CourtroomPageTest)

#include "tst_courtroompage.moc"
