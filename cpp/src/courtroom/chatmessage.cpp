#include "courtroom/chatmessage.h"

#include <QString>

#include <algorithm>
#include <limits>
#include <string_view>
#include <vector>

namespace ao::courtroom {

namespace {

constexpr int noCharacter = -1;
// The pair order that puts the speaker behind the partner.
constexpr int speakerBehind = 1;
constexpr std::string_view noSound = "1";
constexpr std::string_view noPreanimation = "-";

bool isBlank(const std::string &text)
{
    return QString::fromStdString(text).trimmed().isEmpty();
}

bool isSound(const std::string &name)
{
    // The schema names these three as "no sound", and AO2-Client finds no file by any of them.
    return !name.empty() && name != "0" && name != noSound;
}

std::optional<Preanimation> preanimationOf(const aolib::MSToClient &packet, bool waits, bool hasExtensions)
{
    if (packet.preanim.empty() || packet.preanim == noPreanimation) {
        return std::nullopt;
    }
    const bool playsTogether = hasExtensions && packet.noninterrupting_preanim;
    if (!waits && !playsTogether) {
        return std::nullopt;
    }
    return Preanimation{.name = packet.preanim, .textWaits = waits};
}

std::optional<Partner> partnerOf(const aolib::MSToClient &packet, const ServerFeatures &features)
{
    if (packet.paired_charid <= noCharacter || packet.paired_name.empty()) {
        return std::nullopt;
    }
    return Partner{.characterId = packet.paired_charid,
                   .folder = packet.paired_name,
                   .emote = packet.paired_emote,
                   .offset = packet.paired_offset,
                   .isFlipped = features.has(feature::flipping) && packet.paired_flip == aolib::Flip::horizontal,
                   .isSpeakerInFront = packet.paired_order != speakerBehind};
}

// What goes to a server, field by field in the order of AO2-Client, which a server with fewer features sends less of.
struct FieldsForFeatures : aolib::MSToServer
{
    FieldsForFeatures() = default;
    FieldsForFeatures(const FieldsForFeatures &) = delete;
    FieldsForFeatures &operator=(const FieldsForFeatures &) = delete;
    FieldsForFeatures(FieldsForFeatures &&) = delete;
    FieldsForFeatures &operator=(FieldsForFeatures &&) = delete;
    ~FieldsForFeatures() override = default;

    bool hasFlipping = false;
    bool hasShownames = false;
    bool hasVerticalOffsets = false;
    bool hasLoopingSounds = false;
    bool hasAdditiveText = false;
    bool hasEffects = false;

    [[nodiscard]] std::vector<std::string> args() const override
    {
        // Where the fields are in what aolib writes.
        constexpr std::size_t flipField = 12;
        constexpr std::size_t partnerField = 16;
        constexpr std::size_t offsetField = 17;
        constexpr std::size_t firstExtensionField = 15;
        constexpr std::size_t firstLoopingField = 19;
        constexpr std::size_t additiveField = 24;
        constexpr std::size_t effectField = 25;

        std::vector<std::string> all = MSToServer::args();
        if (!hasFlipping) {
            // Servers of old have a character's number there.
            all.at(flipField) = std::to_string(char_id);
        }
        if (paired_charid != noCharacter && hasEffects) {
            all.at(partnerField) = std::to_string(paired_charid) + "^" + std::to_string(paired_order);
        }
        if (!hasVerticalOffsets) {
            all.at(offsetField) = std::to_string(offset.x);
        }

        std::vector<std::string> fields(all.begin(), all.begin() + firstExtensionField);
        const auto append = [&all, &fields](bool isWanted, std::size_t first, std::size_t end) {
            if (isWanted) {
                fields.insert(fields.end(), all.begin() + static_cast<std::ptrdiff_t>(first),
                              all.begin() + static_cast<std::ptrdiff_t>(end));
            }
        };
        append(hasShownames, firstExtensionField, firstLoopingField);
        append(hasLoopingSounds, firstLoopingField, additiveField);
        append(hasAdditiveText, additiveField, effectField);
        append(hasEffects, effectField, all.size());
        return fields;
    }
};

aolib::DeskModifier allowedDesk(aolib::DeskModifier desk, const ServerFeatures &features)
{
    if (!features.has(feature::deskModifiers)) {
        return aolib::DeskModifier::shown;
    }
    if (features.has(feature::expandedDeskModifiers)) {
        return desk;
    }
    switch (desk) {
    case aolib::DeskModifier::hide_during_preanim:
    case aolib::DeskModifier::hide_and_center_during_preanim:
        return aolib::DeskModifier::shown;
    case aolib::DeskModifier::show_during_preanim:
    case aolib::DeskModifier::show_during_preanim_then_center:
        return aolib::DeskModifier::hidden;
    case aolib::DeskModifier::hidden:
    case aolib::DeskModifier::shown:
        break;
    }
    return desk;
}

// The values AO2-Client replaces: 2 is a preanimation, 3 nothing, and 4 a zoom.
aolib::EmoteModifier knownEmoteModifier(aolib::EmoteModifier modifier)
{
    switch (modifier) {
    case aolib::EmoteModifier::preanim_and_objection:
        return aolib::EmoteModifier::preanim;
    case aolib::EmoteModifier::unused_3:
        return aolib::EmoteModifier::no_preanim;
    case aolib::EmoteModifier::unused_4:
        return aolib::EmoteModifier::zoom;
    case aolib::EmoteModifier::no_preanim:
    case aolib::EmoteModifier::preanim:
    case aolib::EmoteModifier::zoom:
    case aolib::EmoteModifier::objection_zoom:
        break;
    }
    return modifier;
}

} // namespace

std::optional<ChatMessage> toChatMessage(const aolib::MSToClient &packet, const ServerFeatures &features,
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
    case aolib::EmoteModifier::preanim:
    case aolib::EmoteModifier::preanim_and_objection:
        waits = true;
        break;
    case aolib::EmoteModifier::unused_4:
    case aolib::EmoteModifier::objection_zoom:
        waits = true;
        zooms = true;
        break;
    case aolib::EmoteModifier::zoom:
        zooms = true;
        break;
    case aolib::EmoteModifier::no_preanim:
    case aolib::EmoteModifier::unused_3:
        break;
    }

