#pragma once

#include "courtroom/serverfeatures.h"

#include <aolib/aolib.hpp>
#include <chrono>
#include <memory>
#include <optional>
#include <string>

namespace ao::courtroom {

// The delay of a sound counts in steps of this length.
inline constexpr std::chrono::milliseconds soundDelayStep{40};

struct Preanimation
{
    std::string name;
    // Whether the text starts only when it is over.
    bool textWaits = false;
};

struct MessageSound
{
    std::string name;
    std::chrono::milliseconds delay{0};
    bool loops = false;
};

// The character that stands next to the speaker.
struct Partner
{
    int characterId = 0;
    std::string folder;
    std::string emote;
    aolib::Offset offset;
    bool isFlipped = false;
    bool isSpeakerInFront = true;
};

// What a character file says to do on single frames of an animation.
struct FrameEffects
{
    std::string shake;
    std::string realization;
    std::string sound;
};

// What one in-character message means for the stage.
struct ChatMessage
{
    // The speaker's place in the list of characters; -1 for no one.
    int characterId = -1;
    std::string character;
    std::string emote;
    // Empty for a message that only changes the stage.
    std::string text;
    // Empty to use the character's own.
    std::string showname;
    std::string position;
    aolib::DeskModifier desk = aolib::DeskModifier::shown;
    // Nothing when the preanimation is not played.
    std::optional<Preanimation> preanimation;
    std::optional<MessageSound> sound;
    aolib::ShoutModifier shout = aolib::ShoutModifier::none;
    // The place in the evidence list.
    std::optional<int> evidence;
    bool isFlipped = false;
    // Flashes the screen, unless an effect takes its place.
    bool hasRealization = false;
    aolib::TextColor textColor = aolib::TextColor::white;
    std::optional<Partner> partner;
    aolib::Offset offset;
    // The desk and the partner go away and speed lines come.
    bool zooms = false;
    bool shakesScreen = false;
    std::optional<FrameEffects> frameEffects;
    // The text goes on after the one before.
    bool isAdditive = false;
    std::optional<aolib::Effect> effect;
};

// What the player says. Only what the server's features allow reaches the server.
struct OutgoingChatMessage
{
    std::string character;
    int characterId = 0;
    std::string emote;
    std::string text;
    std::string position;
    aolib::DeskModifier desk = aolib::DeskModifier::shown;
    std::string preanimation;
    aolib::EmoteModifier emoteModifier = aolib::EmoteModifier::no_preanim;
    // Nothing for no sound.
    std::optional<std::string> sound;
    std::chrono::milliseconds soundDelay{0};
    aolib::ShoutModifier shout = aolib::ShoutModifier::none;
    // The place in the evidence list.
    std::optional<int> evidence;
    bool isFlipped = false;
    bool hasRealization = false;
    aolib::TextColor textColor = aolib::TextColor::white;
    // Empty to use the character's own.
    std::string showname;
    std::optional<int> partnerId;
    bool isSpeakerInFront = true;
    aolib::Offset offset;
    // Starts the preanimation together with the text.
    bool preanimationDoesNotWait = false;
    bool soundLoops = false;
    bool shakesScreen = false;
    FrameEffects frameEffects;
    bool isAdditive = false;
    aolib::Effect effect;
};

// Nothing for a message that AO2-Client does not show either.
[[nodiscard]] std::optional<ChatMessage> toChatMessage(const aolib::MSToClient &packet, const ServerFeatures &features,
                                                       int characterCount);

[[nodiscard]] std::shared_ptr<const aolib::Outgoing> toPacket(const OutgoingChatMessage &message,
                                                              const ServerFeatures &features);

} // namespace ao::courtroom
