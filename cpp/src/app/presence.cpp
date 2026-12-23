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
    m_enteredAt = QDateTime::currentDateTimeUtc();
    update();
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
    return {.details = showsServer ? m_serverName : tr("In court"), .state = {}, .start = m_enteredAt};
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
