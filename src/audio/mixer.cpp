// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "audio/mixer.h"

#include <algorithm>
#include <cmath>
#include <cstdlib>
#include <utility>

namespace ao::audio {
namespace {

using std::chrono::milliseconds;

constexpr std::size_t mostCommands = 1024;
// Sounds of a group that play or are planned; more are left out.
constexpr std::size_t mostVoices = 256;
// Longer requests of the output are answered in parts.
constexpr std::size_t blockFrames = 1024;

constexpr qint64 framesIn(milliseconds time)
{
    return time.count() * mixRate / std::chrono::milliseconds::period::den;
}

// Cutting a sound at once clicks.
constexpr qint64 cutFrames = framesIn(milliseconds{5});
constexpr qint64 volumeFrames = framesIn(milliseconds{10});
constexpr milliseconds shortestFade{10};
// A song starts, or goes on after it ran out, with this much decoded.
constexpr std::size_t enoughFrames = framesIn(milliseconds{250});

// The output asks for frames early or late, so a single block says little about the time. The mixer's clock follows
// them by a part of the difference, and jumps when it is so large that the output must have stopped.
constexpr int clockPart = 64;
constexpr milliseconds clockJump{100};
// An output fills its whole buffer at first, and asks in even steps only after that.
constexpr int clockStart = 8;

constexpr Clock::duration durationOf(qint64 frames)
{
    return std::chrono::duration_cast<Clock::duration>(std::chrono::duration<qint64, std::ratio<1, mixRate>>(frames));
}

qint64 framesIn(Clock::duration time)
{
    return std::llround(std::chrono::duration<double>(time).count() * mixRate);
}

} // namespace

void Mixer::Fade::moveTo(float volume, qint64 frames)
{
    target = volume;
    step = frames > 0 ? std::abs(target - value) / static_cast<float>(frames) : 0;
    if (step == 0) {
        value = target;
    }
}

float Mixer::Fade::next()
{
    if (value < target) {
        value = std::min(value + step, target);
    } else if (value > target) {
        value = std::max(value - step, target);
    }
    return value;
}

Mixer::Mixer() : m_commands(mostCommands), m_block(blockFrames), m_part(blockFrames)
{
    for (VoiceGroup &group : m_groups) {
        group.voices.reserve(mostVoices);
    }
}

bool Mixer::send(Command command)
{
    collect();
    if (const auto *sound = std::get_if<PlaySound>(&command)) {
        m_sounds.push_back(sound->sound);
    } else if (const auto *song = std::get_if<PlaySong>(&command)) {
        m_feeds.push_back(song->feed);
    }
    return m_commands.push(command);
}

void Mixer::collect()
{
    const auto isUnused = [](const auto &pointer) { return pointer.use_count() == 1; };
    std::erase_if(m_sounds, isUnused);
    std::erase_if(m_feeds, isUnused);
}

void Mixer::setVolume(Group group, float volume)
{
    m_groups.at(static_cast<std::size_t>(group)).volume = volume;
}

void Mixer::setMusicVolume(std::size_t channel, float volume)
{
    m_music.at(channel).volume = volume;
}

void Mixer::mix(std::span<float> output, Clock::time_point now)
{
    updateClock(now);
    Command command;
    while (m_commands.pop(command)) {
        execute(command);
    }
    if (const float wanted = m_isPaused ? 0.F : 1.F; m_running.target != wanted) {
        m_running.moveTo(wanted, volumeFrames);
    }
    while (!output.empty()) {
        if (m_running.value == 0 && m_running.target == 0) {
            std::ranges::fill(output, 0.F);
            return;
        }
        const std::size_t frames = std::min(output.size() / 2, blockFrames);
        if (frames == 0) {
            std::ranges::fill(output, 0.F);
            return;
        }
        const std::span block = std::span(m_block).first(frames);
        std::ranges::fill(block, Frame());
        for (std::size_t i = 0; i < groupCount; ++i) {
            mixVoices(m_groups.at(i), voices.at(i), block);
        }
        for (ChannelSongs &music : m_music) {
            mixMusic(music, block);
        }
        for (std::size_t i = 0; i < frames; ++i) {
            const float volume = m_running.next();
            output[2 * i] = std::clamp(block[i].left * volume, -1.F, 1.F);
            output[2 * i + 1] = std::clamp(block[i].right * volume, -1.F, 1.F);
        }
        m_mixed += static_cast<qint64>(frames);
        output = output.subspan(2 * frames);
    }
}

void Mixer::updateClock(Clock::time_point now)
{
    if (m_isClockNew.exchange(false)) {
        m_clockBlocks = 0;
    }
    const Clock::time_point origin = now - durationOf(m_mixed);
    if (!m_origin || m_clockBlocks < clockStart || std::chrono::abs(origin - *m_origin) > clockJump) {
        m_origin = origin;
        m_clockBlocks = std::min(m_clockBlocks + 1, clockStart);
    } else {
        *m_origin += (origin - *m_origin) / clockPart;
    }
}

void Mixer::execute(Command &command)
{
    if (auto *sound = std::get_if<PlaySound>(&command)) {
        add(*sound);
    } else if (auto *song = std::get_if<PlaySong>(&command)) {
        add(*song);
    } else if (const auto *stop = std::get_if<StopSounds>(&command)) {
        std::vector<Voice> &groupVoices = m_groups.at(static_cast<std::size_t>(stop->group)).voices;
        std::erase_if(groupVoices, [stop](const Voice &voice) {
            return !voice.hasStarted && (voice.isLooping || !stop->isOnlyLooping);
        });
        for (Voice &voice : groupVoices) {
            if (voice.isLooping || !stop->isOnlyLooping) {
                voice.cut = std::min(voice.cut.value_or(m_mixed), m_mixed);
            }
        }
    } else if (const auto *stopSong = std::get_if<StopSong>(&command)) {
        for (ActiveSong &channelSong : m_music.at(stopSong->channel).songs) {
            if (channelSong.state == ActiveSong::State::Waiting) {
                channelSong = {};
            } else if (channelSong.state == ActiveSong::State::Playing && !stopSong->isOnlyWaiting) {
                fadeOut(channelSong, stopSong->fadeOut);
            }
        }
    }
}

void Mixer::add(PlaySound &sound)
{
    std::vector<Voice> &groupVoices = m_groups.at(static_cast<std::size_t>(sound.group)).voices;
    if (groupVoices.size() == mostVoices || !m_origin || !sound.sound || sound.sound->empty()) {
        return;
    }
    const qint64 start = framesIn(sound.at - *m_origin);
    groupVoices.push_back({.sound = std::move(sound.sound),
                           .start = std::max(start, m_mixed),
                           .cut = std::nullopt,
                           .isLooping = sound.isLooping});
}

void Mixer::begin(VoiceGroup &group, Voice &voice, std::size_t maximumVoices)
{
    voice.hasStarted = true;
    Voice *oldest = nullptr;
    std::size_t count = 0;
    for (Voice &other : group.voices) {
        const qint64 length = std::ssize(*other.sound);
        if (!other.hasStarted || other.cut || (!other.isLooping && other.start + length <= voice.start)) {
            continue;
        }
        ++count;
        if (&other != &voice && (oldest == nullptr || other.start < oldest->start)) {
            oldest = &other;
        }
    }
    if (count > maximumVoices && oldest != nullptr) {
        oldest->cut = voice.start;
    }
}

void Mixer::addTo(std::span<Frame> block, std::span<const Frame> part, Fade &fade)
{
    for (std::size_t i = 0; i < block.size(); ++i) {
        const float volume = fade.next();
        block[i].left += part[i].left * volume;
        block[i].right += part[i].right * volume;
    }
}

void Mixer::mixVoices(VoiceGroup &group, std::size_t most, std::span<Frame> block) const
{
    const qint64 end = m_mixed + std::ssize(block);
    // The earliest first, as each one can end an older one.
    while (true) {
        Voice *next = nullptr;
        for (Voice &voice : group.voices) {
            if (!voice.hasStarted && voice.start < end && (next == nullptr || voice.start < next->start)) {
                next = &voice;
            }
        }
        if (next == nullptr) {
            break;
        }
        begin(group, *next, most);
    }

    group.fade.moveTo(group.volume, volumeFrames);
    if (group.voices.empty()) {
        group.fade.value = group.fade.target;
        return;
    }
    std::array<Frame, blockFrames> sum{};
    const std::span part = std::span(sum).first(block.size());
    for (const Voice &voice : group.voices) {
        mixVoice(voice, part);
    }
    addTo(block, part, group.fade);
    std::erase_if(group.voices, [end](const Voice &voice) {
        const bool isPlayed = !voice.isLooping && voice.start + std::ssize(*voice.sound) <= end;
        return isPlayed || (voice.cut && *voice.cut + cutFrames <= end);
    });
}

void Mixer::mixVoice(const Voice &voice, std::span<Frame> block) const
{
    const Frames &sound = *voice.sound;
    const qint64 length = std::ssize(sound);
    qint64 end = m_mixed + std::ssize(block);
    if (!voice.isLooping) {
        end = std::min(end, voice.start + length);
    }
    if (voice.cut) {
        end = std::min(end, *voice.cut + cutFrames);
    }
    for (qint64 frame = std::max(m_mixed, voice.start); frame < end; ++frame) {
        float volume = 1;
        if (voice.cut && frame >= *voice.cut) {
            volume = static_cast<float>(*voice.cut + cutFrames - frame) / static_cast<float>(cutFrames);
        }
        const Frame &source = sound[static_cast<std::size_t>((frame - voice.start) % length)];
        Frame &mixed = block[static_cast<std::size_t>(frame - m_mixed)];
        mixed.left += source.left * volume;
        mixed.right += source.right * volume;
    }
}

Mixer::ActiveSong *Mixer::find(ChannelSongs &music, ActiveSong::State state)
{
    const auto song = std::ranges::find(music.songs, state, &ActiveSong::state);
    return song == music.songs.end() ? nullptr : &*song;
}

void Mixer::fadeOut(ActiveSong &song, milliseconds fade)
{
    song.state = ActiveSong::State::Leaving;
    song.fade.moveTo(0, framesIn(std::max(fade, shortestFade)));
}

void Mixer::add(PlaySong &song)
{
    ChannelSongs &music = m_music.at(song.channel);
    ActiveSong *slot = find(music, ActiveSong::State::Waiting);
    if (slot == nullptr) {
        slot = find(music, ActiveSong::State::None);
    }
    if (slot == nullptr) {
        // All others fade out; the quietest will be missed least.
        for (ActiveSong &leaving : music.songs) {
            if (leaving.state == ActiveSong::State::Leaving
                && (slot == nullptr || leaving.fade.value < slot->fade.value)) {
                slot = &leaving;
            }
        }
    }
    if (slot == nullptr) {
        return;
    }
    *slot = {.state = ActiveSong::State::Waiting,
             .feed = std::move(song.feed),
             .fade = {},
             .fadeIn = song.fadeIn,
             .fadeLastOut = song.fadeOut,
             .inStepFrom = song.inStepFrom};
}

void Mixer::startWaiting(ChannelSongs &music, std::size_t frames)
{
    ActiveSong *song = find(music, ActiveSong::State::Waiting);
    if (song == nullptr) {
        return;
    }
    ActiveSong *last = find(music, ActiveSong::State::Playing);
    SongFeed &feed = *song->feed;
    if (song->inStepFrom && last != nullptr) {
        const qint64 behind = last->feed->taken - *song->inStepFrom;
        const std::size_t skipped = feed.frames.skip(static_cast<std::size_t>(std::max<qint64>(0, behind)));
        *song->inStepFrom += static_cast<qint64>(skipped);
        feed.taken += static_cast<qint64>(skipped);
        if (std::cmp_greater(behind, skipped) && !feed.isComplete) {
            return;
        }
    }
    // isComplete is read first: nothing comes after it was set.
    if (!feed.isComplete && feed.frames.readable() < std::max(enoughFrames, frames)) {
        return;
    }
    if (last != nullptr) {
        fadeOut(*last, song->fadeLastOut);
    }
    song->state = ActiveSong::State::Playing;
    song->fade = {.value = song->fadeIn.count() > 0 ? 0.F : 1.F};
    song->fade.moveTo(1, framesIn(song->fadeIn));
    feed.hasStarted = true;
}

void Mixer::mixMusic(ChannelSongs &music, std::span<Frame> block)
{
    startWaiting(music, block.size());
    music.fade.moveTo(music.volume, volumeFrames);
    std::array<Frame, blockFrames> sum{};
    const std::span part = std::span(sum).first(block.size());
    for (ActiveSong &song : music.songs) {
        if (song.state == ActiveSong::State::Playing || song.state == ActiveSong::State::Leaving) {
            mixSong(song, part);
        }
    }
    addTo(block, part, music.fade);
}

void Mixer::mixSong(ActiveSong &song, std::span<Frame> block)
{
    SongFeed &feed = *song.feed;
    const bool isComplete = feed.isComplete;
    if (song.isStarved && !isComplete && feed.frames.readable() < enoughFrames) {
        if (song.state == ActiveSong::State::Leaving) {
            song = {};
        }
        return;
    }
    const std::span frames = std::span(m_part).first(block.size());
    const std::size_t count = feed.frames.read(frames);
    feed.taken += static_cast<qint64>(count);
    song.isStarved = count < block.size();
    for (std::size_t i = 0; i < count; ++i) {
        float volume = song.fade.next();
        if (song.state == ActiveSong::State::Leaving) {
            // Loudness is not heard in even steps; this sounds like an even fade.
            volume *= volume;
        }
        block[i].left += frames[i].left * volume;
        block[i].right += frames[i].right * volume;
    }
    const bool isOver = isComplete && count < block.size();
    if (isOver || (song.state == ActiveSong::State::Leaving && song.fade.value == 0)) {
        song = {};
    }
}

} // namespace ao::audio
