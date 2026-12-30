// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "app/releasenotes.h"
#include "config/settings.h"
#include "passwords/passwordstore.h"
#include "ui/theme.h"
#include "update/updater.h"

#include <QDateTime>
#include <QObject>
#include <QThread>
#include <QUrl>

#include <functional>
#include <memory>
#include <optional>

namespace ao::app {

// What the player sees of the updater, and what they can ask of it. It lives on the GUI thread; the updater has a
// thread of its own.
class Updates : public QObject
{
    Q_OBJECT

public:
    // Shows a page in the player's browser.
    using OpenPage = std::function<void(const QUrl &)>;

    // The version is that of this program, as it is shown.
    Updates(config::Settings &settings, passwords::PasswordStore &passwords, update::UpdaterOptions options,
            QString version, OpenPage openPage);
    Q_DISABLE_COPY_MOVE(Updates)
    // Stops a download and waits for files that are being moved into place.
    ~Updates() override;

    // To be called once, after the program has started.
    void start();
    void check();
    // Downloads and installs the offer, or opens its page where the program cannot replace itself.
    void install();
    void openPage();
    // Closes "What's new"; a download that is running ends.
    void later();
    void openWhatsNew();

    [[nodiscard]] bool isWhatsNewOpen() const { return m_isOpen; }
    // An update was found after the start and "What's new" was not opened yet.
    [[nodiscard]] bool isAnnouncementDue() const { return m_offer && !m_wasAnnounced; }
    [[nodiscard]] bool isInstalling() const { return m_install == Install::Running; }
    // The program to start after this one ends; empty when there is none.
    [[nodiscard]] QString restartProgram() const { return m_isRestartWanted ? m_restartProgram : QString(); }
    // The values "update.…" of the screens and the list "update.notes".
    [[nodiscard]] ui::Model model() const;

Q_SIGNALS:
    void changed();
    // Everything is installed and the program should end.
    void restartRequested();

    void removeLeftoversRequested();
    void checkRequested(bool includePrereleases, const ao::network::ProxySettings &proxy);
    void installRequested(const ao::update::AvailableUpdate &offer, const ao::network::ProxySettings &proxy);

private:
    enum class Check {
        NotYet,
        Running,
        Done,
        Failed,
    };
    enum class Install {
        Idle,
        Running,
        Installed,
        Failed,
    };

    [[nodiscard]] bool isDevelopment() const { return !m_current; }
    void onSettingChanged(const QString &key);
    void onChecked(bool includePrereleases, const std::optional<update::AvailableUpdate> &offer, bool canInstall);
    void onCheckFailed(bool includePrereleases, const QString &error);
    void onProgress(qint64 received, qint64 total);
    void onInstalled(const QString &program);
    void onInstallFailed(const QString &error);

    config::Settings &m_settings;
    passwords::PasswordStore &m_passwords;
    std::optional<update::Version> m_current;
    QString m_version;
    OpenPage m_openPage;
    QThread m_thread;
    // Deleted on the thread when it ends.
    update::Updater *m_updater = nullptr;

    Check m_check = Check::NotYet;
    QString m_checkError;
    QDateTime m_checkedAt;
    std::optional<update::AvailableUpdate> m_offer;
    // The release notes of the available update.
    QList<NoteBlock> m_notes;
    bool m_canInstall = false;
    Install m_install = Install::Idle;
    QString m_installError;
    qint64 m_received = 0;
    qint64 m_total = 0;
    bool m_wasAnnounced = false;
    bool m_isOpen = false;
    QString m_restartProgram;
    bool m_isRestartWanted = false;
    // The installation that waits for the proxy's password; ending it ends the wait.
    std::unique_ptr<QObject> m_attempt;
};

} // namespace ao::app
