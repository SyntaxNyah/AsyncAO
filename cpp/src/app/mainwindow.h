#pragma once

#include "app/connections.h"
#include "app/courtroom.h"
#include "app/media.h"
#include "app/pictures.h"
#include "app/presence.h"
#include "app/room.h"
#include "app/session.h"
#include "app/updates.h"
#include "app/userstyle.h"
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
#include <unordered_map>
#include <vector>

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
    Inventory *inventory = nullptr;
    // Where the player's own style sheets are, as default/user.css; empty to have none.
    QString styleFolder = {};
    // What the courtrooms are heard on.
    audio::Player::Device sound = audio::Player::Device::Open;
};

// The application's window. It opens once the theme of its first screen is loaded, so nothing pops in later, and a
// screen that asks for another one is replaced only when the other is ready.
class MainWindow : public QQuickWindow
{
    Q_OBJECT

public:
    static constexpr QLatin1StringView firstScreen{"servers"};
    static constexpr QLatin1StringView defaultTheme{":/themes/default"};

    // The lists are those of the server list screen. The theme is a folder; what it does not have comes from the
    // themes of the client.
    MainWindow(Services services, QList<QUrl> serverListAddresses, const QString &theme = defaultTheme);

    // Shows the screen of that name: servers, settings or about, and wardrobe or courtroom while the player is on a
    // server.
    void open(const QString &screenName);

protected:
    void resizeEvent(QResizeEvent *event) override;
    void keyPressEvent(QKeyEvent *event) override;

private:
    // A screen that can be opened, and what fills it.
    struct ScreenKind
    {
        QLatin1StringView name;
        // Only for a player on a server.
        bool needsRoom = false;
        void (MainWindow::*addPages)(ui::Screen &screen) = nullptr;
    };
    [[nodiscard]] static const ScreenKind *kindOf(const QString &screenName);
    void addServerList(ui::Screen &screen);
    void addSettings(ui::Screen &screen);
    void addAbout(ui::Screen &screen);
    void addWardrobe(ui::Screen &screen);
    void addCourtroom(ui::Screen &screen);
    // What a button of any screen can ask for.
    void addActions(ui::Screen &screen);

    // The first theme that has the screen, or that has to be loaded to know. Empty when none has it.
    [[nodiscard]] QString folderFor(const QString &screenName) const;
    void load(const QString &folder);
    // Lets the player change the sizes on a screen of this theme, and shows those they have chosen.
    void followSizes(ui::Screen &screen, const QString &folder);
    // The parts of all screens get the sizes that their themes give them.
    void resetSizes();
    void showScreen(const ScreenKind &kind, const QString &folder);
    void reportUnknownNames(const ui::Screen &screen, const QString &screenName, const QString &folder);
    // Lays "What's new" over the screen or takes it away, as the updates ask for.
    void showUpdate();
    // Lets the panels of the courtroom have windows, once the theme that has them is loaded.
    void followPanels();
    void enter(const std::shared_ptr<Room> &room);
    // Goes to that server, or to the server list with null.
    void bringToFront(Session *session);
    // Ends the connection. If it was in front, the one beside it comes there.
    void leave(const Session &session);
    void showLost(const Session &session);
    void showSessions();
    // For the tabs, which every screen can have.
    [[nodiscard]] ui::Model sessionsModel() const;
    [[nodiscard]] Session *sessionOf(const QString &number) const;
    [[nodiscard]] const std::shared_ptr<Room> &room() const { return m_session->room(); }
    void openPlaceOf(const Session *session);

    Services m_services;
    QList<QUrl> m_serverListAddresses;
    // The player's theme, then those of the client.
    QStringList m_themeFolders;
    // By folder; a theme is loaded once, on first use. One that could not be loaded is null.
    QHash<QString, std::shared_ptr<const ui::Theme>> m_themes;
    QSet<QString> m_loadingFolders;
    // By folder of the theme.
    std::unordered_map<QString, std::unique_ptr<UserStyle>> m_userStyles;
    // The screen the player asked for last.
    QString m_wanted;
    QString m_screenName;
    // The markup of the screens whose names were checked.
    QSet<const ui::Element *> m_checked;
    ui::Screen *m_screen = nullptr;
    // The servers the player is on, in the order they joined them.
    std::vector<std::unique_ptr<Session>> m_sessions;
    int m_lastSession = 0;
    // The one in front; null while there is none.
    Session *m_session = nullptr;
    // Whose courtroom or Wardrobe the screen shows.
    const Session *m_shownSession = nullptr;
    // "What's new", while it is shown.
    ui::Screen *m_overlay = nullptr;
};

} // namespace ao::app
