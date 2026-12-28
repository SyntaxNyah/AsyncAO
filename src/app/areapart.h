// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "app/courtroompart.h"
#include "app/searchtext.h"

#include <QString>

namespace ao::app {

// The areas of the server, and going to another one.
class AreaPart : public CourtroomPart
{
    Q_OBJECT

public:
    AreaPart(ui::Screen &screen, Courtroom &courtroom, QObject *page);

    void addTo(ui::Model &model) const override;

private:
    // The id is the number of the list and the index in it.
    void goToArea(const QString &id);

    SearchText m_search{m_handlers, m_screen, QStringLiteral("areas"), this};
};

} // namespace ao::app
