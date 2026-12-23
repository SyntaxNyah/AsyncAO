#pragma once

#include "config/settings.h"
#include "presence/activity.h"

#include <QDateTime>
#include <QObject>
#include <QStringList>
#include <QThread>

#include <optional>

namespace ao::app {

// Shows on the player's Discord profile that they play and on which server, as far as the settings allow. It lives on
// the GUI thread; the connection to Discord gets a thread once it is needed for the first time.
class Presence : public QObject
{
    Q_OBJECT

public:
    // The addresses are where Discord may listen.
    Presence(config::Settings &settings, QStringList addresses, QObject *parent = nullptr);
    Q_DISABLE_COPY_MOVE(Presence)
    ~Presence() override;

    // The name is empty for a server that is on no public list, because its address is nobody else's business.
    void enterServer(const QString &name);
    void leaveServer();

Q_SIGNALS:
    void activityChanged(const std::optional<ao::presence::Activity> &activity);

private:
    void update();
    [[nodiscard]] presence::Activity activity() const;
    void startConnection();

    config::Settings &m_settings;
    QStringList m_addresses;
    QThread m_thread;
    bool m_isOnServer = false;
    QString m_serverName;
    QDateTime m_enteredAt;
};

} // namespace ao::app
