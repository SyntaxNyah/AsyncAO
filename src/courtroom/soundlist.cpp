// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "courtroom/soundlist.h"

#include <QStringTokenizer>

namespace ao::courtroom {

QList<ListedSound> readSoundList(const QByteArray &file)
{
    // No server has as many, but a file can be anything.
    constexpr qsizetype mostSounds = 10'000;

    QList<ListedSound> sounds;
    const QString text = QString::fromUtf8(file);
    for (const QStringView line : QStringTokenizer(text, u'\n')) {
        const qsizetype separator = line.indexOf(u'=');
        const QString sound = line.first(separator < 0 ? line.size() : separator).trimmed().toString();
        const QString title = separator < 0 ? QString() : line.sliced(separator + 1).trimmed().toString();
        if (!sound.isEmpty() && sounds.size() < mostSounds) {
            sounds.append({.sound = sound, .title = title.isEmpty() ? sound : title});
        }
    }
    return sounds;
}

} // namespace ao::courtroom
