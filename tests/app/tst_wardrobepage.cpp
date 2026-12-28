// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/connections.h"
#include "app/media.h"
#include "app/pictures.h"
#include "app/room.h"
#include "app/wardrobepage.h"
#include "input.h"
#include "stubs.h"
#include "ui/elementitem.h"
#include "ui/theme.h"

#include <QBuffer>
#include <QElapsedTimer>
#include <QImage>
#include <QQuickWindow>
#include <QSignalSpy>
#include <QTemporaryDir>
#include <QTest>
#include <QWebSocket>
#include <QWebSocketServer>

#include <memory>
#include <optional>

using namespace Qt::StringLiterals;
using ao::app::Connections;
using ao::app::Media;
using ao::app::Pictures;
using ao::app::Room;
using ao::app::WardrobePage;
using ao::app::stubs::PasswordStub;
using ao::app::stubs::WebStub;
using ao::config::Settings;
using ao::network::ProxyMode;
using ao::passwords::PasswordStore;
using ao::ui::Screen;
using ao::wardrobe::Wardrobe;

namespace {

constexpr QSize windowSize(1280, 720);

} // namespace

class WardrobePageTest : public QObject
{
    Q_OBJECT

private Q_SLOTS:
    void initTestCase();
    void init();
    void cleanup();

    void oneClickTakesAFreeCharacter();
    void aTakenCharacterIsWorn();
    void wearingWithoutACharacterPicksOneFirst();
    void spectating();
    void theThemeGetsNothingTyped();
    void anEmptyThemeWorks();
    void iconsAskedForLastComeFirst();
    void iconsComeFromTheServer();
    void iniswapsComeFromTheServersList();
    void charactersAreSavedInFolders();
    void aFolderIsNamedAndColoured();
    void formsCloseWithoutSaving();
    void aFolderIsDeletedWithOrWithoutItsCharacters();
    void nicknamesAndRemoving();
    void typedNamesAreAdded();
    void searchingAndSorting();
    void whatIsFoundKeepsItsCard();
    void whatIsNotFoundIsUpToDateLater();
    void theKeyboardMovesPicksAndCloses();
    void speed();

private:
    void open(const QStringList &characters);
    void send(const QString &frame) { m_player->sendTextMessage(frame); }
    [[nodiscard]] QString text(const QString &name) const { return shownIn(m_page->model(), name); }
    // The names on the cards, with a star in front of the selected one.
    [[nodiscard]] QString cards() const;
    // One value of the card with that name.
    [[nodiscard]] QString card(const QString &name, const QString &value) const;
    [[nodiscard]] QString folders() const;
    [[nodiscard]] bool shows(const QString &id);
    void click(const QString &id);
    // Under the mouse, where it can be clicked.
    [[nodiscard]] std::optional<QPoint> pointAt(const QString &id);
    void doubleClick(const QString &id);
    void hover(const QString &id);
    void type(const QString &id, const QString &text);
    void press(Qt::Key key);
    void act(const QString &action) { Q_EMIT m_screen->actionRequested(written(action)); }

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
    std::unique_ptr<Wardrobe> m_wardrobe;
    std::shared_ptr<Room> m_room;
    std::unique_ptr<QQuickWindow> m_window;
    // The screen belongs to the window, and the page to the screen.
    Screen *m_screen = nullptr;
    WardrobePage *m_page = nullptr;
    ao::ui::LoadedTheme m_theme;
};

void WardrobePageTest::initTestCase()
{
    m_theme = ao::ui::loadTheme(u":/themes/default"_s);
    QVERIFY2(m_theme.has_value(), m_theme.has_value() ? "" : qPrintable(m_theme.error().message));
}

void WardrobePageTest::init()
{
    m_folder = std::make_unique<QTemporaryDir>();
    m_settings = std::make_unique<Settings>(m_folder->filePath(u"settings.json"_s));
    m_settings->proxyMode.set(ProxyMode::Direct);
    m_passwords = std::make_unique<PasswordStore>(std::make_unique<PasswordStub>());
    m_web = std::make_unique<WebStub>();
    QVERIFY(m_web->isListening());
    m_web->answerWith({{.status = "404 Not Found", .body = {}}});
    m_game = std::make_unique<QWebSocketServer>(u"test"_s, QWebSocketServer::NonSecureMode);
    QVERIFY(m_game->listen(QHostAddress::LocalHost));
    m_connections = std::make_unique<Connections>();
    m_media = std::make_unique<Media>(*m_settings, *m_passwords, ao::media::MediaOptions(), QString());
    m_pictures = std::make_unique<Pictures>(m_media->manager());
    m_wardrobe = std::make_unique<Wardrobe>(m_folder->filePath(u"wardrobe.json"_s));
    QTRY_VERIFY(m_wardrobe->isLoaded());
}

