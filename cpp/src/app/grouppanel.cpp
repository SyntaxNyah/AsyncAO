#include "app/grouppanel.h"

#include "ui/condition.h"

#include <algorithm>
#include <array>

namespace ao::app {

using namespace Qt::StringLiterals;
using courtroom::PairLayout;
using ui::flag;
namespace feature = courtroom::feature;

GroupPanel::GroupPanel(ui::Screen &screen, Courtroom &courtroom, QObject *page)
    : QObject(page), m_screen(screen), m_courtroom(courtroom)
{
    handleInput();
    m_countdown.setInterval(std::chrono::seconds(1));
    connect(&m_countdown, &QTimer::timeout, this, &GroupPanel::followInvitation);
    connect(&m_courtroom.room(), &Room::pairGroupChanged, this, &GroupPanel::changed);
    connect(&m_courtroom.room(), &Room::pairInvitationChanged, this, &GroupPanel::followInvitation);
    // For the names.
    connect(&m_courtroom.room(), &Room::playersChanged, this, &GroupPanel::changed);
    followInvitation();
}

GroupPanel::~GroupPanel() = default;

void GroupPanel::handleInput()
{
    // About the player themselves.
    for (const auto &[action, command] :
         {std::pair(u"pair.accept"_s, u"/accept"_s), std::pair(u"pair.decline"_s, u"/deny"_s),
          std::pair(u"pair.leave"_s, u"/leavegroup"_s)}) {
        m_handlers.onAction(action, [this, command](const QString &) { m_courtroom.command(command); });
    }
    // About another one, by their number.
    for (const auto &[action, command] :
         {std::pair(u"pair.invite"_s, u"/grouppair %1"_s), std::pair(u"pair.remove"_s, u"/pairremove %1"_s),
          std::pair(u"pair.focus"_s, u"/pairfocus %1"_s), std::pair(u"pair.up"_s, u"/pairorder %1 up"_s),
          std::pair(u"pair.down"_s, u"/pairorder %1 down"_s)}) {
        m_handlers.onAction(action, [this, command](const QString &player) {
            bool isNumber = false;
            if (const int number = player.toInt(&isNumber); isNumber) {
                m_courtroom.command(command.arg(number));
            }
        });
    }
    m_handlers.onAction(u"pair.layout"_s, [this](const QString &name) {
        m_courtroom.command(u"/pairlayout %1"_s.arg(courtroom::nameOf(courtroom::pairLayoutNamed(name))));
    });
}

void GroupPanel::followInvitation()
{
    if (!m_courtroom.room().pairInvitation()) {
        m_countdown.stop();
    } else if (!m_countdown.isActive()) {
        m_countdown.start();
    }
    Q_EMIT changed();
}

QString GroupPanel::nameOf(int player) const
{
    const QList<courtroom::Player> &players = m_courtroom.room().players();
    const auto known = std::ranges::find(players, player, &courtroom::Player::id);
    if (known != players.end()) {
        for (const QString &name : {known->showname, known->character, known->oocName}) {
            if (!name.trimmed().isEmpty()) {
                return name;
            }
        }
    }
    return tr("Player %1").arg(player);
}

void GroupPanel::addTo(ui::Model &model) const
{
    const Room &room = m_courtroom.room();
    const courtroom::ServerFeatures &features = room.features();
    const courtroom::PairGroup &group = room.pairGroup();
    const bool isInGroup = !group.members.isEmpty();
    model.texts.insert({{u"group.can"_s, flag(features.has(feature::pairGroups))},
                        {u"group.can.follow"_s, flag(features.has(feature::pairFollow))},
                        {u"group.can.commentary"_s, flag(features.has(feature::pairCommentary))},
                        {u"group.can.wide"_s, flag(features.has(feature::pairWide))},
                        {u"group.any"_s, flag(isInGroup)},
                        {u"group.admin"_s, flag(isInGroup && group.admin == room.number())}});
    if (isInGroup) {
        model.texts.insert(u"group."_s + courtroom::nameOf(group.layout), flag(true));
    }
    QList<ui::Model::Entry> members;
    for (qsizetype i = 0; i < group.members.size(); ++i) {
        const auto &member = group.members.at(i);
        members.append({{u"id"_s, QString::number(member.number)},
                        {u"name"_s, nameOf(member.number)},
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
                            {u"invitation.members"_s, QString::number(invitation->members)},
                            {u"invitation.commentary"_s, flag(invitation->layout == PairLayout::Commentary)},
                            {u"invitation.seconds"_s, QString::number(room.pairInvitationTime().count())}});
    }
}

} // namespace ao::app

#include "moc_grouppanel.cpp"
