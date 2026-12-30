// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "app/courtroompart.h"

namespace ao::app {

// The window to log in as a moderator, or to an account.
class LoginPart : public CourtroomPart
{
    Q_OBJECT

public:
    LoginPart(ui::Screen &screen, Courtroom &courtroom, QObject *page);

    void addTo(ui::Model &model) const override;
};

} // namespace ao::app
