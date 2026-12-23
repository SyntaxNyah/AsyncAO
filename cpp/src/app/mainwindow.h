#pragma once

#include "app/connections.h"
#include "app/presence.h"
#include "app/updates.h"
#include "config/settings.h"
#include "passwords/passwordstore.h"
#include "ui/theme.h"

#include <QHash>
#include <QList>
#include <QQuickWindow>
#include <QSet>
#include <QUrl>

namespace ao::ui {
class Screen;
}

namespace ao::app {

// The application's window. It opens once the theme of its first screen is loaded, so nothing pops in later, and a
// screen that asks for another one is replaced only when the other is ready.
class MainWindow : public QQuickWindow
{
    Q_OBJECT

public:
    static constexpr QLatin1StringView firstScreen{"servers"};

    // The lists are those of the server list screen.
    MainWindow(config::Settings &settings, passwords::PasswordStore &passwords, Connections &connections,
               Presence &presence, Updates &updates, QList<QUrl> serverListAddresses);

    // Shows the screen of that name: servers, settings or about.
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

    config::Settings &m_settings;
    passwords::PasswordStore &m_passwords;
    Connections &m_connections;
    Presence &m_presence;
    Updates &m_updates;
    QList<QUrl> m_serverListAddresses;
    // By folder; a theme is loaded once, on first use.
    QHash<QString, std::shared_ptr<const ui::Theme>> m_themes;
    QSet<QString> m_loadingFolders;
    // The screen the player asked for last.
    QString m_wanted;
    QString m_screenName;
    ui::Screen *m_screen = nullptr;
    // "What's new", while it is shown.
    ui::Screen *m_overlay = nullptr;
};

} // namespace ao::app
