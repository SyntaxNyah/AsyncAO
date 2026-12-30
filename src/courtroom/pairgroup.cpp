// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "courtroom/pairgroup.h"

#include <QJsonDocument>
#include <QJsonObject>

#include <algorithm>
#include <array>
#include <utility>

namespace ao::courtroom {

using namespace Qt::StringLiterals;

namespace {

constexpr std::array layoutNames{
    std::pair(PairLayout::Together, "together"_L1), std::pair(PairLayout::Follow, "follow"_L1),
    std::pair(PairLayout::Commentary, "commentary"_L1), std::pair(PairLayout::Wide, "wide"_L1)};

// Each of them has pictures to look for.
constexpr qsizetype mostMembers = 16;

QJsonObject memberOf(const QString &text)
{
    return QJsonDocument::fromJson(text.toUtf8()).object();
}

int percentOf(const QJsonObject &member, QLatin1StringView axis)
{
    constexpr int farthest = 1000;
    return std::clamp(member.value(axis).toInt(), -farthest, farthest);
}

} // namespace

QString nameOf(PairLayout layout)
{
    const auto *const found = std::ranges::find(layoutNames, layout, &std::pair<PairLayout, QLatin1StringView>::first);
    return found != layoutNames.end() ? QString(found->second) : QString();
}

PairLayout pairLayoutNamed(QStringView name)
{
    const auto *const found
        = std::ranges::find_if(layoutNames, [name](const auto &layoutName) { return layoutName.second == name; });
    return found != layoutNames.end() ? found->first : PairLayout::Together;
}

const PairScene::Figure *PairScene::figureOf(int player) const
{
    const auto figure = std::ranges::find(figures, player, &Figure::number);
    return figure == figures.end() ? nullptr : &*figure;
}

PairGroup readPairGroup(const ao2::PGToClient &packet)
{
    PairGroup group{.layout = pairLayoutNamed(packet.layout),
                    .admin = packet.admin,
                    .focus = packet.focus,
                    .name = packet.name,
                    .members = {}};
    for (const QString &text : packet.members.first(std::min(packet.members.size(), mostMembers))) {
        const QJsonObject member = memberOf(text);
        if (const int number = member.value("uid"_L1).toInt(-1); number >= 0) {
            group.members.append({.number = number,
                                  .isInvited = member.value("pending"_L1).toBool(),
                                  .offset = {.x = percentOf(member, "x"_L1), .y = percentOf(member, "y"_L1)},
                                  .isFlipped = member.value("flip"_L1).toBool()});
        }
    }
    return group;
}

std::optional<PairInvitation> readPairInvitation(const ao2::PGI &packet)
{
    constexpr int longest = 3600;
    if (packet.seconds <= 0) {
        return std::nullopt;
    }
    return PairInvitation{.from = packet.uid,
                          .name = packet.name,
                          .layout = pairLayoutNamed(packet.layout),
                          .members = packet.members,
                          .time = std::chrono::seconds(std::min(packet.seconds, longest)),
                          .group = packet.group};
}

PairScene readPairScene(const ao2::PGS &packet)
{
    PairScene scene{.layout = pairLayoutNamed(packet.layout),
                    .focus = packet.focus,
                    .speaker = packet.speaker,
                    .figures = {},
                    .inFront = 0};
    for (const QString &text : packet.members.first(std::min(packet.members.size(), mostMembers))) {
        const QJsonObject member = memberOf(text);
        const int number = member.value("uid"_L1).toInt(-1);
        if (number == packet.speaker) {
            scene.inFront = scene.figures.size();
            continue;
        }
        const PairScene::Figure figure{.number = number,
                                       .folder = member.value("name"_L1).toString(),
                                       .emote = member.value("emote"_L1).toString(),
                                       .position = member.value("pos"_L1).toString(),
                                       .offset = {.x = percentOf(member, "x"_L1), .y = percentOf(member, "y"_L1)},
                                       .isFlipped = member.value("flip"_L1).toBool(),
                                       .look = look::readLook(member.value("look"_L1).toString())};
        if (number >= 0 && !figure.folder.isEmpty() && !figure.emote.isEmpty()) {
            scene.figures.append(figure);
        }
    }
    return scene;
}

QList<int> PairGroup::joined() const
{
    QList<int> numbers;
    for (const Member &member : members) {
        if (!member.isInvited) {
            numbers.append(member.number);
        }
    }
    return numbers;
}

} // namespace ao::courtroom
