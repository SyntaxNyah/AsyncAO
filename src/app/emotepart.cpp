// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/emotepart.h"

#include "ui/flag.h"

#include <algorithm>
#include <iterator>

namespace ao::app {

using namespace Qt::StringLiterals;

EmotePart::EmotePart(ui::Screen &screen, Courtroom &courtroom, QObject *page) : CourtroomPart(screen, courtroom, page)
{
    m_handlers.onNumber(u"emote"_s, {{u"emotes"_s}}, [this](int number) {
        m_courtroom.chooseEmote(number - 1);
        goOnWriting();
    });
    // From the stage to the panel.
    m_handlers.onAction(u"emote.use"_s, [this](const QString &which) {
        const auto emotes = m_courtroom.emotes();
        const auto named = std::ranges::find_if(emotes, [&which](const courtroom::Emote &emote) {
            return emote.name.compare(which.trimmed(), Qt::CaseInsensitive) == 0;
        });
        const qsizetype emote = named != emotes.end() ? std::distance(emotes.begin(), named) : which.toInt() - 1;
        if (emote >= 0 && emote < emotes.size()) {
            m_courtroom.chooseEmote(emote);
            // Choosing the same one again would turn it around.
            m_courtroom.setPlaysPreanimation(emotes.at(emote).wantsPreanimation());
        }
    });
    onStep(u"emote"_s, [this](int step) {
        // Choosing the same one again would turn it around.
        if (const qsizetype count = m_courtroom.emotes().size(); count > 1) {
            m_courtroom.chooseEmote(stepFrom(m_courtroom.emote(), step, count));
        }
    });
}

void EmotePart::addTo(ui::Model &model) const
{
    const QString &character = m_courtroom.character();
    const courtroom::AssetAddresses &assets = m_courtroom.room().assets();
    QList<ui::Model::Entry> emotes;
    qsizetype number = 0;
    for (const courtroom::Emote &emote : m_courtroom.emotes()) {
        ++number;
        emotes.append({{u"id"_s, QString::number(number)},
                       {u"name"_s, emote.name},
                       {u"icon"_s, assets.emoteButton(character, number, false).toString()},
                       {u"icon.on"_s, assets.emoteButton(character, number, true).toString()},
                       {u"on"_s, ui::flag(number - 1 == m_courtroom.emote())}});
    }
    model.lists.insert(u"emotes"_s, emotes);
}

} // namespace ao::app

#include "moc_emotepart.cpp"
