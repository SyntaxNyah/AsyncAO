// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "audio/frame.h"
#include "audio/ring.h"
#include "audio/songfeed.h"

#include <array>
#include <atomic>
#include <chrono>
#include <cstddef>
#include <memory>
#include <optional>
#include <span>
#include <variant>
#include <vector>

namespace ao::audio {

using Clock = std::chrono::steady_clock;

// Short sounds that are limited, turned down and stopped together.
enum class Group : quint8 { Blips, Shouts, Effects, Alerts, CommentBlips };
inline constexpr std::size_t groupCount = 5;

// How many sounds of a group are heard at once; one more ends the oldest. AO2-Client has five blips (aoblipplayer.h)
// and five other sounds (aosfxplayer.h).
inline constexpr std::array<std::size_t, groupCount> voices{5, 2, 14, 2, 5};

// The music, and what is heard under it, as in AO2-Client (aomusicplayer.h).
inline constexpr std::size_t musicChannels = 2;

struct PlaySound
{
    Group group = Group::Effects;
    SoundPointer sound;
    // A time that has passed is now.
    Clock::time_point at;
    bool isLooping = false;
};

struct StopSounds
{
    Group group = Group::Effects;
    // The others play to their end.
    bool isOnlyLooping = false;
};

// Starts once enough of it is decoded; until then the last song goes on.
struct PlaySong
{
    std::size_t channel = 0;
    std::shared_ptr<SongFeed> feed;
    std::chrono::milliseconds fadeIn{0};
    // Of the last song.
    std::chrono::milliseconds fadeOut{0};
    // When the last song had this many frames taken, it was where the new one begins. What it plays until the new one
    // is heard is left out of the new one.
    std::optional<qint64> inStepFrom = std::nullopt;
};

struct StopSong
{
    std::size_t channel = 0;
    std::chrono::milliseconds fadeOut{0};
    // Only one that did not start yet.
    bool isOnlyWaiting = false;
};

using Command = std::variant<std::monostate, PlaySound, StopSounds, PlaySong, StopSong>;

// Adds everything that plays. mix() runs on the thread of the audio output, which must never wait: it takes no lock,
// allocates nothing and frees nothing.
class Mixer
{
public:
    Mixer();

    // The two below are for one thread, the one that plays things.
    // Returns false when too much was asked for at once.
    [[nodiscard]] bool send(Command command);
    // Frees what is no longer played.
    void collect();

    void setVolume(Group group, float volume);
    void setMusicVolume(std::size_t channel, float volume);

    // From every thread: everything stands still, and what is planned waits with it.
    void setPaused(bool isPaused) { m_isPaused = isPaused; }

    // From every thread: another output takes over, whose clock has nothing to do with the last one's.
    void restartClock() { m_isClockNew = true; }

    // Fills the output with what comes next. `now` is when it was asked for.
    void mix(std::span<float> output, Clock::time_point now);

private:
    // A volume on its way to another one, so that a change makes no click.
    struct Fade
    {
        float value = 1;
        float target = 1;
        float step = 0;

        void moveTo(float volume, qint64 frames);
        float next();
    };

    struct Voice
    {
        SoundPointer sound;
        // start and cut count the mixer's frames.
        qint64 start = 0;
        std::optional<qint64> cut;
        bool isLooping = false;
        bool hasStarted = false;
    };

    struct VoiceGroup
    {
        std::atomic<float> volume = 1;
        Fade fade;
        std::vector<Voice> voices;
    };

    struct ActiveSong
    {
        enum class State { None, Waiting, Playing, Leaving } state = State::None;
        std::shared_ptr<SongFeed> feed;
        Fade fade;
        std::chrono::milliseconds fadeIn{0};
        std::chrono::milliseconds fadeLastOut{0};
        std::optional<qint64> inStepFrom;
        // It ran out of frames, and waits until there are enough again.
        bool isStarved = false;
    };

    struct ChannelSongs
    {
        // One that plays, one that waits, and some that fade out.
        static constexpr std::size_t mostSongs = 5;

        std::atomic<float> volume = 1;
        Fade fade;
        std::array<ActiveSong, mostSongs> songs;
    };

    void execute(Command &command);
    void add(PlaySound &sound);
    void add(PlaySong &song);
    // Each frame of the part as loud as the volume is by then.
    static void addTo(std::span<Frame> block, std::span<const Frame> part, Fade &fade);
    void mixVoices(VoiceGroup &group, std::size_t most, std::span<Frame> block) const;
    static void begin(VoiceGroup &group, Voice &voice, std::size_t maximumVoices);
    void mixVoice(const Voice &voice, std::span<Frame> block) const;
    void mixMusic(ChannelSongs &music, std::span<Frame> block);
    static void startWaiting(ChannelSongs &music, std::size_t frames);
    void mixSong(ActiveSong &song, std::span<Frame> block);
    static ActiveSong *find(ChannelSongs &music, ActiveSong::State state);
    static void fadeOut(ActiveSong &song, std::chrono::milliseconds fade);
    void updateClock(Clock::time_point now);

    Ring<Command> m_commands;
    std::array<VoiceGroup, groupCount> m_groups;
    std::atomic<bool> m_isPaused = false;
    // Down to nothing when it pauses, so that this makes no click.
    Fade m_running;
    std::array<ChannelSongs, musicChannels> m_music;

    // How many frames were mixed, and when the first one was, going by all blocks so far.
    qint64 m_mixed = 0;
    std::optional<Clock::time_point> m_origin;
    std::atomic<bool> m_isClockNew = true;
    int m_clockBlocks = 0;
    // For one group or song at a time.
    Frames m_block;
    Frames m_part;

    // One more owner of everything that was sent, so that it is never the mixing thread that frees it.
    std::vector<SoundPointer> m_sounds;
    std::vector<std::shared_ptr<SongFeed>> m_feeds;
};

} // namespace ao::audio
