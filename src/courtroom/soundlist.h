// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include <QByteArray>
#include <QList>
#include <QString>

namespace ao::courtroom {

// A sound that a character or a server offers for messages.
struct ListedSound
{
    // The name of the sound in a message.
    QString sound;
    // The name that the player sees.
    QString title;

    bool operator==(const ListedSound &) const = default;
};

// The file soundlist.ini, with a line for each sound: its name, and what to call it after a "=".
[[nodiscard]] QList<ListedSound> readSoundList(const QByteArray &file);

} // namespace ao::courtroom
