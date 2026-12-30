// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "courtroom/emote.h"
#include "courtroom/inifile.h"
#include "courtroom/picturescaling.h"

#include <QByteArray>
#include <QString>

#include <ao2/packets.h>
#include <chrono>
#include <optional>

namespace ao::courtroom {

// A shout of a character beside the usual ones.
struct CustomShout
{
    // The name of its files without their ending; empty for the one that is just "custom".
    QString file;
    // Empty when char.ini gives none.
    QString name;
};

// What a character's char.ini says about playing its messages. One that could not be read gives the usual answers.
class CharacterFile
{
public:
    CharacterFile() = default;
    explicit CharacterFile(const QByteArray &file) : m_file(file) { }

    // Empty for a character that wants no name shown; the folder's name when the file says nothing.
    [[nodiscard]] QString showname(const QString &folder, const Emote &emote = {}) const;
    [[nodiscard]] QString blips(const Emote &emote = {}) const;
    // Where it stands if nobody says otherwise.
    [[nodiscard]] QString position() const;
    [[nodiscard]] QList<Emote> emotes() const { return readEmotes(m_file); }
    // The one that is just "custom" first, the others by their files.
    [[nodiscard]] QList<CustomShout> customShouts() const;
    // What the log says of a shout.
    [[nodiscard]] QString shoutText(ao2::ShoutModifier shout, const QString &customShout) const;
    // The folder of the chatbox it brings, empty for the theme's.
    [[nodiscard]] QString chatbox() const;
    // The folder of the effects it brings, empty for none.
    [[nodiscard]] QString effects() const;
    // What it says about single frames.
    [[nodiscard]] FrameEffects frameEffects(const Emote &emote, bool areWanted) const;
    // The sound of its flash, empty for the theme's.
    [[nodiscard]] QString realizationSound() const;

    [[nodiscard]] PictureScaling scaling(const QString &emote) const;
    // Whether the emote fills the whole stage.
    [[nodiscard]] bool isStretched(const QString &emote) const;

    // When the text starts while a preanimation still plays; nothing to wait for its end.
    [[nodiscard]] std::optional<std::chrono::milliseconds> textDelay(const QString &preanimation) const;

private:
    [[nodiscard]] QString option(const QString &name) const;
    // For one emote, or else for the whole character.
    [[nodiscard]] QString emoteOption(const QString &emote, const QString &name) const;

    IniFile m_file;
};

} // namespace ao::courtroom
