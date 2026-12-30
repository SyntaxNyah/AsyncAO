// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "courtroom/assetaddresses.h"
#include "courtroom/chatmessage.h"
#include "courtroom/soundlist.h"
#include "media/mediamanager.h"

#include <QList>
#include <QObject>
#include <QString>
#include <QUrl>

#include <optional>

namespace ao::app {

// The sound that the player gives their messages instead of the emote's, and those that there are to choose from.
class MessageSoundChoice : public QObject
{
    Q_OBJECT

public:
    explicit MessageSoundChoice(media::MediaManager &media) : m_media(media) { }

    // Back to the emote's own, and other sounds to choose from. The character is empty for somebody who only watches.
    void setCharacter(const courtroom::AssetAddresses &assets, const QString &character);

    // The sounds of the character, then those of the server.
    [[nodiscard]] QList<courtroom::ListedSound> list() const { return m_ofCharacter + m_ofServer; }

    // Nothing for the emote's own, empty for silence.
    [[nodiscard]] const std::optional<QString> &chosen() const { return m_chosen; }
    void choose(const std::optional<QString> &sound);

    // As in AO2-Client, one that is not in the list takes the place of an effect's sound, and so does silence.
    [[nodiscard]] bool replacesThatOfEffects() const;
    // Puts it into a message of the player. With `isAlwaysHeard` the message plays it without a preanimation too.
    void addTo(courtroom::OutgoingChatMessage &message, bool isAlwaysHeard) const;

Q_SIGNALS:
    void changed();

private:
    void load(const QUrl &file, const QUrl &otherFile, QList<courtroom::ListedSound> MessageSoundChoice::*list);

    media::MediaManager &m_media;
    // The folder of the character that the lists are for.
    QUrl m_folder;
    QList<courtroom::ListedSound> m_ofCharacter;
    QList<courtroom::ListedSound> m_ofServer;
    std::optional<QString> m_chosen;
};

} // namespace ao::app
