// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "app/commandhints.h"
#include "app/courtroompart.h"

namespace ao::app {

// The out-of-character chat.
class OocPart : public CourtroomPart
{
    Q_OBJECT

public:
    OocPart(ui::Screen &screen, Courtroom &courtroom, QObject *page);

    void addTo(ui::Model &model) const override;

private:
    void list();

    CommandHints m_hints;
    // The lines and the pieces of their texts.
    ui::Model::Lists m_lists;
};

} // namespace ao::app
