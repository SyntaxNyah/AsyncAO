// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "app/chatlogs.h"
#include "app/courtroom.h"
#include "app/inventory.h"
#include "app/panelplaces.h"
#include "app/panelwindows.h"
#include "app/room.h"
#include "audio/audioplayer.h"
#include "config/settings.h"
#include "media/mediamanager.h"
#include "passwords/passwordstore.h"
#include "ui/theme.h"

#include <QObject>
#include <QString>

#include <memory>

namespace ao::app {

// One of the servers the player is on, with all that belongs to it. It goes on while the player looks at another one,
// but only the one in front is heard.
class Session : public QObject
{
    Q_OBJECT

public:
    // The number is its own for as long as the program runs.
    Session(int number, std::shared_ptr<Room> room, config::Settings &settings, passwords::PasswordStore &passwords,
            Inventory &inventory, ChatLogs &logs, media::MediaManager &media, audio::AudioPlayer::Device device);
    Q_DISABLE_COPY_MOVE(Session)
    ~Session() override;

    [[nodiscard]] int number() const { return m_number; }
    [[nodiscard]] const std::shared_ptr<Room> &room() const { return m_room; }
    [[nodiscard]] const std::shared_ptr<Courtroom> &courtroom() const { return m_courtroom; }
    [[nodiscard]] const std::shared_ptr<PanelPlaces> &places() const { return m_places; }

    void setInFront(bool isInFront);
    // Something else is heard instead.
    void setQuiet(bool isQuiet);

    // The panels that have windows. Only while it is in front.
    [[nodiscard]] PanelWindows *panels() const { return m_panels.get(); }
    void setPanels(std::unique_ptr<PanelWindows> panels) { m_panels = std::move(panels); }

    // The connection is gone. It stays until the player has seen why.
    [[nodiscard]] bool isLost() const { return !m_lostReason.isEmpty(); }
    [[nodiscard]] const QString &lostReason() const { return m_lostReason; }
    void lose(const QString &reason);

    // An entry of the list "servers.open" for themes.
    [[nodiscard]] ui::Model::Entry entry() const;

Q_SIGNALS:
    // What entry() tells.
    void changed();

private:
    struct Stage;

    void updateMuted();

    int m_number;
    std::shared_ptr<Room> m_room;
    std::shared_ptr<Stage> m_stage;
    std::shared_ptr<Courtroom> m_courtroom;
    std::shared_ptr<PanelPlaces> m_places;
    std::unique_ptr<PanelWindows> m_panels;
    bool m_isInFront = false;
    bool m_isQuiet = false;
    // Messages that came while another one was in front.
    int m_unread = 0;
    QString m_lostReason;
};

} // namespace ao::app
