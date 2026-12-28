// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "courtroom/chatmessage.h"

#include <QLatin1StringView>

#include <algorithm>
#include <limits>

namespace ao::courtroom {

namespace {

using protocol::FieldRange;

// The pair order that puts the speaker behind the partner.
constexpr int speakerBehind = 1;
constexpr QLatin1StringView noSound{"1"};
constexpr QLatin1StringView noPreanimation{"-"};

std::optional<Preanimation> preanimationOf(const ao2::MSToClient &packet, bool waits, bool hasExtensions)
{
    if (packet.preanim.isEmpty() || packet.preanim == noPreanimation) {
        return std::nullopt;
    }
    const bool playsTogether = hasExtensions && packet.noninterrupting_preanim;
    if (!waits && !playsTogether) {
        return std::nullopt;
    }
    return Preanimation{.name = packet.preanim, .textWaits = waits};
}

// When AO2-Client plays the sound: only with a preanimation, even one that is not there, or without a speaker.
std::optional<std::chrono::milliseconds> soundDelayOf(const ao2::MSToClient &packet, bool waits, bool hasExtensions)
{
    if (packet.emote.isEmpty()) {
        return std::chrono::milliseconds(0);
    }
    if (!waits && !(hasExtensions && packet.noninterrupting_preanim)) {
        return std::nullopt;
    }
    constexpr std::int64_t noDelay = 0;
    return soundDelayStep * std::max<std::int64_t>(noDelay, packet.sfx_delay);
}

std::optional<Partner> partnerOf(const ao2::MSToClient &packet, const ServerFeatures &features)
{
    if (packet.paired_charid <= noCharacter || packet.paired_name.isEmpty()) {
        return std::nullopt;
    }
    return Partner{.characterId = packet.paired_charid,
                   .folder = packet.paired_name,
                   .emote = packet.paired_emote,
                   .offset = packet.paired_offset,
                   .isFlipped = features.has(feature::flipping) && packet.paired_flip == ao2::Flip::horizontal,
                   .isSpeakerInFront = packet.paired_order != speakerBehind};
}

// The fields of what a client sends, in the order of AO2-Client; servers with fewer features get less of them.
namespace field {
constexpr qsizetype flip = 12;
constexpr qsizetype partner = 16;
constexpr qsizetype offset = 17;
// Each group is there for the feature of its name.
constexpr FieldRange shownames{.first = 15, .end = 19};
constexpr FieldRange loopingSounds{.first = 19, .end = 24};
constexpr FieldRange additiveText{.first = 24, .end = 25};
constexpr FieldRange effects{.first = 25, .end = 26};
} // namespace field

// What a server of old gets different from what aolib writes.
protocol::LegacyFields legacyFields(const ao2::MSToServer &packet, const ServerFeatures &features)
{
    protocol::LegacyFields legacy;
    const auto leaveOutWithout = [&legacy, &features](QLatin1StringView name, FieldRange group) {
        if (!features.has(name)) {
            legacy.omitted.push_back(group);
        }
    };
    leaveOutWithout(feature::shownames, field::shownames);
    leaveOutWithout(feature::loopingSounds, field::loopingSounds);
    leaveOutWithout(feature::additiveText, field::additiveText);
    leaveOutWithout(feature::effects, field::effects);

