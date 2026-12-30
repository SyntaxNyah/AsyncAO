// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "look/look.h"

#include <QList>
#include <QString>

#include <ao2/packets.h>
#include <chrono>
#include <optional>

namespace ao::courtroom {

// How a pair group is shown.
enum class PairLayout {
    // Everybody at their own offset.
    Together,
    // The same, with the speaker in the middle.
    Follow,
    // One member has the stage, and the others comment from a corner.
    Commentary,
    // Everybody at their own position, side by side.
    Wide,
};

// The name that servers use for the layout.
[[nodiscard]] QString nameOf(PairLayout layout);
// Together for one that is not known.
[[nodiscard]] PairLayout pairLayoutNamed(QStringView name);

// The pair group that the player is in.
struct PairGroup
{
    struct Member
    {
        int number = 0;
        bool isInvited = false;
        // Where they will stand with their next message.
        ao2::Offset offset{};
        bool isFlipped = false;
        bool operator==(const Member &) const = default;
    };

    PairLayout layout = PairLayout::Together;
    // Numbers of players.
    int admin = -1;
    int focus = -1;
    // Empty until the admin names it.
    QString name{}; // NOLINT(readability-redundant-member-init)
    // The nearest first; none without a group.
    QList<Member> members;

    [[nodiscard]] bool has(int player) const { return std::ranges::contains(members, player, &Member::number); }
    // The members without those who have not answered their invitation yet.
    [[nodiscard]] QList<int> joined() const;
    bool operator==(const PairGroup &) const = default;
};

struct PairInvitation
{
    int from = -1;
    QString name;
    PairLayout layout = PairLayout::Together;
    int members = 0;
    // How long it can be answered.
    std::chrono::seconds time{0};
    // The name of the group, which can be empty.
    QString group{}; // NOLINT(readability-redundant-member-init)
};

// The group in which a message is said.
struct PairScene
{
    // A member who does not speak. Of the speaker the message tells.
    struct Figure
    {
        int number = 0;
        QString folder;
        QString emote;
        QString position;
        ao2::Offset offset;
        bool isFlipped = false;
        look::Look look{}; // NOLINT(readability-redundant-member-init)
    };

    PairLayout layout = PairLayout::Together;
    int focus = -1;
    int speaker = -1;
    // The nearest first.
    QList<Figure> figures;
    // How many of them stand before the speaker.
    qsizetype inFront = 0;

    // Nothing when nobody knows how they look.
    [[nodiscard]] const Figure *figureOf(int player) const;
    [[nodiscard]] bool has(int player) const { return player == speaker || figureOf(player) != nullptr; }
    [[nodiscard]] bool isComment() const { return layout == PairLayout::Commentary && speaker != focus; }
};

[[nodiscard]] PairGroup readPairGroup(const ao2::PGToClient &packet);
// Nothing for one that is over.
[[nodiscard]] std::optional<PairInvitation> readPairInvitation(const ao2::PGI &packet);
[[nodiscard]] PairScene readPairScene(const ao2::PGS &packet);

} // namespace ao::courtroom