void WardrobePageTest::cleanup()
{
    m_window.reset();
    m_room.reset();
    m_wardrobe.reset();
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

// Joins a server with these characters and opens the page.
void WardrobePageTest::open(const QStringList &characters)
{
    const QUrl url(u"ws://127.0.0.1:%1"_s.arg(m_game->serverPort()));
    m_room = std::make_shared<Room>(
        [this, url] { return m_connections->create({.url = url, .proxy = {}, .hardwareId = u"id"_s}); },
        ao::app::ServerInfo{.url = url, .name = u"Court"_s, .listedName = {}});
    const QSignalSpy ready(m_room.get(), &Room::ready);
    m_room->open();
    QTRY_VERIFY(m_game->hasPendingConnections());
    m_player.reset(m_game->nextPendingConnection());
    m_received = std::make_unique<QSignalSpy>(m_player.get(), &QWebSocket::textMessageReceived);
    for (const QString &frame :
         {u"decryptor#34#%"_s, u"ID#1#akashi#1#%"_s, u"PN#2#100#%"_s,
          u"ASS#http://127.0.0.1:%1/base/#%"_s.arg(m_web->port()), u"SI#%1#0#0#%"_s.arg(characters.size()),
          u"SC#%1#%"_s.arg(characters.join(u'#')), u"SM#Lobby#a.mp3#%"_s, u"DONE#%"_s}) {
        send(frame);
    }
    QTRY_COMPARE(ready.size(), 1);
    m_media->useServer(m_room->assets().base(), m_room->server().name);

    m_window = std::make_unique<QQuickWindow>();
    m_window->resize(windowSize);
    m_screen = new Screen(*m_theme, u"wardrobe"_s, {}, m_window->contentItem());
    m_screen->setSize(windowSize);
    m_page = new WardrobePage(*m_screen, m_room, *m_wardrobe, m_media->manager(), *m_pictures);
    m_window->show();
    m_window->requestActivate();
    QVERIFY(QTest::qWaitForWindowActive(m_window.get()));
    m_screen->ensurePolished();
}

QString WardrobePageTest::cards() const
{
    QStringList names;
    const auto rows = m_page->model().lists.value(u"cards"_s);
    for (const auto &row : rows) {
        const bool isHead = row.value(u"kind"_s) == u"head";
        names.append(isHead ? u"[%1 %2]"_s.arg(row.value(u"name"_s), row.value(u"count"_s))
                            : (row.value(u"selected"_s).isEmpty() ? QString() : u"*"_s) + row.value(u"name"_s));
    }
    return names.join(u", "_s);
}

QString WardrobePageTest::card(const QString &name, const QString &value) const
{
    const auto rows = m_page->model().lists.value(u"cards"_s);
    for (const auto &row : rows) {
        if (row.value(u"name"_s) == name) {
            return row.value(value);
        }
    }
    return u"no such card"_s;
}

QString WardrobePageTest::folders() const
{
    QStringList names;
    const auto rows = m_page->model().lists.value(u"drawer"_s);
    for (const auto &row : rows) {
        if (row.value(u"kind"_s) == u"row") {
            names.append(u"%1%2 %3"_s.arg(row.value(u"open"_s).isEmpty() ? QString() : u"*"_s, row.value(u"name"_s),
                                          row.value(u"count"_s)));
        }
    }
    return names.join(u", "_s);
}

bool WardrobePageTest::shows(const QString &id)
{
    m_screen->ensurePolished();
    return m_screen->item(id) != nullptr;
}

std::optional<QPoint> WardrobePageTest::pointAt(const QString &id)
{
    m_screen->ensurePolished();
    (void)m_window->grabWindow();
    const auto *item = m_screen->item(id);
    if (item == nullptr) {
        return std::nullopt;
    }
    const QPoint place = item->mapToScene(item->boundingRect().center()).toPoint();
    // Some buttons only show under the mouse.
    QTest::mouseMove(m_window.get(), place);
    // What only looks different shows with the next frame.
    m_screen->ensurePolished();
    (void)m_window->grabWindow();
    return place;
}

void WardrobePageTest::click(const QString &id)
{
    const auto place = pointAt(id);
    QVERIFY2(place, qPrintable(id));
    QTest::mouseClick(m_window.get(), Qt::LeftButton, {}, *place);
    m_screen->ensurePolished();
}

void WardrobePageTest::doubleClick(const QString &id)
{
    const auto place = pointAt(id);
    QVERIFY2(place, qPrintable(id));
    QTest::mouseDClick(m_window.get(), Qt::LeftButton, {}, *place);
    m_screen->ensurePolished();
}

void WardrobePageTest::hover(const QString &id)
{
    m_screen->ensurePolished();
    const auto *item = m_screen->item(id);
    QVERIFY2(item != nullptr, qPrintable(id));
    QTest::mouseMove(m_window.get(), item->mapToScene(item->boundingRect().center()).toPoint());
    m_screen->ensurePolished();
    (void)m_window->grabWindow();
}

void WardrobePageTest::type(const QString &id, const QString &text)
{
    click(id);
    QTest::keySequence(m_window.get(), QKeySequence::SelectAll);
    for (const QChar letter : text) {
        QTest::keyClick(m_window.get(), letter.toLatin1(), letter.isUpper() ? Qt::ShiftModifier : Qt::NoModifier);
        m_screen->ensurePolished();
    }
}

void WardrobePageTest::press(Qt::Key key)
{
    m_screen->ensurePolished();
    (void)m_window->grabWindow();
    QTest::keyClick(m_window.get(), key);
    m_screen->ensurePolished();
}

void WardrobePageTest::oneClickTakesAFreeCharacter()
{
    open({u"Phoenix"_s, u"Maya"_s, u"Miles"_s});
    QCOMPARE(cards(), u"Phoenix, Maya, Miles"_s);
    QCOMPARE(text(u"you.name"_s), u"No character yet"_s);
    QCOMPARE(text(u"count"_s), u"3 characters"_s);

    m_received->clear();
    click(u"card-1"_s);
    QTRY_COMPARE(m_received->size(), 1);
    QVERIFY(m_received->constFirst().constFirst().toString().startsWith(u"CC#1#1#"));

    send(u"PV#1#CID#1#%"_s);
    QTRY_COMPARE(text(u"you.name"_s), u"Maya"_s);
    QCOMPARE(card(u"Maya"_s, u"badge"_s), u"You"_s);
    // Her card has nothing to ask the server for.
    m_received->clear();
    doubleClick(u"card-1"_s);
    QVERIFY(!shows(u"do-pick"_s));
    QTest::qWait(50);
    QCOMPARE(m_received->size(), 0);
}

void WardrobePageTest::aTakenCharacterIsWorn()
{
    open({u"Phoenix"_s, u"Maya"_s, u"Miles"_s});
    send(u"PV#1#CID#0#%"_s);
    send(u"CharsCheck#-1#-1#0#%"_s);
    QTRY_COMPARE(card(u"Maya"_s, u"taken"_s), u"true"_s);
    // Taken by the player is not taken.
    QCOMPARE(card(u"Phoenix"_s, u"taken"_s), QString());

    m_received->clear();
    click(u"card-1"_s);
    QCOMPARE(cards(), u"Phoenix, *Maya, Miles"_s);
    QVERIFY(m_room->worn().isEmpty());
    click(u"card-1"_s);
    QVERIFY(m_room->worn().isEmpty());
    doubleClick(u"card-1"_s);
    QCOMPARE(m_room->worn(), u"Maya"_s);
    QCOMPARE(card(u"Maya"_s, u"badge"_s), u"Wearing"_s);
    QCOMPARE(text(u"you.text"_s), u"Wearing Maya"_s);
    QVERIFY(text(u"note"_s).startsWith(u"Maya is taken"));
    // The server hears of it with the next message.
    QCOMPARE(m_received->size(), 0);

    act(u"do(take-off)"_s);
    QVERIFY(m_room->worn().isEmpty());
    QCOMPARE(text(u"note"_s), u"Back to Phoenix."_s);

    click(u"show-taken"_s);
    QCOMPARE(cards(), u"*Phoenix, Miles"_s.remove(u'*'));
}

void WardrobePageTest::wearingWithoutACharacterPicksOneFirst()
{
    m_wardrobe->add({u"Franziska"_s});
    open({u"Phoenix"_s, u"Maya"_s});
    send(u"CharsCheck#-1#0#%"_s);
    QTRY_COMPARE(card(u"Phoenix"_s, u"taken"_s), u"true"_s);
    click(u"folder-4"_s);
    QCOMPARE(cards(), u"Franziska"_s);

    m_received->clear();
    click(u"card-0"_s);
    click(u"do-wear"_s);
    QTRY_COMPARE(m_received->size(), 1);
    QVERIFY(m_received->constFirst().constFirst().toString().startsWith(u"CC#1#1#"));
    QVERIFY(m_room->worn().isEmpty());

    send(u"PV#1#CID#1#%"_s);
    QTRY_COMPARE(m_room->worn(), u"Franziska"_s);
    QCOMPARE(m_room->characterName(), u"Maya"_s);
    QVERIFY(m_wardrobe->content().entries.constFirst().lastWorn.isValid());
}

void WardrobePageTest::spectating()
{
    open({u"Phoenix"_s});
    m_received->clear();
    click(u"watch"_s);
    QTRY_COMPARE(m_received->size(), 1);
    QVERIFY(m_received->constFirst().constFirst().toString().startsWith(u"CC#1#-1#"));

    send(u"PV#1#CID#-1#%"_s);
    QTRY_COMPARE(text(u"you.name"_s), u"Spectating"_s);
    QVERIFY(!shows(u"watch"_s));
}

void WardrobePageTest::anEmptyThemeWorks()
{
    open({u"Phoenix"_s, u"Maya"_s});
    delete std::exchange(m_screen, nullptr);
    const QTemporaryDir folder;
    const auto theme = ao::app::stubs::emptyTheme(folder, u"wardrobe"_s);
    QVERIFY2(theme.has_value(), theme.has_value() ? "" : qPrintable(theme.error().message));
    m_screen = new Screen(*theme, u"wardrobe"_s, {}, m_window->contentItem());
    m_page = new WardrobePage(*m_screen, m_room, *m_wardrobe, m_media->manager(), *m_pictures);
    m_screen->setSize(windowSize);
    m_screen->ensurePolished();
    for (const int key : {Qt::Key_Down, Qt::Key_Right, Qt::Key_Up, Qt::Key_Slash, Qt::Key_Escape}) {
        QTest::keyClick(m_window.get(), static_cast<Qt::Key>(key));
        m_screen->ensurePolished();
    }
    Q_EMIT m_screen->actionRequested(written(u"star(Maya)"_s));
    Q_EMIT m_screen->actionRequested(written(u"press(Phoenix)"_s));
    m_screen->ensurePolished();
    (void)m_window->grabWindow();
}

// The player has scrolled on, so what is in view now does not wait for everything on the way there.
void WardrobePageTest::iconsAskedForLastComeFirst()
{
    open({u"Phoenix"_s});
    constexpr int icons = 64;
    const auto show = [this](const QString &name) {
        m_pictures->show(*m_screen, name, m_room->assets().characterIcon(name), ao::media::Group::CharacterIcon);
    };
    const auto placeOf = [this](const QString &name) {
        const QStringList asked = m_web->asked();
        const auto found = std::ranges::find_if(asked, [&name](const QString &path) { return path.contains(name); });
        return found == asked.end() ? qsizetype{-1} : std::distance(asked.begin(), found);
    };
    for (int i = 0; i < icons; ++i) {
        show(u"passed %1/"_s.arg(i));
    }
    QTRY_VERIFY(placeOf(u"passed 0/"_s) >= 0);
    show(u"in view/"_s);
    QTRY_VERIFY(placeOf(u"passed %1/"_s.arg(icons - 1)) >= 0);
    QVERIFY(placeOf(u"in view/"_s) >= 0);
    QVERIFY(placeOf(u"in view/"_s) < placeOf(u"passed %1/"_s.arg(icons - 1)));
}

void WardrobePageTest::iconsComeFromTheServer()
{
    QImage icon(64, 64, QImage::Format_RGB32);
    icon.fill(QColor(255, 0, 0));
    QByteArray png;
    QBuffer buffer(&png);
    QVERIFY(buffer.open(QIODevice::WriteOnly));
    QVERIFY(icon.save(&buffer, "png"));
    m_web->serve(u"/base/characters/phoenix/char_icon.png"_s, png);
    // No picture at all, so its letters stay.
    m_web->serve(u"/base/characters/maya/char_icon.png"_s, "<html>Not here</html>");
    open({u"Phoenix"_s, u"Maya"_s});

    const auto icon0 = [this] { return m_screen->item(u"card-0-icon"_s)->image(); };
    QTRY_COMPARE(icon0().size(), icon.size());
    QCOMPARE(icon0().pixelColor(1, 1), QColor(255, 0, 0));
    // The two icons and the list of iniswaps.
    constexpr int files = 3;
    QTRY_VERIFY(m_web->requests() >= files);
    QVERIFY(m_screen->item(u"card-1-icon"_s)->image().isNull());
}

void WardrobePageTest::iniswapsComeFromTheServersList()
{
    m_web->serve(u"/base/iniswaps.ini"_s, "Franziska\r\nManfred\r\n");
    open({u"Phoenix"_s});
    QTRY_VERIFY(folders().contains(u"Iniswaps 2"));

    click(u"iniswaps"_s);
    QCOMPARE(cards(), u"Franziska, Manfred"_s);
    click(u"card-0-star"_s);
    QVERIFY(m_wardrobe->contains(u"Franziska"_s));
    QCOMPARE(card(u"Franziska"_s, u"saved"_s), u"true"_s);

    click(u"import"_s);
    QCOMPARE(text(u"add.label"_s), u"Add 1 character"_s);
    click(u"add-save"_s);
    QVERIFY(m_wardrobe->contains(u"Manfred"_s));
}

void WardrobePageTest::charactersAreSavedInFolders()
{
    open({u"Phoenix"_s, u"Maya"_s});
    send(u"CharsCheck#-1#-1#%"_s);
    QTRY_COMPARE(card(u"Maya"_s, u"taken"_s), u"true"_s);
    click(u"folder-new"_s);
    type(u"folder-name"_s, u"Defense"_s);
    press(Qt::Key_Return);
    QCOMPARE(folders(), u"Characters 2, All favourites 0, *Defense 0, Unfiled 0"_s);

    click(u"characters"_s);
    click(u"card-1"_s);
    click(u"do-folders"_s);
    const QString folder = m_wardrobe->content().folders.constFirst().id;
    click(u"in-"_s + folder);
    QCOMPARE(folders(), u"*Characters 2, All favourites 1, Defense 1, Unfiled 0"_s);
    // The menu stays open for the next folder.
    click(u"in-"_s + folder);
    QCOMPARE(folders(), u"*Characters 2, All favourites 1, Defense 0, Unfiled 1"_s);
    press(Qt::Key_Escape);
    QVERIFY(!shows(u"menu"_s));

    click(u"card-1-star"_s);
    QCOMPARE(folders(), u"*Characters 2, All favourites 0, Defense 0, Unfiled 0"_s);

    QTest::mouseMove(m_window.get(), QPoint(1, 1));
    m_screen->ensurePolished();
    (void)m_window->grabWindow();
    QVERIFY(!m_screen->item(u"card-0-star"_s)->isVisible());
    hover(u"card-0"_s);
    QVERIFY(m_screen->item(u"card-0-star"_s)->isVisible());

    // Only a star that was just set pulses, and only until the next click.
    click(u"card-1-star"_s);
    QCOMPARE(card(u"Maya"_s, u"starred"_s), u"true"_s);
    click(u"sort-name"_s);
    QCOMPARE(card(u"Maya"_s, u"starred"_s), QString());
}

void WardrobePageTest::aFolderIsNamedAndColoured()
{
    QVERIFY(m_wardrobe->addFolder(u"Defense"_s, {}, u"folder"_s, u"blue"_s).has_value());
    QVERIFY(m_wardrobe->addFolder(u"Judges"_s, {}, u"folder"_s, u"blue"_s).has_value());
    open({u"Phoenix"_s});

    // The buttons are there while the mouse is over the folder.
    hover(u"folder-4"_s);
    click(u"folder-4-look"_s);
    click(u"icon-scales"_s);
    click(u"color-red"_s);
    type(u"folder-name"_s, u"judges"_s);
    QCOMPARE(text(u"folder.problem"_s), u"You already have a folder with that name."_s);
    click(u"folder-done"_s);
    QCOMPARE(m_wardrobe->content().folders.constFirst().name, u"Defense"_s);
    type(u"folder-name"_s, u"unfiled"_s);
    QCOMPARE(text(u"folder.problem"_s), u"That name belongs to a built-in list."_s);

    type(u"folder-name"_s, u"Lawyers"_s);
    click(u"folder-done"_s);
    const auto folder = m_wardrobe->content().folders.constFirst();
    QCOMPARE(folder.name, u"Lawyers"_s);
    QCOMPARE(folder.icon, u"scales"_s);
    QCOMPARE(folder.color, u"red"_s);
    QVERIFY(!shows(u"folder-done"_s));
}

void WardrobePageTest::formsCloseWithoutSaving()
{
    open({u"Phoenix"_s});
    act(u"folder-new"_s);
    QVERIFY(shows(u"folder-create"_s));
    type(u"folder-name"_s, u"Lawyers"_s);
    act(u"folder-cancel"_s);
    QVERIFY(!shows(u"folder-create"_s));
    QVERIFY(m_wardrobe->content().folders.isEmpty());

    act(u"add-open"_s);
    QVERIFY(!text(u"add"_s).isEmpty());
    act(u"add-close"_s);
    QVERIFY(text(u"add"_s).isEmpty());
}

void WardrobePageTest::aFolderIsDeletedWithOrWithoutItsCharacters()
{
    for (const QString &name : {u"One"_s, u"Two"_s}) {
        const auto id = m_wardrobe->addFolder(name, {}, u"folder"_s, u"blue"_s);
        QVERIFY(id.has_value());
        m_wardrobe->add({name + u" character"_s}, *id);
    }
    open({u"Phoenix"_s});
    QCOMPARE(folders(), u"*Characters 1, All favourites 2, One 1, Two 1, Unfiled 0"_s);

    hover(u"folder-4"_s);
    click(u"folder-4-delete"_s);
    click(u"folder-delete-keep"_s);
    QCOMPARE(folders(), u"*Characters 1, All favourites 2, Two 1, Unfiled 1"_s);

    click(u"folder-4"_s);
    click(u"folder-4-delete"_s);
    click(u"folder-delete-all"_s);
    QCOMPARE(folders(), u"Characters 1, *All favourites 1, Unfiled 1"_s);
}

void WardrobePageTest::nicknamesAndRemoving()
{
    m_wardrobe->add({u"Phoenix"_s, u"Maya"_s});
    open({u"Phoenix"_s});
    click(u"folder-4"_s);
    QCOMPARE(cards(), u"Phoenix, Maya"_s);

    click(u"card-0"_s);
    click(u"do-nickname"_s);
    type(u"nickname"_s, u"Nick"_s);
    press(Qt::Key_Return);
    QCOMPARE(cards(), u"*Nick, Maya"_s);
    QCOMPARE(card(u"Nick"_s, u"real"_s), u"Phoenix"_s);

    click(u"do-nickname"_s);
    click(u"nickname-clear"_s);
    QCOMPARE(cards(), u"*Phoenix, Maya"_s);

    click(u"do-remove"_s);
    click(u"keep"_s);
    QCOMPARE(cards(), u"*Phoenix, Maya"_s);
    click(u"do-remove"_s);
    click(u"remove"_s);
    QCOMPARE(cards(), u"Maya"_s);
    QCOMPARE(text(u"bar"_s), u"hint"_s);
}

void WardrobePageTest::typedNamesAreAdded()
{
    m_wardrobe->add({u"Maya"_s});
    const auto folder = m_wardrobe->addFolder(u"Defense"_s, {}, u"folder"_s, u"blue"_s);
    QVERIFY(folder.has_value());
    open({u"Phoenix"_s});
    click(u"folder-4"_s);
    click(u"add"_s);

    type(u"add-text"_s, u"Phoenix, Maya, Miles"_s);
    QCOMPARE(text(u"add.label"_s), u"Add 2 characters"_s);
    const auto names = m_page->model().lists.value(u"names"_s);
    QCOMPARE(names.size(), 3);
    QCOMPARE(names.at(0).value(u"about"_s), u"On this server"_s);
    QCOMPARE(names.at(1).value(u"about"_s), u"Already saved"_s);
    QCOMPARE(names.at(2).value(u"about"_s), u"Iniswap"_s);
    // The folder that was open is where they go.
    QCOMPARE(text(u"add.folder"_s), *folder);

    click(u"add-save"_s);
    QVERIFY(!shows(u"add-save"_s));
    QCOMPARE(cards(), u"Phoenix, Miles"_s);
}

void WardrobePageTest::searchingAndSorting()
{
    open({u"Phoenix"_s, u"Maya"_s, u"Miles"_s});
    type(u"wardrobe-search"_s, u"M"_s);
    QCOMPARE(cards(), u"Maya, Miles"_s);
    type(u"wardrobe-search"_s, u"nobody"_s);
    QCOMPARE(text(u"empty"_s), u"No characters match."_s);
    click(u"wardrobe-search-clear"_s);
    QCOMPARE(cards(), u"Phoenix, Maya, Miles"_s);

    click(u"sort-name"_s);
    QCOMPARE(cards(), u"Maya, Miles, Phoenix"_s);
    click(u"sort-name"_s);
    QCOMPARE(cards(), u"Phoenix, Miles, Maya"_s);

    // One below the other in the list.
    click(u"as-list"_s);
    QVERIFY(shows(u"card-1"_s));
    QCOMPARE(m_screen->item(u"card-0"_s)->x(), m_screen->item(u"card-1"_s)->x());
    QVERIFY(m_screen->item(u"card-0"_s)->y() < m_screen->item(u"card-1"_s)->y());
}

void WardrobePageTest::whatIsFoundKeepsItsCard()
{
    open({u"Phoenix"_s, u"Maya"_s, u"Miles"_s});
    const ao::ui::ElementItem *miles = m_screen->item(u"card-2"_s);
    QVERIFY(miles != nullptr);

    type(u"wardrobe-search"_s, u"mi"_s);
    QCOMPARE(cards(), u"Miles"_s);
    QCOMPARE(m_screen->item(u"card-2"_s), miles);
    QCOMPARE(m_screen->item(u"card-0"_s), nullptr);

    click(u"wardrobe-search-clear"_s);
    QCOMPARE(cards(), u"Phoenix, Maya, Miles"_s);
    QCOMPARE(m_screen->item(u"card-2"_s), miles);
    QVERIFY(shows(u"card-0"_s));
}

void WardrobePageTest::whatIsNotFoundIsUpToDateLater()
{
    m_wardrobe->add({u"Phoenix"_s, u"Maya"_s, u"Miles"_s});
    open({u"Judge"_s});
    click(u"folder-4"_s);
    click(u"card-0"_s);
    QCOMPARE(cards(), u"*Phoenix, Maya, Miles"_s);

    type(u"wardrobe-search"_s, u"m"_s);
    QCOMPARE(cards(), u"Maya, Miles"_s);
    click(u"card-1"_s);
    m_wardrobe->setNickname(u"Phoenix"_s, u"Nick"_s);
    click(u"wardrobe-search-clear"_s);
    QCOMPARE(cards(), u"Nick, *Maya, Miles"_s);
}

void WardrobePageTest::theKeyboardMovesPicksAndCloses()
{
    QStringList names;
    for (int i = 0; i < 30; ++i) {
        names.append(u"c%1"_s.arg(i));
    }
    open(names);
    const auto place = [this] { return m_page->model().texts.value(u"selected.character"_s); };
    press(Qt::Key_Right);
    QCOMPARE(place(), u"c0"_s);
    press(Qt::Key_Right);
    QCOMPARE(place(), u"c1"_s);
    press(Qt::Key_Down);
    const QString below = place();
    QCOMPARE(m_screen->item(u"card-1"_s)->x(), m_screen->item(u"card-"_s + below.sliced(1))->x());
    QVERIFY(m_screen->item(u"card-1"_s)->y() < m_screen->item(u"card-"_s + below.sliced(1))->y());
    press(Qt::Key_Up);
    QCOMPARE(place(), u"c1"_s);
    press(Qt::Key_Up);
    QCOMPARE(place(), u"c1"_s);

    m_received->clear();
    press(Qt::Key_Return);
    QTRY_COMPARE(m_received->size(), 1);
    QVERIFY(m_received->constFirst().constFirst().toString().startsWith(u"CC#1#1#"));

    press(Qt::Key_2);
    QCOMPARE(m_screen->focusedId(), u"wardrobe-search"_s);
    QCOMPARE(text(u"wardrobe.search"_s), u"2"_s);
    press(Qt::Key_Escape);
    QCOMPARE(text(u"wardrobe.search"_s), QString());
    press(Qt::Key_Escape);
    QCOMPARE(place(), QString());
}

// Prints the GUI thread's time on a server with many characters.
void WardrobePageTest::speed()
{
#ifdef QT_DEBUG
    // Times say nothing in such a build.
    constexpr int characters = 60;
#else
    constexpr int characters = 5000;
#endif
    constexpr double nanosecondsPerMillisecond = 1'000'000;
    QStringList names;
    for (int i = 0; i < characters; ++i) {
        names.append(u"Character %1"_s.arg(i));
    }
    QElapsedTimer timer;
    open(names);
    const auto time = [&timer, this](const QString &what, const auto &step) {
        timer.start();
        step();
        m_screen->ensurePolished();
        qInfo().noquote() << what << static_cast<double>(timer.nsecsElapsed()) / nanosecondsPerMillisecond << "ms";
    };
    time(u"another page:"_s, [this] {
        auto *screen = new Screen(*m_theme, u"wardrobe"_s, {}, m_window->contentItem());
        screen->setSize(windowSize);
        const WardrobePage page(*screen, m_room, *m_wardrobe, m_media->manager(), *m_pictures);
        screen->ensurePolished();
    });
    // As many as come while the player scrolls.
    time(u"twenty pictures, one after the other:"_s, [this] {
        constexpr QSize size(60, 60);
        constexpr int pictures = 20;
        QImage icon(size, QImage::Format_ARGB32);
        icon.fill(Qt::red);
        for (int i = 0; i < pictures; ++i) {
            m_screen->setAsset(m_room->assets().characterIcon(u"Character %1"_s.arg(i)).toString(), icon);
            m_screen->ensurePolished();
        }
    });
    // A step of the scroll wheel in each, which is as fast as anybody scrolls.
    time(u"sixty frames of scrolling:"_s, [this] {
        constexpr int frames = 60;
        constexpr double step = 120;
        for (int i = 0; i < frames; ++i) {
            m_screen->scrollBy(step);
            Q_EMIT m_window->afterAnimating();
            m_screen->ensurePolished();
        }
    });
    // Until the list stands still, and the cards around the view are built.
    const auto settle = [this] {
        constexpr int frames = 60;
        constexpr int millisecondsPerFrame = 16;
        for (int i = 0; i < frames; ++i) {
            QTest::qWait(millisecondsPerFrame);
            Q_EMIT m_window->afterAnimating();
            m_screen->ensurePolished();
        }
    };
    settle();
    time(u"the mouse over twenty cards:"_s, [this] {
        constexpr int moves = 20;
        constexpr QPoint oneCard(200, 350);
        constexpr QPoint another(350, 350);
        for (int i = 0; i < moves; ++i) {
            QTest::mouseMove(m_window.get(), i % 2 == 0 ? oneCard : another);
            m_screen->ensurePolished();
            Q_EMIT m_window->afterAnimating();
            m_screen->ensurePolished();
        }
    });
    time(u"selecting:"_s, [this] { Q_EMIT m_screen->actionRequested(written(u"press(Character 5)"_s)); });
    settle();
    time(u"selecting another one:"_s, [this] { Q_EMIT m_screen->actionRequested(written(u"press(Character 7)"_s)); });
    time(u"a letter:"_s, [this] { Q_EMIT m_screen->valueEdited(u"wardrobe.search"_s, typed(u"7"_s)); });
    time(u"clearing it:"_s, [this] { Q_EMIT m_screen->valueEdited(u"wardrobe.search"_s, typed(QString())); });
    time(u"a word that few have:"_s,
         [this] { Q_EMIT m_screen->valueEdited(u"wardrobe.search"_s, typed(u"character 77"_s)); });
    time(u"clearing that:"_s, [this] { Q_EMIT m_screen->valueEdited(u"wardrobe.search"_s, typed(QString())); });
    time(u"somebody takes one:"_s, [this] { Q_EMIT m_room->changed(); });
}

// Not in anything that a theme can show, or give to an action.
void WardrobePageTest::theThemeGetsNothingTyped()
{
    open({u"Phoenix"_s, u"Maya"_s});
    act(u"press(Phoenix)"_s);
    act(u"do(nickname)"_s);
    QVERIFY(typeEverywhere(*m_screen).contains(u"nickname"_s));
    QCOMPARE(readableIn(m_page->model()), QStringList());
    act(u"folder-new"_s);
    QVERIFY(typeEverywhere(*m_screen).contains(u"folder.name"_s));
    QCOMPARE(readableIn(m_page->model()), QStringList());
    act(u"add-open"_s);
    QVERIFY(typeEverywhere(*m_screen).contains(u"add.text"_s));
    QVERIFY(!m_page->model().lists.value(u"names"_s).isEmpty());
    QCOMPARE(readableIn(m_page->model()), QStringList());
}

QTEST_MAIN(WardrobePageTest)
#include "tst_wardrobepage.moc"