    if (!features.has(feature::flipping)) {
        // Servers of old have a character's number there.
        legacy.replaced[field::flip] = QString::number(packet.char_id);
    }
    if (packet.paired_charid != noCharacter && features.has(feature::effects)) {
        legacy.replaced[field::partner]
            = QString::number(packet.paired_charid) + u'^' + QString::number(packet.paired_order);
    }
    if (!features.has(feature::verticalOffsets)) {
        legacy.replaced[field::offset] = QString::number(packet.offset.x);
    }
    return legacy;
}

ao2::DeskModifier allowedDesk(ao2::DeskModifier desk, const ServerFeatures &features)
{
    if (!features.has(feature::deskModifiers)) {
        return ao2::DeskModifier::shown;
    }
    if (features.has(feature::expandedDeskModifiers)) {
        return desk;
    }
    switch (desk) {
    case ao2::DeskModifier::hide_during_preanim:
    case ao2::DeskModifier::hide_and_center_during_preanim:
        return ao2::DeskModifier::shown;
    case ao2::DeskModifier::show_during_preanim:
    case ao2::DeskModifier::show_during_preanim_then_center:
        return ao2::DeskModifier::hidden;
    case ao2::DeskModifier::hidden:
    case ao2::DeskModifier::shown:
        break;
    }
    return desk;
}

// The values AO2-Client replaces: 2 is a preanimation, 3 nothing, and 4 a zoom.
ao2::EmoteModifier knownEmoteModifier(ao2::EmoteModifier modifier)
{
    switch (modifier) {
    case ao2::EmoteModifier::preanim_and_objection:
        return ao2::EmoteModifier::preanim;
    case ao2::EmoteModifier::unused_3:
        return ao2::EmoteModifier::no_preanim;
    case ao2::EmoteModifier::unused_4:
        return ao2::EmoteModifier::zoom;
    case ao2::EmoteModifier::no_preanim:
    case ao2::EmoteModifier::preanim:
    case ao2::EmoteModifier::zoom:
    case ao2::EmoteModifier::objection_zoom:
        break;
    }
    return modifier;
}

} // namespace

bool isSound(const QString &name)
{
    // The schema names these three as "no sound", and AO2-Client finds no file by any of them.
    return !name.isEmpty() && name != QLatin1StringView("0") && name != noSound;
}

std::optional<ChatMessage> toChatMessage(const ao2::MSToClient &packet, const ServerFeatures &features,
                                         int characterCount)
{
    if (packet.char_id < noCharacter || packet.char_id >= characterCount) {
        return std::nullopt;
    }
    // What a server of 2.5 and older does not send, AO2-Client does not read.
    const bool hasExtensions = features.has(feature::shownames);

    bool waits = false;
    bool zooms = false;
    switch (packet.emote_modifier) {
    case ao2::EmoteModifier::preanim:
    case ao2::EmoteModifier::preanim_and_objection:
    // AO2-Client plays this one like a zoom, but without speed lines.
    case ao2::EmoteModifier::unused_4:
        waits = true;
        break;
    case ao2::EmoteModifier::objection_zoom:
        waits = true;
        zooms = true;
        break;
    case ao2::EmoteModifier::zoom:
        zooms = true;
        break;
    case ao2::EmoteModifier::no_preanim:
    case ao2::EmoteModifier::unused_3:
        break;
    }

    ChatMessage message;
    message.characterId = packet.char_id;
    message.character = packet.character;
    message.emote = packet.emote;
    message.text = packet.message.trimmed().isEmpty() ? QString() : packet.message;
    message.position = packet.side;
    message.desk = packet.desk_modifier;
    message.preanimation = preanimationOf(packet, waits, hasExtensions);
    const std::optional<std::chrono::milliseconds> soundDelay = soundDelayOf(packet, waits, hasExtensions);
    if (soundDelay && isSound(packet.sfx_name)) {
        message.sound
            = MessageSound{.name = packet.sfx_name, .delay = *soundDelay, .loops = hasExtensions && packet.sfx_looping};
    }
    message.shout = packet.shout_modifier;
    if (message.shout == ao2::ShoutModifier::custom) {
        message.customShout = packet.custom_shout.value_or(QString());
    }
    // The server counts from 1, as 0 was no evidence for clients of old.
    if (packet.evidence_id > 0) {
        message.evidence = packet.evidence_id - 1;
    }
    message.isFlipped = packet.flip == ao2::Flip::horizontal;
    message.textColor = packet.text_color;
    message.zooms = zooms;
    if (!hasExtensions) {
        message.hasRealization = packet.realization;
        return message;
    }

    message.showname = packet.showname;
    message.partner = partnerOf(packet, features);
    message.offset = packet.offset;
    if (packet.screenshake) {
        // Once with the text, unless that waits, and once with the sound.
        const bool isWithText = packet.emote_modifier == ao2::EmoteModifier::no_preanim
            || packet.emote_modifier == ao2::EmoteModifier::zoom;
        constexpr std::chrono::milliseconds withText{0};
        if (isWithText) {
            message.shakes.append(withText);
        }
        if (soundDelay && !(isWithText && *soundDelay == withText)) {
            message.shakes.append(*soundDelay);
        }
    }
    message.slides = packet.slide.value_or(false);
    if (features.has(feature::customBlips)) {
        message.blipName = packet.blip_name.value_or(QString());
    }
    if (!packet.frames_sfx.isEmpty()) {
        message.frameEffects = FrameEffects{
            .shake = packet.frames_shake, .realization = packet.frames_realization, .sound = packet.frames_sfx};
    }
    message.isAdditive = packet.additive;
    if (!packet.effect.name.isEmpty()) {
        message.effect = packet.effect;
    }
    message.hasRealization = packet.realization && !message.effect;
    return message;
}

protocol::OutgoingPacket toPacket(const OutgoingChatMessage &message, const ServerFeatures &features)
{
    constexpr int firstEvidence = 1;
    constexpr int noEvidence = 0;

