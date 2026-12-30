// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "app/pairing.h"
#include "app/room.h"

#include <QObject>
#include <QTimer>

#include <ao2/packets.h>
#include <optional>

namespace ao::app {

// Tells the others in the pair group where the player will stand with their next message, for their previews.
class PairPlaceSender : public QObject
{
    Q_OBJECT

public:
    PairPlaceSender(Room &room, const Pairing &pairing);
    Q_DISABLE_COPY_MOVE(PairPlaceSender)
    ~PairPlaceSender() override;

    void sendIfChanged();

private:
    struct Place
    {
        ao2::Offset offset;
        bool isFlipped = false;
        bool operator==(const Place &) const = default;
    };

    Room &m_room;
    const Pairing &m_pairing;
    // What the group knows; nothing outside of one.
    std::optional<Place> m_sent;
    QTimer m_pause;
};

} // namespace ao::app
