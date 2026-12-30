// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "app/chatlogs.h"
#include "app/room.h"
#include "config/settings.h"

#include <QElapsedTimer>
#include <QObject>

#include <ao2/packets.h>

namespace ao::app {

// Records a visit as a demo of AO2-Client, while the player wants that.
class DemoRecord : public QObject
{
    Q_OBJECT

public:
    DemoRecord(ChatLogs &logs, const Room &room, const config::Settings &settings, ChatLogFile file);

private:
    void record(const ao2::PacketToClient &packet);
    // What the server had said before, so that the demo begins with the same scene.
    void begin();
    void write(const ao2::PacketToClient &packet);

    ChatLogs &m_logs;
    const Room &m_room;
    const config::Settings &m_settings;
    ChatLogFile m_file;
    // Not valid before the first packet.
    QElapsedTimer m_sinceLast;
};

} // namespace ao::app