    ao2::MSToServer packet;
    packet.desk_modifier = allowedDesk(message.desk, features);
    packet.preanim = message.preanimation;
    packet.character = message.character;
    packet.emote = message.emote;
    packet.message = message.text;
    packet.side = message.position;
    packet.sfx_name = message.sound.value_or(noSound);
    packet.emote_modifier = knownEmoteModifier(message.emoteModifier);
    if (message.addsPreanimationToZoom && !features.has(feature::preanimationZoom)) {
        packet.emote_modifier = ao2::EmoteModifier::zoom;
    }
    packet.char_id = message.characterId;
    packet.sfx_delay = static_cast<int>(
        std::clamp<std::int64_t>(message.soundDelay / soundDelayStep, 0, std::numeric_limits<int>::max()));
    const bool isCustomShout = message.shout == ao2::ShoutModifier::custom;
    const bool isCustomShoutAllowed = features.has(feature::customShouts);
    packet.shout_modifier = isCustomShout && !isCustomShoutAllowed ? ao2::ShoutModifier::none : message.shout;
    if (isCustomShout && isCustomShoutAllowed) {
        packet.custom_shout = message.customShout;
    }
    const bool hasEvidence
        = message.evidence && *message.evidence >= 0 && *message.evidence < std::numeric_limits<int>::max();
    packet.evidence_id = hasEvidence ? *message.evidence + firstEvidence : noEvidence;
    packet.flip = features.has(feature::flipping) && message.isFlipped ? ao2::Flip::horizontal : ao2::Flip::none;
    packet.realization = message.hasRealization;
    packet.text_color = message.textColor;

    if (features.has(feature::shownames)) {
        packet.showname = message.showname;
        const bool hasPartner
            = message.partnerId && *message.partnerId > noCharacter && *message.partnerId != message.characterId;
        packet.paired_charid = hasPartner ? *message.partnerId : noCharacter;
        packet.paired_order = features.has(feature::effects) && !message.isSpeakerInFront ? speakerBehind : 0;
        packet.offset = message.offset;
        packet.noninterrupting_preanim = message.preanimationDoesNotWait;
    }
    if (features.has(feature::loopingSounds)) {
        packet.sfx_looping = message.soundLoops;
        packet.screenshake = message.shakesScreen;
        packet.frames_shake = message.frameEffects.shake;
        packet.frames_realization = message.frameEffects.realization;
        packet.frames_sfx = message.frameEffects.sound;
    }
    packet.additive = features.has(feature::additiveText) && message.isAdditive;
    if (features.has(feature::effects)) {
        packet.effect = message.effect;
    }
    if (features.has(feature::customBlips)) {
        packet.blip_name = message.blipName;
        packet.slide = message.slides;
    }
    return {.player = {}, .packet = packet, .legacy = legacyFields(packet, features)};
}

void addExtras(ChatMessage &message, const ao2::MEXToClient &extras)
{
    message.look = look::readLook(extras.look);
    message.letterEffects = look::readTextEffects(extras.text_effects, message.text);
    if (message.partner) {
        message.partner->look = look::readLook(extras.partner_look);
    }
}

QList<Companion> companionsOf(const ChatMessage &message)
{
    QList<Companion> companions;
    if (message.group) {
        const PairScene &group = *message.group;
        for (qsizetype i = group.figures.size() - 1; i >= 0; --i) {
            const PairScene::Figure &figure = group.figures.at(i);
            // Whoever is somewhere else is not to be seen from here, except in a court that shows it all.
            if (group.layout != PairLayout::Wide && figure.position != message.position) {
                continue;
            }
            companions.append({.number = figure.number,
                               .folder = figure.folder,
                               .emote = figure.emote,
                               .position = group.layout == PairLayout::Wide ? figure.position : QString(),
                               .offset = figure.offset,
                               .isFlipped = figure.isFlipped,
                               .isInFront = i < group.inFront,
                               .look = figure.look});
        }
    } else if (message.partner) {
        const Partner &partner = *message.partner;
        companions.append({.number = -1,
                           .folder = partner.folder,
                           .emote = partner.emote,
                           .position = {},
                           .offset = partner.offset,
                           .isFlipped = partner.isFlipped,
                           .isInFront = !partner.isSpeakerInFront,
                           .look = partner.look});
    }
    return companions;
}

std::shared_ptr<const ChatMessage> asCommentary(ChatMessage message)
{
    if (message.group) {
        message.group->layout = PairLayout::Commentary;
    }
    return std::make_shared<const ChatMessage>(std::move(message));
}

std::shared_ptr<const ChatMessage> withoutStyles(ChatMessage message)
{
    message.look = {};
    message.letterEffects.clear();
    if (message.partner) {
        message.partner->look = {};
    }
    if (message.group) {
        for (PairScene::Figure &figure : message.group->figures) {
            figure.look = {};
        }
    }
    return std::make_shared<const ChatMessage>(std::move(message));
}

std::optional<ao2::MEXToServer> extrasOf(const OutgoingChatMessage &message, const ServerFeatures &features)
{
    ao2::MEXToServer extras{.look = look::writeLook(message.look),
                            .text_effects = look::writeTextEffects(message.letterEffects, message.text),
                            .extras = {}};
    const bool isUsual = extras.look.isEmpty() && extras.text_effects.isEmpty();
    return isUsual || !features.has(feature::messageExtras) ? std::nullopt : std::optional(std::move(extras));
}

} // namespace ao::courtroom
