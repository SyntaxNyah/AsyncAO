// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/presence.h"

#include "presence/discordconnection.h"

namespace ao::app {

using namespace Qt::StringLiterals;

namespace {

// AsyncAO's application at Discord, which has its name and picture. It is no secret.
QString applicationId()
{
    return u"1519625107188744222"_s;
}

} // namespace

Presence::Presence(config::Settings &settings, QStringList addresses, QObject *parent)
    : QObject(parent), m_settings(settings), m_addresses(std::move(addresses))
{
    m_thread.setObjectName(u"presence"_s);
    connect(&m_settings, &config::Settings::valueChanged, this, &Presence::update);
    update();
}

Presence::~Presence()
{
    // Discord takes the activity away when the connection ends.
    m_thread.quit();
    m_thread.wait();
}

void Presence::enterServer(const QString &name)
{
    m_isOnServer = true;
    m_serverName = name;
    m_location = {};
    m_enteredAt = QDateTime::currentDateTimeUtc();
    update();
}

void Presence::setLocation(const PlayerLocation &place)
{
    if (place != m_location) {
        m_location = place;
        update();
    }
}

void Presence::leaveServer()
{
    m_isOnServer = false;
    update();
}

void Presence::update()
{
    if (m_settings.discordPresence()) {
        startConnection();
        Q_EMIT activityChanged(activity());
    } else {
        Q_EMIT activityChanged(std::nullopt);
    }
}

presence::Activity Presence::activity() const
{
    if (!m_isOnServer) {
        return {.details = tr("In the lobby"), .state = {}, .start = {}};
    }
    const bool showsServer = m_settings.discordServer() && !m_serverName.isEmpty();
    return {.details = showsServer ? m_serverName : tr("In court"), .state = locationText(), .start = m_enteredAt};
}

QString Presence::locationText() const
{
    const QString character = m_settings.discordCharacter() ? m_location.character : QString();
    const QString showname = m_settings.discordShowname() ? m_location.showname : QString();
    QString text = character.isEmpty() || character.compare(showname, Qt::CaseInsensitive) == 0 ? showname
        : showname.isEmpty() ? tr("As %1").arg(character)
                             : tr("%1 as %2").arg(showname, character);
    if (m_settings.discordArea() && !m_location.area.isEmpty()) {
        text += text.isEmpty() ? m_location.area : u" — "_s + m_location.area;
    }
    return text;
}

void Presence::startConnection()
{
    if (m_thread.isRunning()) {
        return;
    }
    auto *connection = new presence::DiscordConnection(applicationId(), m_addresses);
    connection->moveToThread(&m_thread);
    connect(&m_thread, &QThread::finished, connection, &QObject::deleteLater);
    connect(this, &Presence::activityChanged, connection, &presence::DiscordConnection::show, Qt::QueuedConnection);
    m_thread.start();
}

} // namespace ao::app

#include "moc_presence.cpp"
