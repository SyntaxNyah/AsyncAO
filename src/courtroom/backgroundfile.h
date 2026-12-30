// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "courtroom/inifile.h"
#include "courtroom/picturescaling.h"

#include <QByteArray>
#include <QString>
#include <QStringList>

#include <chrono>
#include <optional>

namespace ao::courtroom {

// What a background's design.ini says about its positions. Most backgrounds have none, and the usual names hold.
class BackgroundFile
{
public:
    BackgroundFile() = default;
    explicit BackgroundFile(const QByteArray &file) : m_file(file) { }

    // The pictures a position may have, the best one first. The witness stand is the last for every position.
    [[nodiscard]] QStringList pictures(const QString &position) const;
    // The same without the witness stand.
    [[nodiscard]] QStringList ownPictures(const QString &position) const;
    // Those that a background can have, whether it has pictures for them or not.
    [[nodiscard]] QStringList positions() const;
    // The desk that belongs to one of these pictures.
    [[nodiscard]] QString desk(const QString &picture) const;

    // Where on a wide picture the middle of the stage is, in the picture's own pixels.
    [[nodiscard]] std::optional<int> origin(const QString &position) const;
    // Empty when the stage cannot slide between the positions.
    [[nodiscard]] std::optional<std::chrono::milliseconds> slideTime(const QString &from, const QString &to) const;

    // Whether who stands there may use the controls of a judge.
    [[nodiscard]] bool isJudge(const QString &position) const;

    // The shared folder with its pictures and sounds for verdicts and testimonies; empty for none.
    [[nodiscard]] QString folder() const { return m_file.value(QString(), QStringLiteral("misc")); }

    [[nodiscard]] PictureScaling scaling() const
    {
        return pictureScaling(m_file.value(QString(), QStringLiteral("scaling")));
    }
    // Whether its pictures fill the whole stage.
    [[nodiscard]] bool isStretched() const
    {
        return m_file.value(QString(), QStringLiteral("stretch")).startsWith(u"true");
    }

private:
    // Its section in the file: the part of the court it is on, or else its own name.
    [[nodiscard]] QString section(const QString &position) const;

    IniFile m_file;
};

} // namespace ao::courtroom
