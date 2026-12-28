// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/courtroompart.h"

namespace ao::app {

CourtroomPart::CourtroomPart(ui::Screen &screen, Courtroom &courtroom, QObject *parent)
    : QObject(parent), m_screen(screen), m_courtroom(courtroom)
{
}

CourtroomPart::~CourtroomPart() = default;

} // namespace ao::app

#include "moc_courtroompart.cpp"
