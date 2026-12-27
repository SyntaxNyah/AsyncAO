#pragma once

#include <QByteArray>
#include <QList>
#include <QString>

namespace ao::courtroom {

// A sound that a character or a server offers for messages.
struct ListedSound
{
    // As a message names it.
    QString sound;
    // For the player.
    QString title;

    bool operator==(const ListedSound &) const = default;
};

// The file soundlist.ini, with a line for each sound: its name, and what to call it after a "=".
[[nodiscard]] QList<ListedSound> readSoundList(const QByteArray &file);

} // namespace ao::courtroom
