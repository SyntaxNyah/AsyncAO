// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/courtroompart.h"

namespace ao::app {

CourtroomPart::CourtroomPart(ui::Screen &screen, Courtroom &courtroom, QObject *parent)
    : QObject(parent), m_screen(screen), m_courtroom(courtroom)
{
}

CourtroomPart::~CourtroomPart() = default;

void CourtroomPart::onStep(const QString &of, const std::function<void(int)> &go)
{
    m_handlers.onAction(of + u".next", [go](const QString &) { go(1); });
    m_handlers.onAction(of + u".previous", [go](const QString &) { go(-1); });
}

} // namespace ao::app

#include "moc_courtroompart.cpp"
