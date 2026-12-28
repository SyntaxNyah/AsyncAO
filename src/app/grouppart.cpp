// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/grouppart.h"

#include "app/entries.h"
#include "ui/flag.h"

#include <algorithm>
#include <array>

namespace ao::app {

using namespace Qt::StringLiterals;
using courtroom::PairLayout;
using ui::flag;
namespace feature = courtroom::feature;

GroupPart::GroupPart(ui::Screen &screen, Courtroom &courtroom, QObject *page) : CourtroomPart(screen, courtroom, page)
{
    handleInput();
    m_countdown.setInterval(std::chrono::seconds(1));
    connect(&m_countdown, &QTimer::timeout, this, &GroupPart::onInvitationChanged);
    connect(&m_courtroom.room(), &Room::pairGroupChanged, this, &GroupPart::onGroupChanged);
    connect(&m_courtroom.room(), &Room::pairInvitationChanged, this, &GroupPart::onInvitationChanged);
    // For the names.
    connect(&m_courtroom.room(), &Room::playersChanged, this, &GroupPart::changed);
    onInvitationChanged();
}

void GroupPart::handleInput()
{
    // About the player themselves.
    for (const auto &[action, command] :
         {std::pair(u"pair.accept"_s, u"/accept"_s), std::pair(u"pair.decline"_s, u"/deny"_s),
          std::pair(u"pair.leave"_s, u"/leavegroup"_s)}) {
        m_handlers.onAction(action, [this, command](const QString &) { m_courtroom.sendServerCommand(command); });
    }
    // About another one, by their number.
    for (const auto &[action, command] :
         {std::pair(u"pair.remove"_s, u"/pairremove %1"_s), std::pair(u"pair.focus"_s, u"/pairfocus %1"_s),
          std::pair(u"pair.up"_s, u"/pairorder %1 up"_s), std::pair(u"pair.down"_s, u"/pairorder %1 down"_s)}) {
        m_handlers.onNumber(action, {{u"group"_s}},
                            [this, command](int player) { m_courtroom.sendServerCommand(command.arg(player)); });
    }
    m_handlers.onNumber(u"pair.invite"_s, {{u"players"_s}}, [this](int player) { invite(player); });
    m_handlers.onValue(u"pair.name"_s, [this](const QString &name) {
        m_typedName = name;
        Q_EMIT changed();
    });
    m_handlers.onAction(u"pair.rename"_s, [this](const QString &) { sendName(); });
    m_handlers.onAction(u"pair.layout"_s, [this](const QString &name) {
        m_courtroom.sendServerCommand(u"/pairlayout %1"_s.arg(courtroom::nameOf(courtroom::pairLayoutNamed(name))));
    });
}

void GroupPart::sendName()
{
    if (m_typedName) {
        m_courtroom.sendServerCommand(u"/pairname %1"_s.arg(m_typedName->simplified()).trimmed());
    }
}

void GroupPart::invite(int player)
{
    const Room &room = m_courtroom.room();
    if (const auto &invitation = room.pairInvitation(); invitation && invitation->from == player) {
        m_courtroom.sendServerCommand(u"/accept"_s);
        return;
    }
    // The first invitation starts the group, and says its name.
    if (room.pairGroup().members.isEmpty()) {
        sendName();
    }
    m_courtroom.sendServerCommand(u"/grouppair %1"_s.arg(player));
}

void GroupPart::onGroupChanged()
{
    const courtroom::PairGroup &group = m_courtroom.room().pairGroup();
    if (group.members.isEmpty()) {
        Q_EMIT changed();
        return;
    }
    if (group.admin != m_courtroom.room().number() || m_typedName.value_or(QString()).simplified() == group.name) {
        m_typedName.reset();
    }
    Q_EMIT changed();
}

void GroupPart::onInvitationChanged()
{
    if (!m_courtroom.room().pairInvitation()) {
        m_countdown.stop();
    } else if (!m_countdown.isActive()) {
        m_countdown.start();
    }
    Q_EMIT changed();
}

void GroupPart::addTo(ui::Model &model) const
{
    const Room &room = m_courtroom.room();
    const courtroom::ServerFeatures &features = room.features();
    const courtroom::PairGroup &group = room.pairGroup();
    const bool isInGroup = !group.members.isEmpty();
    model.fields.insert(u"pair.name"_s, m_typedName.value_or(group.name));
    model.texts.insert({{u"group.can"_s, flag(features.has(feature::pairGroups))},
                        {u"group.can.follow"_s, flag(features.has(feature::pairFollow))},
                        {u"group.can.commentary"_s, flag(features.has(feature::pairCommentary))},
                        {u"group.can.wide"_s, flag(features.has(feature::pairWide))},
                        {u"group.any"_s, flag(isInGroup)},
                        {u"group.more"_s, flag(group.joined().size() > 2)},
                        {u"group.name"_s, group.name},
                        {u"pair.name.changed"_s, flag(m_typedName && m_typedName->simplified() != group.name)},
                        {u"group.admin"_s, flag(isInGroup && group.admin == room.number())}});
    if (isInGroup) {
        model.texts.insert(u"group."_s + courtroom::nameOf(group.layout), flag(true));
    }
    QList<ui::Model::Entry> members;
    for (qsizetype i = 0; i < group.members.size(); ++i) {
        const auto &member = group.members.at(i);
        members.append({{u"id"_s, QString::number(member.number)},
                        {u"name"_s, shownName(room, member.number)},
                        {u"own"_s, flag(member.number == room.number())},
                        {u"admin"_s, flag(member.number == group.admin)},
                        {u"focus"_s, flag(member.number == group.focus)},
                        {u"invited"_s, flag(member.isInvited)},
                        {u"first"_s, flag(i == 0)},
                        {u"last"_s, flag(i == group.members.size() - 1)}});
    }
    model.lists.insert(u"group"_s, members);
    if (const auto &invitation = room.pairInvitation()) {
        model.texts.insert({{u"invitation"_s, invitation->name},
                            {u"invitation.group"_s, invitation->group},
                            {u"invitation.members"_s, QString::number(invitation->members)},
                            {u"invitation.commentary"_s, flag(invitation->layout == PairLayout::Commentary)},
                            {u"invitation.seconds"_s, QString::number(room.pairInvitationTime().count())}});
    }
}

} // namespace ao::app

#include "moc_grouppart.cpp"
