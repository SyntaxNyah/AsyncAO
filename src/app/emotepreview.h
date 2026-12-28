// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "app/courtroompart.h"
#include "stage/sprites.h"
#include "viewport/viewport.h"

#include <QTimer>

#include <array>
#include <optional>
#include <utility>

namespace ao::app {

// Shows the character with the emote that the mouse is on, before the player chooses it. Held, it stays and shows each
// of the emote's pictures. Where a theme shows it all the time, it has the chosen emote until the player looks at
// another.
class EmotePreview : public CourtroomPart
{
    Q_OBJECT

public:
    EmotePreview(ui::Screen &screen, Courtroom &courtroom, QObject *page);

    void addTo(ui::Model &model) const override;

private:
    enum class Kind { Preanimation, Idle, Talking, AfterText };
    // The kinds with the names that themes use for them.
    static const std::array<std::pair<QLatin1StringView, Kind>, 4> kinds;
    [[nodiscard]] static std::optional<Kind> kindNamed(const QString &name);

    void updatePreview();
    void play(Kind kind);
    [[nodiscard]] stage::SpritePointer picture(Kind kind) const;
    // Whether the emote has that picture; not known at once for the last one.
    [[nodiscard]] bool has(Kind kind) const;
    void show();
    void showPicture();
    void setHovered(std::optional<qsizetype> emote);
    // By the mouse or for longer. Without it, the chosen emote shows where the theme has a place for that.
    [[nodiscard]] bool isLookedAt() const { return m_courtroom.lookedAtEmote() || m_hovered; }

    viewport::Viewport m_viewport{nullptr, viewport::Viewport::Ground::Clear};
    // Nothing is loaded for emotes that the mouse only passes.
    QTimer m_rest;
    qsizetype m_restingOn = 0;
    std::optional<qsizetype> m_hovered;
    // The one that shows, by its place in the list from 0.
    qsizetype m_wanted = 0;
    // The character whose emote it is; empty for none.
    QString m_character;
    Kind m_kind = Kind::Idle;
    // Shows all of its pictures, and not only while the mouse is there.
    bool m_isHeld = false;
    images::Time m_start{0};
    stage::SpritePointer m_sprite;
    // The picture after the text, of the emote that is held; most emotes have none.
    stage::SpritePointer m_afterText;
};

} // namespace ao::app
