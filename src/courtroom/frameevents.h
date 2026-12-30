// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "courtroom/chatmessage.h"
#include "courtroom/emote.h"
#include "courtroom/inifile.h"

#include <QList>
#include <QString>

namespace ao::courtroom {

// Something that happens whenever a frame of a picture shows.
struct FrameEvent
{
    enum class Kind { Shake, Flash, Sound };

    // The picture by its name in the character's folder, with its prefix.
    QString picture;
    qsizetype frame = 0;
    Kind kind = Kind::Shake;
    // Only of a sound.
    QString sound;
    bool operator==(const FrameEvent &) const = default;
};

[[nodiscard]] QList<FrameEvent> readFrameEffects(const FrameEffects &effects);
// What the character's file says about an emote. AO2-Client also wants the names of pictures without any.
[[nodiscard]] FrameEffects frameEffectsOf(const Emote &emote, const IniFile &characterFile, bool areWanted);

} // namespace ao::courtroom
