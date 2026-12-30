// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "courtroom/emote.h"

#include "values/convert.h"

#include <QStringList>

#include <algorithm>
#include <cstdint>

namespace ao::courtroom {

using namespace Qt::StringLiterals;

namespace {

// No character has as many, but a file can claim anything.
constexpr int mostEmotes = 5000;

ao2::EmoteModifier emoteModifierOf(const QString &text)
{
    const int number = text.toInt();
    const bool isKnown = number >= static_cast<int>(ao2::EmoteModifier::no_preanim)
        && number <= static_cast<int>(ao2::EmoteModifier::objection_zoom);
    return isKnown ? static_cast<ao2::EmoteModifier>(number) : ao2::EmoteModifier::no_preanim;
}

std::optional<ao2::DeskModifier> deskModifierOf(const QString &text)
{
    // Below all of them when it is none.
    const int number = values::numberIn(text).value_or(-1);
    const bool isKnown = number >= static_cast<int>(ao2::DeskModifier::hidden)
        && number <= static_cast<int>(ao2::DeskModifier::show_during_preanim_then_center);
    return isKnown ? std::optional(static_cast<ao2::DeskModifier>(number)) : std::nullopt;
}

// AO2-Client's get_emote and the functions around it (text_file_functions.cpp).
Emote readEmote(const IniFile &file, const QString &number)
{
    constexpr qsizetype fewestParts = 4;
    enum Part : std::uint8_t { Name, Preanimation, Picture, Modifier, Desk };

    Emote emote;
    const QStringList parts = file.value(u"Emotions"_s, number).split(u'#');
    if (parts.size() < fewestParts) {
        emote.name = u"normal"_s;
        emote.picture = emote.name;
    } else {
        emote.name = parts.at(Name);
        emote.preanimation = parts.at(Preanimation);
        emote.picture = parts.at(Picture);
        emote.modifier = emoteModifierOf(parts.at(Modifier));
        emote.desk = deskModifierOf(parts.value(Desk));
    }
    if (const QString sound = file.value(u"SoundN"_s, number); !sound.isEmpty()) {
        emote.sound = sound;
    }
    const QString delay = file.value(u"SoundT"_s, number);
    emote.soundDelay = soundDelayStep * (delay.isEmpty() ? 1 : std::max(delay.toInt(), 0));
    emote.soundLoops = file.value(u"SoundL"_s, number) == u"1";
    if (const int options = file.value(u"OptionsN"_s, number).toInt(); options > 0) {
        const QString section = u"Options%1"_s.arg(options);
        emote.showname = file.value(section, u"showname"_s);
        emote.blips = file.value(section, u"blips"_s);
    }
    return emote;
}

} // namespace

QList<Emote> readEmotes(const IniFile &file)
{
    const int count = std::clamp(file.value(u"Emotions"_s, u"number"_s).toInt(), 0, mostEmotes);
    QList<Emote> emotes;
    emotes.reserve(count);
    for (int number = 1; number <= count; ++number) {
        emotes.append(readEmote(file, QString::number(number)));
    }
    return emotes;
}

// As AO2-Client does it (courtroom.cpp, on_chat_return_pressed).
OutgoingChatMessage messageWith(const Emote &emote, PreanimationUse use)
{
    const bool usuallyZooms
        = emote.modifier == ao2::EmoteModifier::zoom || emote.modifier == ao2::EmoteModifier::objection_zoom;
    const bool zooms = usuallyZooms || emote.modifier == ao2::EmoteModifier::unused_4;

    OutgoingChatMessage message;
    message.emote = emote.picture;
    message.preanimation = emote.preanimation;
    // Characters from before there was a desk modifier hide the desk by zooming.
    message.desk = emote.desk.value_or(usuallyZooms ? ao2::DeskModifier::hidden : ao2::DeskModifier::shown);
    if (use == PreanimationUse::BeforeText) {
        message.emoteModifier = zooms ? ao2::EmoteModifier::objection_zoom : ao2::EmoteModifier::preanim;
        message.addsPreanimationToZoom = zooms && emote.modifier != ao2::EmoteModifier::objection_zoom;
    } else {
        message.emoteModifier = zooms ? ao2::EmoteModifier::zoom : ao2::EmoteModifier::no_preanim;
    }
    // The modifier would make the text wait, so AO2-Client leaves it out here.
    message.preanimationDoesNotWait = use == PreanimationUse::WithText;
    if (use != PreanimationUse::None) {
        message.sound = emote.sound;
    }
    message.soundDelay = emote.soundDelay;
    message.soundLoops = emote.soundLoops;
    return message;
}

} // namespace ao::courtroom
