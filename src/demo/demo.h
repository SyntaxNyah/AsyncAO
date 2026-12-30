// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "courtroom/chatmessage.h"
#include "courtroom/serverstate.h"

#include <QList>
#include <QString>
#include <QStringList>

#include <ao2/packets.h>
#include <array>
#include <chrono>
#include <memory>
#include <optional>
#include <variant>

// A visit to a server that was recorded, as things that happen at certain times.
namespace ao::demo {

using Message = std::shared_ptr<const courtroom::ChatMessage>;
using Evidence = QList<ao2::LEEvidenceItem>;

struct Health
{
    ao2::PenaltyBar bar = ao2::PenaltyBar::defense;
    int value = 0;
};

struct Announcement
{
    ao2::RTAnimation animation = ao2::RTAnimation::custom;
    // Only of those a server has for itself.
    QString name;
};

struct Testimony
{
    bool isRecorded = false;
};

struct OocMessage
{
    QString name;
    QString text;
    bool isFromServer = false;
};

struct Event
{
    // Since the beginning.
    std::chrono::milliseconds time{0};
    // The place in the script of what it comes from.
    qsizetype record = 0;
    std::variant<Message, courtroom::AreaBackground, courtroom::Song, Health, Evidence, ao2::TI, Announcement,
                 Testimony, OocMessage>
        what;
};

struct Demo
{
    // Where its pictures and sounds are; empty when the file does not say it.
    QString assets;
    QStringList characters;
    // The earliest first.
    QList<Event> events;
    // Until the last message has been read.
    std::chrono::milliseconds length{0};
};

// How long a message takes at most, going by its text. Its pictures can make it shorter or longer.
[[nodiscard]] std::chrono::milliseconds lengthOf(const courtroom::ChatMessage &message);

// Everything that is true at some moment of a demo.
struct Moment
{
    // Of the events, the first one that is still to come.
    qsizetype next = 0;
    // The event with the last message; nothing while nobody is on the stage.
    std::optional<qsizetype> message;
    courtroom::AreaBackground background;
    // The events with the last songs of the channels.
    std::array<std::optional<qsizetype>, 2> songs;
    std::array<std::optional<int>, 2> health;
    Evidence evidence;
    bool recordsTestimony = false;
    // They count the time of the demo from the epoch of their clock.
    courtroom::ServerClocks clocks;
};

// Lets the next event happen.
void advance(Moment &moment, const Demo &demo);
// After everything up to and at this time.
[[nodiscard]] Moment momentAt(const Demo &demo, std::chrono::milliseconds time);
// Right after an event, even if others have the same time.
[[nodiscard]] Moment momentAfter(const Demo &demo, qsizetype event);

} // namespace ao::demo
