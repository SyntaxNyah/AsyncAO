// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/updates.h"

#include "app/proxysettings.h"
#include "ui/flag.h"

#include <QLocale>

namespace ao::app {

using namespace Qt::StringLiterals;
using ui::flag;
using update::AvailableUpdate;
using update::Updater;

Updates::Updates(config::Settings &settings, passwords::PasswordStore &passwords, update::UpdaterOptions options,
                 QString version, OpenPage openPage)
    : m_settings(settings), m_passwords(passwords), m_current(options.current), m_version(std::move(version)),
      m_openPage(std::move(openPage))
{
    if (isDevelopment()) {
        return;
    }
    m_updater = new Updater(std::move(options));
    m_thread.setObjectName(u"update"_s);
    m_updater->moveToThread(&m_thread);
    connect(&m_thread, &QThread::finished, m_updater, &QObject::deleteLater);
    connect(this, &Updates::removeLeftoversRequested, m_updater, &Updater::removeLeftovers, Qt::QueuedConnection);
    connect(this, &Updates::checkRequested, m_updater, &Updater::check, Qt::QueuedConnection);
    connect(this, &Updates::installRequested, m_updater, &Updater::install, Qt::QueuedConnection);
    connect(m_updater, &Updater::checked, this, &Updates::onChecked, Qt::QueuedConnection);
    connect(m_updater, &Updater::checkFailed, this, &Updates::onCheckFailed, Qt::QueuedConnection);
    connect(m_updater, &Updater::progressed, this, &Updates::onProgress, Qt::QueuedConnection);
    connect(m_updater, &Updater::installed, this, &Updates::onInstalled, Qt::QueuedConnection);
    connect(m_updater, &Updater::installFailed, this, &Updates::onInstallFailed, Qt::QueuedConnection);
    connect(&m_settings, &config::Settings::valueChanged, this, &Updates::onSettingChanged);
    m_thread.start();
}

Updates::~Updates()
{
    if (m_updater != nullptr) {
        m_updater->cancel();
        m_thread.quit();
        m_thread.wait();
    }
}

void Updates::start()
{
    if (!m_current) {
        return;
    }
    Q_EMIT removeLeftoversRequested();
    // A pre-release looks for pre-releases from its first start on, so that it is not offered the way back to stable.
    // Turning that off holds until another pre-release runs.
    if (m_current && m_current->isPrerelease() && m_settings.updatesTickedFor() != m_version) {
        m_settings.updatesPrereleases.set(true);
        m_settings.updatesTickedFor.set(m_version);
        // Changing the setting has already asked.
        if (m_check == Check::Running) {
            return;
        }
    }
    if (m_settings.updatesCheck()) {
        check();
    }
}

void Updates::check()
{
    if (isDevelopment() || m_install == Install::Running || m_install == Install::Installed) {
        return;
    }
    m_check = Check::Running;
    m_checkError.clear();
    withProxySettings(m_settings, m_passwords, this, [this](const network::ProxySettings &proxy) {
        Q_EMIT checkRequested(m_settings.updatesPrereleases(), proxy);
    });
    Q_EMIT changed();
}

void Updates::install()
{
    if (!m_offer || m_install == Install::Running) {
        return;
    }
    if (m_install == Install::Installed) {
        m_isRestartWanted = true;
        Q_EMIT restartRequested();
        return;
    }
    if (!m_canInstall) {
        openPage();
        return;
    }
    // The updater drops a check for an installation, so none is left to wait for.
    if (m_check == Check::Running) {
        m_check = Check::Done;
    }
    m_install = Install::Running;
    m_installError.clear();
    m_received = 0;
    m_total = 0;
    m_attempt = std::make_unique<QObject>();
    withProxySettings(m_settings, m_passwords, m_attempt.get(),
                      [this](const network::ProxySettings &proxy) { Q_EMIT installRequested(*m_offer, proxy); });
    Q_EMIT changed();
}

void Updates::openPage()
{
    // The address comes from outside and goes to the system, so it has to be a web page.
    if (m_offer && m_offer->page.scheme() == u"https") {
        m_openPage(m_offer->page);
    }
}

void Updates::later()
{
    if (m_install == Install::Running) {
        m_attempt.reset();
        m_updater->cancel();
        m_install = Install::Idle;
    }
    m_isOpen = false;
    Q_EMIT changed();
}

void Updates::openWhatsNew()
{
    if (!m_offer) {
        return;
    }
    m_wasAnnounced = true;
    m_isOpen = true;
    Q_EMIT changed();
}

void Updates::onSettingChanged(const QString &key)
{
    if (key != m_settings.updatesPrereleases.key() || m_install == Install::Running) {
        return;
    }
    // What was found may not be wanted any more.
    m_offer.reset();
    m_notes.clear();
    m_isOpen = false;
    m_checkedAt = {};
    check();
}

void Updates::onChecked(bool includePrereleases, const std::optional<AvailableUpdate> &offer, bool canInstall)
{
    // Another check is on its way when the choice has changed.
    if (includePrereleases != m_settings.updatesPrereleases() || m_install == Install::Running
        || m_install == Install::Installed) {
        return;
    }
    m_check = Check::Done;
    m_checkedAt = QDateTime::currentDateTime();
    m_offer = offer;
    m_notes = offer ? readNotes(offer->notes) : QList<NoteBlock>();
    m_canInstall = canInstall;
    m_install = Install::Idle;
    m_installError.clear();
    m_isOpen = m_isOpen && m_offer.has_value();
    Q_EMIT changed();
}

void Updates::onCheckFailed(bool includePrereleases, const QString &error)
{
    if (includePrereleases != m_settings.updatesPrereleases()) {
        return;
    }
    m_check = Check::Failed;
    m_checkError = error;
    Q_EMIT changed();
}

void Updates::onProgress(qint64 received, qint64 total)
{
    if (m_install == Install::Running) {
        m_received = received;
        m_total = total;
        Q_EMIT changed();
    }
}

void Updates::onInstalled(const QString &program)
{
    // Also after "Later": the files are in place, so only the restart is left to the player.
    const bool wasWanted = m_install == Install::Running;
    m_install = Install::Installed;
    // Restarting by hand starts the new program as well.
    m_restartProgram = program;
    Q_EMIT changed();
    if (wasWanted) {
        m_isRestartWanted = true;
        Q_EMIT restartRequested();
    }
}

void Updates::onInstallFailed(const QString &error)
{
    if (m_install == Install::Running) {
        m_install = Install::Failed;
        m_installError = error;
        Q_EMIT changed();
    }
}

ui::Model Updates::model() const
{
    ui::Model model;
    auto &texts = model.texts;
    texts.insert(u"update.development"_s, flag(isDevelopment()));
    texts.insert(u"update.version"_s, isDevelopment() ? tr("Development build") : u"AsyncAO "_s + m_version);
    const bool isPrerelease = m_current && m_current->isPrerelease();
    texts.insert(u"update.kind"_s, isDevelopment() ? QString() : (isPrerelease ? tr("Pre-release") : tr("Release")));
    texts.insert(u"update.prerelease"_s, flag(isPrerelease));
    texts.insert(u"update.checking"_s, flag(m_check == Check::Running));
    texts.insert(u"update.check.label"_s, m_check == Check::Running ? tr("Checking…") : tr("Check now"));

    QString status;
    if (isDevelopment()) {
        status = tr("Development builds don't update.");
    } else if (m_check == Check::Running) {
        status = tr("Checking for updates…");
    } else if (m_offer) {
        status.clear();
    } else if (m_check == Check::Failed) {
        status = tr("Check failed: %1").arg(m_checkError);
    } else if (m_checkedAt.isNull()) {
        status = tr("Not checked yet");
    } else {
        status = tr("Up to date  ·  checked %1").arg(m_checkedAt.toString(u"HH:mm"));
    }
    texts.insert(u"update.status"_s, status);
    texts.insert(u"update.status.failed"_s, flag(m_check == Check::Failed && !m_offer));

    texts.insert(u"update.offer"_s, flag(m_offer.has_value()));
    const AvailableUpdate offer = m_offer.value_or(AvailableUpdate());
    texts.insert(u"update.title"_s,
                 (offer.isPrerelease ? tr("Pre-release %1 available") : tr("Update %1 available")).arg(offer.version));
    texts.insert(u"update.offer.version"_s, offer.version);
    texts.insert(u"update.offer.kind"_s, offer.isPrerelease ? tr("Pre-release") : tr("Release"));
    texts.insert(u"update.offer.prerelease"_s, flag(offer.isPrerelease));

    constexpr qint64 percent = 100;
    const bool isRunning = m_install == Install::Running;
    QString line;
    QString button = m_canInstall ? tr("Install and restart") : tr("Open the release page");
    if (isRunning) {
        button = tr("Installing…");
        line = m_total > 0 ? tr("Downloading… %1%").arg(m_received * percent / m_total)
                           : tr("Downloading… %1").arg(QLocale().formattedDataSize(m_received));
        if (m_total > 0 && m_received >= m_total) {
            line = tr("Installing…");
        }
    } else if (m_install == Install::Installed) {
        button = tr("Restart");
        line = tr("Installed. Restart AsyncAO to finish updating.");
    } else if (m_install == Install::Failed) {
        line = tr("Update failed: %1").arg(m_installError);
    }
    texts.insert(u"update.line"_s, line);
    texts.insert(u"update.line.failed"_s, flag(m_install == Install::Failed));
    texts.insert(u"update.running"_s, flag(isRunning));
    texts.insert(u"update.percent"_s,
                 QString::number(m_total > 0 ? std::min(m_received * percent / m_total, percent) : 0));
    texts.insert(u"update.install.label"_s, button);
    texts.insert(u"update.later.label"_s, isRunning ? tr("Cancel") : tr("Later"));
    // The other way after an installation failed.
    texts.insert(u"update.page"_s, flag(m_install == Install::Failed && m_canInstall));

    QList<ui::Model::Entry> notes;
    for (const NoteBlock &block : m_notes) {
        notes.append({{u"text"_s, block.text},
                      {u"heading"_s, flag(block.kind == NoteBlock::Kind::Heading)},
                      {u"item"_s, flag(block.kind == NoteBlock::Kind::Item)},
                      {u"plain"_s, flag(block.kind == NoteBlock::Kind::Paragraph)}});
    }
    model.lists.insert(u"update.notes"_s, notes);
    return model;
}

} // namespace ao::app

#include "moc_updates.cpp"
