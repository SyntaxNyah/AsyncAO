// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "app/courtroompart.h"
#include "app/openstate.h"

namespace ao::app {

// The buttons for the words that are selected in the message, and for what happens at its cursor.
class MarkPart : public CourtroomPart
{
    Q_OBJECT

public:
    MarkPart(ui::Screen &screen, Courtroom &courtroom, QObject *page);

    void addTo(ui::Model &model) const override;

private:
    [[nodiscard]] bool isShown() const;
    void closeLists();
    // Until something else is selected.
    void close();

    OpenState m_colors{m_handlers, QStringLiteral("marks.color"), this};
    OpenState m_letters{m_handlers, QStringLiteral("marks.letters"), this};
    OpenState m_more{m_handlers, QStringLiteral("marks.more"), this};
    OpenState m_here{m_handlers, QStringLiteral("marks.here"), this};
    bool m_isClosed = false;
};

} // namespace ao::app
