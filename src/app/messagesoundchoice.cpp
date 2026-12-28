// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/messagesoundchoice.h"

#include <algorithm>
#include <chrono>

namespace ao::app {

using namespace Qt::StringLiterals;

void MessageSoundChoice::setCharacter(const courtroom::AssetAddresses &assets, const QString &character)
{
    m_folder = character.isEmpty() ? QUrl() : assets.characterFile(character);
    m_ofCharacter.clear();
    m_ofServer.clear();
    m_chosen.reset();
    if (!m_folder.isEmpty()) {
        // The second name is that of Danganronpa Online.
        load(assets.ofCharacter(character, u"soundlist.ini"_s), assets.ofCharacter(character, u"sounds.ini"_s),
             &MessageSoundChoice::m_ofCharacter);
        load(assets.unsorted(u"soundlist.ini"_s), {}, &MessageSoundChoice::m_ofServer);
    }
    Q_EMIT changed();
}

void MessageSoundChoice::load(const QUrl &file, const QUrl &otherFile,
                              QList<courtroom::ListedSound> MessageSoundChoice::*list)
{
    m_media.get({.name = file}).then(this, [this, folder = m_folder, otherFile, list](const media::MediaResult &found) {
        if (folder != m_folder) {
            return;
        }
        this->*list = found ? courtroom::readSoundList(found->bytes) : QList<courtroom::ListedSound>();
        if ((this->*list).isEmpty() && !otherFile.isEmpty()) {
            load(otherFile, {}, list);
        } else {
            Q_EMIT changed();
        }
    });
}

void MessageSoundChoice::choose(const std::optional<QString> &sound)
{
    m_chosen = sound;
    Q_EMIT changed();
}

bool MessageSoundChoice::replacesThatOfEffects() const
{
    return m_chosen && !std::ranges::contains(list(), *m_chosen, &courtroom::ListedSound::sound);
}

// As AO2-Client does it (courtroom.cpp, on_chat_return_pressed).
void MessageSoundChoice::addTo(courtroom::OutgoingChatMessage &message, bool isAlwaysHeard) const
{
    if (!m_chosen) {
        return;
    }
    message.sound = m_chosen->isEmpty() ? std::nullopt : m_chosen;
    const bool isIdle = message.emoteModifier == ao2::EmoteModifier::no_preanim;
    const bool isZoom = message.emoteModifier == ao2::EmoteModifier::zoom;
    if (isAlwaysHeard && message.sound && !message.preanimationDoesNotWait && (isIdle || isZoom)) {
        // Clients only play sounds with a preanimation, so there is one that shows nothing.
        message.preanimation.clear();
        message.soundDelay = std::chrono::milliseconds(0);
        message.emoteModifier = isIdle ? ao2::EmoteModifier::preanim : ao2::EmoteModifier::objection_zoom;
        message.addsPreanimationToZoom = isZoom;
    }
}

} // namespace ao::app

#include "moc_messagesoundchoice.cpp"
