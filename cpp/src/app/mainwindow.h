#pragma once

#include "app/connections.h"
#include "app/courtroom.h"
#include "app/media.h"
#include "app/pictures.h"
#include "app/presence.h"
#include "app/room.h"
#include "app/updates.h"
#include "audio/player.h"
#include "config/settings.h"
#include "passwords/passwordstore.h"
#include "ui/theme.h"
#include "wardrobe/wardrobe.h"

#include <QHash>
#include <QList>
#include <QQuickWindow>
#include <QSet>
#include <QUrl>

#include <memory>

namespace ao::ui {
class Screen;
}

namespace ao::app {

// What the screens work with. All of it is there and outlives the window.
struct Services
{
    config::Settings *settings = nullptr;
    passwords::PasswordStore *passwords = nullptr;
    Connections *connections = nullptr;
    Presence *presence = nullptr;
    Updates *updates = nullptr;
    Media *media = nullptr;
    Pictures *pictures = nullptr;
    wardrobe::Wardrobe *wardrobe = nullptr;
    audio::Player *player = nullptr;
};

// The application's window. It opens once the theme of its first screen is loaded, so nothing pops in later, and a
// screen that asks for another one is replaced only when the other is ready.
class MainWindow : public QQuickWindow
{
    Q_OBJECT

public:
    static constexpr QLatin1StringView firstScreen{"servers"};

    // The lists are those of the server list screen.
    MainWindow(const Services &services, QList<QUrl> serverListAddresses);

    // Shows the screen of that name: servers, settings or about, and wardrobe or courtroom while the player is on a
    // server.
    void open(const QString &screenName);

protected:
    void resizeEvent(QResizeEvent *event) override;
    void keyPressEvent(QKeyEvent *event) override;

private Q_SLOTS:
    void runAction(const QString &action);

private:
    void load(const QString &folder);
    void showScreen(const QString &screenName);
    // Lays "What's new" over the screen or takes it away, as the updates ask for.
    void showUpdate();
    void enter(const std::shared_ptr<Room> &room);
    void leaveServer();

    Services m_services;
    QList<QUrl> m_serverListAddresses;
    // By folder; a theme is loaded once, on first use.
    QHash<QString, std::shared_ptr<const ui::Theme>> m_themes;
    QSet<QString> m_loadingFolders;
    // The screen the player asked for last.
    QString m_wanted;
    QString m_screenName;
    ui::Screen *m_screen = nullptr;
    // The server the player is on.
    std::shared_ptr<Room> m_room;
    std::shared_ptr<Courtroom> m_courtroom;
    // "What's new", while it is shown.
    ui::Screen *m_overlay = nullptr;
};

} // namespace ao::app
