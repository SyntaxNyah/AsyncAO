// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "app/courtroompart.h"
#include "app/searchtext.h"

#include <QHash>
#include <QList>
#include <QString>

#include <optional>

namespace ao::app {

// Who is in the area, or for a moderator on the server, and what can be done about them.
class PlayerPart : public CourtroomPart
{
    Q_OBJECT

public:
    PlayerPart(ui::Screen &screen, Courtroom &courtroom, QObject *page);

    void addTo(ui::Model &model) const override;

private:
    enum class Task {
        None,
        // About nobody in the list.
        CallModerator,
        Report,
        Kick,
        Ban,
    };

    void handleInput();
    void updateChosenPlayer();
    void list();
    [[nodiscard]] ui::Model::Entry entryOf(const courtroom::PlayerInfo &player) const;
    [[nodiscard]] QString areaName(int area) const;
    [[nodiscard]] bool isThere(int player) const;
    void muteByName();
    void choose(int player);
    void begin(Task task);
    void forgetTask();
    // Whether the server wants to know why a moderator is called.
    [[nodiscard]] bool acceptsReason() const;
    void send();
    // Nothing when what is written is no length.
    [[nodiscard]] std::optional<int> banMinutes() const;

    SearchText m_search{m_handlers, m_screen, QStringLiteral("players"), this};
    QList<ui::Model::Entry> m_entries;

    std::optional<int> m_chosen;
    QString m_nameToMute;
    bool m_isNameUnknown = false;
    Task m_task = Task::None;
    QString m_reason;
    QString m_length;
    QString m_unit;
    bool m_isForever = false;
    // The player was asked whether they are sure.
    bool m_isAsked = false;
};

} // namespace ao::app
