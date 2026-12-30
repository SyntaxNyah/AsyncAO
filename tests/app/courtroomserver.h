// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "app/connections.h"
#include "app/courtroom.h"
#include "app/courtroompage.h"
#include "app/media.h"
#include "app/panelplaces.h"
#include "app/pictures.h"
#include "app/room.h"
#include "input.h"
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

#include <memory>
#include <utility>

namespace ao::app::stubs {

using namespace Qt::StringLiterals;
using ao::config::Settings;
using ao::passwords::PasswordStore;
using ao::ui::Screen;

inline constexpr QSize windowSize(1280, 720);

inline QByteArray picture(const QColor &color)
{
    QImage image(8, 8, QImage::Format_ARGB32);
    image.fill(color);
    QByteArray bytes;
    QBuffer buffer(&bytes);
    buffer.open(QIODevice::WriteOnly);
    image.save(&buffer, "PNG");
    return bytes;
}

// A server on this computer sends messages and gets those of the player, and the page of the courtroom shows them.
class CourtroomTest : public QObject
{
protected:
    void loadDefaultTheme();
    // Connects to the server and opens the page. The player has not picked a character yet.
    void enter(const QString &features = QStringLiteral("cccc_ic_support#deskmod#flipping"),
               const QString &areasAndMusic = QStringLiteral("Lobby#a.mp3"));
    // The player connects, and gets everything up to DONE.
    void accept(const QString &features, const QString &areasAndMusic = QStringLiteral("Lobby#a.mp3"));
    void leave();
    void openPage();
    void send(const QString &frame) { m_player->sendTextMessage(frame); }
    [[nodiscard]] QString text(const QString &name) const { return shownIn(m_page->model(), name); }
    // The last message the server got from the player, in its parts.
    [[nodiscard]] QStringList lastSaid() const;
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
    std::unique_ptr<ao::audio::AudioPlayer> m_sound;
    std::unique_ptr<Inventory> m_inventory;
    std::shared_ptr<Room> m_room;
    std::shared_ptr<Courtroom> m_courtroom;
    std::shared_ptr<PanelPlaces> m_places;
    std::unique_ptr<ao::app::Hotkeys> m_hotkeys;
    std::unique_ptr<QQuickWindow> m_window;
    // The screen belongs to the window, and the page to the screen.
    Screen *m_screen = nullptr;
    CourtroomPage *m_page = nullptr;
    ao::ui::LoadedTheme m_theme;
};

inline void CourtroomTest::loadDefaultTheme()
{
    m_theme = ao::ui::loadTheme(u":/themes/default"_s);
    QVERIFY2(m_theme.has_value(), m_theme.has_value() ? "" : qPrintable(m_theme.error().message));
}

inline void CourtroomTest::enter(const QString &features, const QString &areasAndMusic)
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
    m_sound = std::make_unique<ao::audio::AudioPlayer>(ao::audio::AudioPlayer::Device::None);

    const QUrl url(u"ws://127.0.0.1:%1"_s.arg(m_game->serverPort()));
    m_room = std::make_shared<Room>(
        [this, url] { return m_connections->create({.url = url, .proxy = {}, .hardwareId = u"id"_s}); },
        ao::app::ServerInfo{.url = url, .name = u"Court"_s, .listedName = {}});
    const QSignalSpy ready(m_room.get(), &Room::ready);
    m_room->open();
    accept(features, areasAndMusic);
    QTRY_COMPARE(ready.size(), 1);
    m_media->useServer(m_room->assets().base(), m_room->server().name);
    m_inventory = std::make_unique<Inventory>(m_folder->filePath(u"inventories"_s));
    m_courtroom
        = std::make_shared<Courtroom>(m_room, *m_settings, *m_passwords, *m_inventory, m_media->manager(), *m_sound);
    m_places = std::make_shared<PanelPlaces>();
    m_hotkeys = std::make_unique<ao::app::Hotkeys>(*m_settings);
    m_window = std::make_unique<QQuickWindow>();
    m_window->resize(windowSize);
    openPage();
    m_window->show();
    QVERIFY(QTest::qWaitForWindowExposed(m_window.get()));
}

inline void CourtroomTest::accept(const QString &features, const QString &areasAndMusic)
{
    QTRY_VERIFY(m_game->hasPendingConnections());
    m_player.reset(m_game->nextPendingConnection());
    m_received = std::make_unique<QSignalSpy>(m_player.get(), &QWebSocket::textMessageReceived);
    for (const QString &frame :
         {u"decryptor#34#%"_s, u"ID#1#akashi#1#%"_s, u"PN#2#100#%"_s, u"FL#%1#%"_s.arg(features),
          u"ASS#http://127.0.0.1:%1/base/#%"_s.arg(m_web->port()), u"SI#2#0#0#%"_s, u"SC#Phoenix#Maya#%"_s,
          u"SM#%1#%"_s.arg(areasAndMusic), u"BN#court#%"_s, u"DONE#%"_s}) {
        send(frame);
    }
}

inline void CourtroomTest::openPage()
{
    m_screen = new Screen(*m_theme, u"courtroom"_s, {}, m_window->contentItem());
    m_page = new CourtroomPage(*m_screen, m_courtroom, m_places, *m_pictures, *m_hotkeys);
    m_screen->setSize(windowSize);
    m_screen->ensurePolished();
}

inline void CourtroomTest::leave()
{
    m_window.reset();
    m_hotkeys.reset();
    m_courtroom.reset();
    m_places.reset();
    m_inventory.reset();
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

inline QStringList CourtroomTest::lastSaid() const
{
    for (qsizetype i = m_received->size() - 1; i >= 0; --i) {
        const QString frame = m_received->at(i).constFirst().toString();
        if (frame.startsWith(u"MS#")) {
            return frame.split(u'#').sliced(1);
        }
    }
    return {};
}

inline void CourtroomTest::click(const QString &id)
{
    m_screen->ensurePolished();
    const auto *item = m_screen->item(id);
    QVERIFY2(item != nullptr, qPrintable(id));
    QTest::mouseClick(m_window.get(), Qt::LeftButton, {}, item->mapToScene(item->boundingRect().center()).toPoint());
}

} // namespace ao::app::stubs