    ChatMessage message;
    message.characterId = packet.char_id;
    message.character = packet.character;
    message.emote = packet.emote;
    message.text = isBlank(packet.message) ? std::string() : packet.message;
    message.position = aolib::side_to_string(packet.side);
    message.desk = packet.desk_modifier;
    message.preanimation = preanimationOf(packet, waits, hasExtensions);
    if (isSound(packet.sfx_name)) {
        constexpr std::int64_t noDelay = 0;
        message.sound = MessageSound{.name = packet.sfx_name,
                                     .delay = soundDelayStep * std::max<std::int64_t>(noDelay, packet.sfx_delay),
                                     .loops = hasExtensions && packet.sfx_looping};
    }
    message.shout = packet.shout_modifier;
    // The server counts from 1, as 0 was no evidence for clients of old.
    if (packet.evidence_id > 0) {
        message.evidence = packet.evidence_id - 1;
    }
    message.isFlipped = packet.flip == aolib::Flip::horizontal;
    message.textColor = packet.text_color;
    message.zooms = zooms;
    if (!hasExtensions) {
        message.hasRealization = packet.realization;
        return message;
    }

    message.showname = packet.showname;
    message.partner = partnerOf(packet, features);
    message.offset = packet.offset;
    message.shakesScreen = packet.screenshake;
    if (!packet.frames_sfx.empty()) {
        message.frameEffects = FrameEffects{
            .shake = packet.frames_shake, .realization = packet.frames_realization, .sound = packet.frames_sfx};
    }
    message.isAdditive = packet.additive;
    if (!packet.effect.name.empty()) {
        message.effect = packet.effect;
    }
    message.hasRealization = packet.realization && !message.effect;
    return message;
}

std::shared_ptr<const aolib::Outgoing> toPacket(const OutgoingChatMessage &message, const ServerFeatures &features)
{
    constexpr int firstEvidence = 1;
    constexpr int noEvidence = 0;

    auto fields = std::make_shared<FieldsForFeatures>();
    fields->hasFlipping = features.has(feature::flipping);
    fields->hasShownames = features.has(feature::shownames);
    fields->hasVerticalOffsets = features.has(feature::verticalOffsets);
    fields->hasLoopingSounds = features.has(feature::loopingSounds);
    fields->hasAdditiveText = features.has(feature::additiveText);
    fields->hasEffects = features.has(feature::effects);

    fields->desk_modifier = allowedDesk(message.desk, features);
    fields->preanim = message.preanimation;
    fields->character = message.character;
    fields->emote = message.emote;
    fields->message = message.text;
    fields->side = aolib::side_from_string(message.position);
    fields->sfx_name = message.sound.value_or(std::string(noSound));
    fields->emote_modifier = knownEmoteModifier(message.emoteModifier);
    fields->char_id = message.characterId;
    fields->sfx_delay = static_cast<int>(
        std::clamp<std::int64_t>(message.soundDelay / soundDelayStep, 0, std::numeric_limits<int>::max()));
    const bool isCustomShoutAllowed = features.has(feature::customShouts);
    fields->shout_modifier = message.shout == aolib::ShoutModifier::custom && !isCustomShoutAllowed
        ? aolib::ShoutModifier::none
        : message.shout;
    const bool hasEvidence
        = message.evidence && *message.evidence >= 0 && *message.evidence < std::numeric_limits<int>::max();
    fields->evidence_id = hasEvidence ? *message.evidence + firstEvidence : noEvidence;
    fields->flip = fields->hasFlipping && message.isFlipped ? aolib::Flip::horizontal : aolib::Flip::none;
    fields->realization = message.hasRealization;
    fields->text_color = message.textColor;

    if (fields->hasShownames) {
        fields->showname = message.showname;
        const bool hasPartner
            = message.partnerId && *message.partnerId > noCharacter && *message.partnerId != message.characterId;
        fields->paired_charid = hasPartner ? *message.partnerId : noCharacter;
        fields->paired_order = fields->hasEffects && !message.isSpeakerInFront ? speakerBehind : 0;
        fields->offset = message.offset;
        fields->noninterrupting_preanim = message.preanimationDoesNotWait;
    }
    if (fields->hasLoopingSounds) {
        fields->sfx_looping = message.soundLoops;
        fields->screenshake = message.shakesScreen;
        fields->frames_shake = message.frameEffects.shake;
        fields->frames_realization = message.frameEffects.realization;
        fields->frames_sfx = message.frameEffects.sound;
    }
    fields->additive = fields->hasAdditiveText && message.isAdditive;
    if (fields->hasEffects) {
        fields->effect = message.effect;
    }
    return fields;
}

} // namespace ao::courtroom
