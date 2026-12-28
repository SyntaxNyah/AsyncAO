// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "courtroom/pairgroup.h"
#include "courtroom/serverfeatures.h"
#include "look/look.h"
#include "look/texteffects.h"
#include "protocol/serverprotocol.h"

#include <QList>
#include <QString>

#include <ao2/packets.h>
#include <chrono>
#include <memory>
#include <optional>

namespace ao::courtroom {

// AO's number for "no character".
inline constexpr int noCharacter = -1;

// The delay of a sound counts in steps of this length.
inline constexpr std::chrono::milliseconds soundDelayStep{40};

struct Preanimation
{
    QString name;
    // Whether the text starts only when it is over.
    bool textWaits = false;
};

struct MessageSound
{
    QString name;
    std::chrono::milliseconds delay{0};
    bool loops = false;
};

// The character that stands next to the speaker.
struct Partner
{
    int characterId = 0;
    QString folder;
    QString emote;
    ao2::Offset offset;
    bool isFlipped = false;
    bool isSpeakerInFront = true;
    look::Look look{}; // NOLINT(readability-redundant-member-init)
};

// What a character file says to do on single frames of an animation.
struct FrameEffects
{
    QString shake;
    QString realization;
    QString sound;
};

// What one in-character message means for the stage.
struct ChatMessage
{
    // The speaker's place in the list of characters; -1 for no one.
    int characterId = noCharacter;
    QString character;
    QString emote;
    // Empty for a message that only changes the stage.
    QString text;
    // Empty to use the character's own.
    QString showname;
    QString position;
    ao2::DeskModifier desk = ao2::DeskModifier::shown;
    // Nothing when the preanimation is not played.
    std::optional<Preanimation> preanimation;
    // Nothing when it is not played.
    std::optional<MessageSound> sound;
    ao2::ShoutModifier shout = ao2::ShoutModifier::none;
    // Empty for the character's own custom shout.
    QString customShout;
    // The place in the evidence list.
    std::optional<int> evidence;
    bool isFlipped = false;
    // Flashes the screen, unless an effect takes its place.
    bool hasRealization = false;
    ao2::TextColor textColor = ao2::TextColor::white;
    std::optional<Partner> partner;
    // Takes the place of the partner.
    std::optional<PairScene> group;
    ao2::Offset offset;
    // Speed lines come when the character begins to speak, and the partner goes away.
    bool zooms = false;
    // When the screen shakes, counted from the end of the shout.
    QList<std::chrono::milliseconds> shakes;
    std::optional<FrameEffects> frameEffects;
    // The text goes on after the one before.
    bool isAdditive = false;
    std::optional<ao2::Effect> effect;
    // Empty to use the character's own.
    QString blipName;
    // The stage slides to the speaker's position.
    bool slides = false;
    look::Look look;
    // Over the text with its markup.
    QList<look::EffectRange> letterEffects;
};

// Whether a member of a pair group says it from the corner.
[[nodiscard]] inline bool isComment(const ChatMessage &message)
{
    return message.group && message.group->isComment();
}

// Somebody who stands next to the speaker.
struct Companion
{
    // Of the player in a pair group; -1 in an ordinary pair.
    int number = -1;
    QString folder;
    QString emote;
    // Empty for that of the speaker.
    QString position;
    ao2::Offset offset;
    bool isFlipped = false;
    bool isInFront = false;
    look::Look look;
};
// From the farthest to the nearest.
[[nodiscard]] QList<Companion> companionsOf(const ChatMessage &message);

// What the player says. Only what the server's features allow reaches the server.
struct OutgoingChatMessage
{
    QString character;
    int characterId = 0;
    QString emote;
    QString text;
    QString position;
    ao2::DeskModifier desk = ao2::DeskModifier::shown;
    QString preanimation;
    ao2::EmoteModifier emoteModifier = ao2::EmoteModifier::no_preanim;
    // The player wants the preanimation of an emote that only zooms. Not every server knows that.
    bool addsPreanimationToZoom = false;
    // Nothing for no sound.
    std::optional<QString> sound;
    std::chrono::milliseconds soundDelay{0};
    ao2::ShoutModifier shout = ao2::ShoutModifier::none;
    // Only for a custom shout; empty for the character's own.
    QString customShout;
    // The place in the evidence list.
    std::optional<int> evidence;
    bool isFlipped = false;
    bool hasRealization = false;
    ao2::TextColor textColor = ao2::TextColor::white;
    // Empty to use the character's own.
    QString showname;
    std::optional<int> partnerId;
    bool isSpeakerInFront = true;
    ao2::Offset offset;
    // Starts the preanimation together with the text.
    bool preanimationDoesNotWait = false;
    bool soundLoops = false;
    bool shakesScreen = false;
    FrameEffects frameEffects;
    bool isAdditive = false;
    ao2::Effect effect;
    // Empty to use the character's own.
    QString blipName;
    bool slides = false;
    look::Look look;
    QList<look::EffectRange> letterEffects;
};

// Whether it names one: 0 and 1 stand for none.
[[nodiscard]] bool isSound(const QString &name);

// Nothing for a message that AO2-Client does not show either.
[[nodiscard]] std::optional<ChatMessage> toChatMessage(const ao2::MSToClient &packet, const ServerFeatures &features,
                                                       int characterCount);

// Adds what came with the message.
void addExtras(ChatMessage &message, const ao2::MEXToClient &extras);

// The same with one member of the group on the stage, and the others in the corner.
[[nodiscard]] std::shared_ptr<const ChatMessage> asCommentary(ChatMessage message);

// The same without anybody's style or letter effects.
[[nodiscard]] std::shared_ptr<const ChatMessage> withoutStyles(ChatMessage message);

// What goes before the message; nothing when it looks as usual.
[[nodiscard]] std::optional<ao2::MEXToServer> extrasOf(const OutgoingChatMessage &message,
                                                       const ServerFeatures &features);

// The player is left empty; the ServerSession fills it in.
[[nodiscard]] protocol::OutgoingPacket toPacket(const OutgoingChatMessage &message, const ServerFeatures &features);

} // namespace ao::courtroom
