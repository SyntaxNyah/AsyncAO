// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "app/courtroompart.h"

namespace ao::app {

// The volumes on the page of a courtroom, by the names they have on the page of the settings.
class SoundPart : public CourtroomPart
{
    Q_OBJECT

public:
    SoundPart(ui::Screen &screen, Courtroom &courtroom, QObject *page);

    void addTo(ui::Model &model) const override;
};

} // namespace ao::app
