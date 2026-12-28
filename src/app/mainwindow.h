// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "app/connections.h"
#include "app/courtroom.h"
#include "app/demoeditor.h"
#include "app/demoexport.h"
#include "app/demoplayer.h"
#include "app/hotkeys.h"
#include "app/media.h"
#include "app/note.h"
#include "app/notifications.h"
#include "app/pictures.h"
#include "app/presence.h"
#include "app/room.h"
#include "app/session.h"
#include "app/themenotice.h"
#include "app/themes.h"
#include "app/updates.h"
#include "app/userstyle.h"
#include "app/windowplace.h"
#include "audio/audioplayer.h"
#include "config/settings.h"
#include "passwords/passwordstore.h"
#include "ui/theme.h"
#include "wardrobe/wardrobe.h"

#include <QHash>
#include <QList>
#include <QQuickWindow>
#include <QSet>
#include <QUrl>

#include <functional>
#include <memory>
#include <optional>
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
    Notifications *notifications = nullptr;
    Updates *updates = nullptr;
    Media *media = nullptr;
    Pictures *pictures = nullptr;
    wardrobe::Wardrobe *wardrobe = nullptr;
    Inventory *inventory = nullptr;
    ChatLogs *chatLogs = nullptr;
    Themes *themes = nullptr;
    // What the courtrooms are heard on.
    audio::AudioPlayer::Device sound = audio::AudioPlayer::Device::Open;
};

// The application's window. It opens once the theme of its first screen is loaded, so nothing pops in later, and a
// screen that asks for another one is replaced only when the other is ready.
class MainWindow : public QQuickWindow
{
    Q_OBJECT

public:
    static constexpr QLatin1StringView firstScreen{"servers"};

    // The lists are those of the server list screen.
    MainWindow(Services services, QList<QUrl> serverListAddresses);
    ~MainWindow() override;
    Q_DISABLE_COPY_MOVE(MainWindow)

    // Shows the screen of that name: servers, settings, logs or about, wardrobe or courtroom while the player is on a
    // server, and demo while one plays.
    void open(const QString &screenName);

protected:
    void resizeEvent(QResizeEvent *event) override;
    void keyPressEvent(QKeyEvent *event) override;
    void closeEvent(QCloseEvent *event) override;

private:
    // A screen that can be opened, and what fills it.
    struct ScreenKind
    {
        QLatin1StringView name;
        // Only for a player on a server.
        bool needsRoom = false;
        // Only while one was chosen.
        bool needsDemo = false;
        void (MainWindow::*addPages)(ui::Screen &screen) = nullptr;
    };
    [[nodiscard]] static const ScreenKind *kindOf(const QString &screenName);
    void addServerList(ui::Screen &screen);
    void addSettings(ui::Screen &screen);
    void addAbout(ui::Screen &screen);
    void addLogs(ui::Screen &screen);
    void addDemo(ui::Screen &screen);
    void addWardrobe(ui::Screen &screen);
    void addCourtroom(ui::Screen &screen);
    // What a button of any screen can ask for.
    [[nodiscard]] Handlers &handlersFor(ui::Screen &screen) const;
    void addActions(ui::Screen &screen);

    [[nodiscard]] bool canOpen(const ScreenKind &kind) const
    {
        return (!kind.needsRoom || m_session != nullptr) && (!kind.needsDemo || m_demo != nullptr);
    }
    // On a screen of its own. It ends when the player leaves that.
    void playDemo(const QString &path);
    // Any other screen would end it.
    [[nodiscard]] bool isExporting() const { return m_demoExport != nullptr && m_demoExport->isRunning(); }
    [[nodiscard]] bool isDemoUnsaved() const { return m_demoEditor != nullptr && m_demoEditor->isUnsaved(); }
    // While this is true, only the player may close the demo.
    [[nodiscard]] bool isDemoInUse() const { return isExporting() || isDemoUnsaved(); }
    // A theme that cannot ask does not keep the player here.
    [[nodiscard]] bool mustAskAboutDemo() const;
    // Runs this, but asks first when it would lose changes to the demo.
    void askBeforeLeavingDemo(const std::function<void()> &go);
    [[nodiscard]] const std::shared_ptr<const ui::Theme> &theme() const { return m_services.themes->theme(); }
    [[nodiscard]] bool hasScreen(const QString &screenName) const;
    // Builds everything again, from the theme as it is now.
    void onThemeChanged();
    // Lets the player change the sizes on a screen, and shows those they have chosen.
    // The sizes that the player has given it.
    void connectUserStyle(ui::Screen &screen) const;
    // The parts of all screens get the sizes that the theme gives them.
    void resetSizes();
    void showScreen(const ScreenKind &kind);
    void reportUnknownNames(const ui::Screen &screen, const QString &screenName);
    // Lays "What's new" over the screen or takes it away, as the updates ask for.
    void showUpdate();
    // Lets the panels of the courtroom have windows.
    void showPanelWindows();
    void enter(const std::shared_ptr<Room> &room);
    // Another player on the connection to the server in front. It gets a tab once the server has agreed.
    [[nodiscard]] bool canAddPlayer() const;
    void addPlayer();
    // Goes to that server, or to the server list with null.
    void bringToFront(Session *session);
    // Those that end when this one does, itself among them: the first player takes the whole connection along.
    [[nodiscard]] static std::function<bool(const std::unique_ptr<Session> &)> endsWith(const Session &session);
    // If it was in front, the one beside it comes there.
    void closeSession(const Session &session);
    // The same, but asks first when others would end with it.
    void askToCloseSession(const Session &session);
    void showLost(const Session &session);
    // Of the server in front, on the player's Discord profile.
    void updatePresence() const;
    void showSessions();
    // The values for the tabs of the sessions, which every screen can show.
    [[nodiscard]] ui::Model sessionsModel() const;
    [[nodiscard]] Session *sessionOf(const QString &number) const;
    [[nodiscard]] const std::shared_ptr<Room> &room() const { return m_session->room(); }
    void openScreenOf(const Session *session);

    Services m_services;
    Hotkeys m_hotkeys{*m_services.settings};
    QList<QUrl> m_serverListAddresses;
    ThemeNotice m_notice;
    // Made once the window has its usual size.
    std::unique_ptr<WindowPlace> m_windowPlace;
    // The screen the player asked for last.
    QString m_wanted;
    QString m_screenName;
    // The markup of the screens whose names were checked.
    QSet<const ui::Element *> m_checked;
    ui::Screen *m_screen = nullptr;
    // The servers the player is on, in the order they joined them.
    std::vector<std::unique_ptr<Session>> m_sessions;
    int m_lastSession = 0;
    // The added player that the server has not answered yet.
    std::shared_ptr<Room> m_newPlayer;
    // Why the last one could not be added.
    Note m_note{this};
    // The session that the player is asked about, by its number.
    std::optional<int> m_leaving;
    // The one in front; null while there is none.
    Session *m_session = nullptr;
    std::shared_ptr<DemoPlayer> m_demo;
    // The editor and the export both work on m_demo.
    std::shared_ptr<DemoEditor> m_demoEditor;
    std::shared_ptr<DemoExport> m_demoExport;
    // The theme that the current screen was built from.
    std::shared_ptr<const ui::Theme> m_shownTheme;
    // Whose courtroom or Wardrobe the screen shows.
    const Session *m_shownSession = nullptr;
    // "What's new", while it is shown.
    ui::Screen *m_overlay = nullptr;
};

} // namespace ao::app
