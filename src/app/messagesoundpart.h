// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "app/courtroompart.h"
#include "app/openstate.h"
#include "app/searchtext.h"

#include <QList>
#include <QString>

#include <optional>

namespace ao::app {

// The menu with the sounds for the next message.
class MessageSoundPart : public CourtroomPart
{
    Q_OBJECT

public:
    MessageSoundPart(ui::Screen &screen, Courtroom &courtroom, QObject *page);

    void addTo(ui::Model &model) const override;

private:
    void choose(const std::optional<QString> &sound);
    // The sounds whose names contain the search text.
    [[nodiscard]] QList<ui::Model::Entry> found() const;

    OpenState m_list{m_handlers, QStringLiteral("sounds"), this};
    // Searches the list, and can be a sound itself.
    SearchText m_search{m_handlers, m_screen, QStringLiteral("sounds"), this};
};

} // namespace ao::app
