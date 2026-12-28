// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/pairplacesender.h"

#include <chrono>

namespace ao::app {

namespace {

// Servers disconnect players who send too much, and a slider changes with every step.
constexpr std::chrono::milliseconds pause(500);

} // namespace

PairPlaceSender::PairPlaceSender(Room &room, const Pairing &pairing) : m_room(room), m_pairing(pairing)
{
    m_pause.setSingleShot(true);
    m_pause.setInterval(pause);
    connect(&m_pause, &QTimer::timeout, this, &PairPlaceSender::sendIfChanged);
}

PairPlaceSender::~PairPlaceSender() = default;

void PairPlaceSender::sendIfChanged()
{
    if (!m_room.pairGroup().joined().contains(m_room.number())) {
        m_sent.reset();
        return;
    }
    const Place place{.offset = m_pairing.offset, .isFlipped = m_pairing.isFlipped};
    // What changes during the pause is sent after it.
    if (place == m_sent || m_pause.isActive()) {
        return;
    }
    m_sent = place;
    m_pause.start();
    m_room.sendPairPlace(place.offset, place.isFlipped);
}

} // namespace ao::app

#include "moc_pairplacesender.cpp"
