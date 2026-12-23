#pragma once

#include "courtroom/inifile.h"

#include <QByteArray>
#include <QString>

#include <chrono>
#include <optional>

namespace ao::courtroom {

// How a character asks to be made larger or smaller.
enum class PictureScaling {
    Automatic,
    Smooth,
    Pixels,
};

// What a character's char.ini says about playing its messages. One that could not be read gives the usual answers.
class CharacterFile
{
public:
    CharacterFile() = default;
    explicit CharacterFile(const QByteArray &file) : m_file(file) { }

    // Empty for a character that wants no name shown; the folder's name when the file says nothing.
    [[nodiscard]] QString showname(const QString &folder) const;
    [[nodiscard]] QString blips() const;
    // The folder of the chatbox it brings, empty for the theme's.
    [[nodiscard]] QString chatbox() const;
    // The sound of its flash, empty for the theme's.
    [[nodiscard]] QString realizationSound() const;

    [[nodiscard]] PictureScaling scaling(const QString &emote) const;
    // Whether the emote fills the whole stage.
    [[nodiscard]] bool isStretched(const QString &emote) const;

    // After this time a preanimation ends, even if it is longer.
    [[nodiscard]] std::optional<std::chrono::milliseconds> longestPreanimation(const QString &name) const;
    // When the text starts while a preanimation still plays; nothing to wait for its end.
    [[nodiscard]] std::optional<std::chrono::milliseconds> textDelay(const QString &preanimation) const;

private:
    [[nodiscard]] QString option(const QString &name) const;
    // For one emote, or else for the whole character.
    [[nodiscard]] QString emoteOption(const QString &emote, const QString &name) const;

    IniFile m_file;
};

} // namespace ao::courtroom
