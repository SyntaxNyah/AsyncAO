// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "courtroom/chatmessage.h"
#include "courtroom/inifile.h"

#include <QList>
#include <QString>

#include <ao2/packets.h>
#include <chrono>
#include <optional>

namespace ao::courtroom {

// One line of a character's list of emotes.
struct Emote
{
    // On its button when that has no picture.
    QString name;
    QString preanimation;
    QString picture;
    ao2::EmoteModifier modifier = ao2::EmoteModifier::no_preanim;
    // Nothing when the character does not say.
    std::optional<ao2::DeskModifier> desk;
    // Nothing for no sound.
    std::optional<QString> sound;
    std::chrono::milliseconds soundDelay{0};
    bool soundLoops = false;
    // The name and the blips that it has instead of the character's; empty for those.
    QString showname{}; // NOLINT(readability-redundant-member-init)
    QString blips{}; // NOLINT(readability-redundant-member-init)

    // Whether choosing it also chooses to play its preanimation.
    [[nodiscard]] bool wantsPreanimation() const
    {
        return modifier == ao2::EmoteModifier::preanim || modifier == ao2::EmoteModifier::objection_zoom;
    }
};

[[nodiscard]] QList<Emote> readEmotes(const IniFile &file);

enum class PreanimationUse {
    None,
    BeforeText,
    // The text does not wait for it.
    WithText,
};

// What the emote decides about a message. The rest is left as it is by default.
[[nodiscard]] OutgoingChatMessage messageWith(const Emote &emote, PreanimationUse use);

} // namespace ao::courtroom
