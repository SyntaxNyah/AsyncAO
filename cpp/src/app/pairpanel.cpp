#include "app/pairpanel.h"

#include "ui/condition.h"
#include "values/search.h"

#include <algorithm>

namespace ao::app {

using namespace Qt::StringLiterals;
using ui::flag;
namespace feature = courtroom::feature;

PairPanel::PairPanel(ui::Screen &screen, Courtroom &courtroom, QObject *page)
    : QObject(page), m_screen(screen), m_courtroom(courtroom)
{
    handleInput();
    const auto follow = [this] {
        if (updateList()) {
            Q_EMIT changed();
        }
    };
    connect(&m_courtroom.room(), &Room::changed, this, follow);
    connect(&m_courtroom.room(), &Room::playersChanged, this, follow);
    connect(&m_courtroom.room(), &Room::pairGroupChanged, this, follow);
    // The page shows itself for this one, so it only has to be connected before the page is.
    connect(&m_courtroom, &Courtroom::changed, this, &PairPanel::updateList);
    updateList();
}

PairPanel::~PairPanel() = default;

void PairPanel::handleInput()
{
    m_handlers.onAction(u"pairing.choose"_s, [this](const QString &id) {
        bool isNumber = false;
        const int number = id.toInt(&isNumber);
        if (isNumber && pairsPlayers()) {
            invite(number);
        } else if (isNumber) {
            m_courtroom.choosePartner(number);
        }
    });
    m_handlers.onAction(u"pairing.stop"_s, [this](const QString &) {
        if (const std::optional<int> partner = m_courtroom.pairing().partner) {
            m_courtroom.choosePartner(*partner);
        }
    });
    m_handlers.onAction(u"pairing.order"_s,
                        [this](const QString &order) { m_courtroom.setSpeakerInFront(order != u"behind"); });
    m_handlers.onAction(u"pairing.center"_s, [this](const QString &) { m_courtroom.center(); });
    m_handlers.onAction(u"pairing.lock"_s, [this](const QString &axis) {
        const Pairing &pairing = m_courtroom.pairing();
        if (axis == u"x") {
            m_courtroom.setLocked(!pairing.isXLocked, pairing.isYLocked);
        } else if (axis == u"y") {
            m_courtroom.setLocked(pairing.isXLocked, !pairing.isYLocked);
        }
    });
    handleSearch(m_handlers, m_screen,
                 {.value = u"pairing.search"_s, .clear = u"pairing.clear"_s, .id = u"pairing-search"_s},
                 [this](const QString &text) {
                     m_search = text;
                     updateList();
                     Q_EMIT changed();
                 });
    m_handlers.onValue(u"pairing.x"_s, [this](const QString &value) {
        m_courtroom.setOffset({.x = value.toInt(), .y = m_courtroom.pairing().offset.y});
    });
    // The player counts upwards, the server downwards.
    m_handlers.onValue(u"pairing.y"_s, [this](const QString &value) {
        m_courtroom.setOffset({.x = m_courtroom.pairing().offset.x, .y = -value.toInt()});
    });
    m_handlers.onValue(u"pairing.flipped"_s, [this](const QString &isOn) { m_courtroom.setFlipped(ui::isTrue(isOn)); });
}

void PairPanel::sortCharacters()
{
    const courtroom::AssetAddresses &assets = m_courtroom.room().assets();
    m_sorted.clear();
    m_sorted.reserve(m_characters.size());
    for (qsizetype number = 0; number < m_characters.size(); ++number) {
        const QString &name = m_characters.at(number);
        m_sorted.append({{u"id"_s, QString::number(number)},
                         {u"name"_s, name},
                         {u"initials"_s, name.left(2)},
                         {u"icon"_s, assets.characterIcon(name).toString()}});
    }
    std::ranges::stable_sort(m_sorted, [](const ui::Model::Entry &one, const ui::Model::Entry &other) {
        return one.value(u"name"_s).compare(other.value(u"name"_s), Qt::CaseInsensitive) < 0;
    });
}

bool PairPanel::pairsPlayers() const
{
    return m_courtroom.room().features().has(feature::pairGroups);
}

// On whoever has invited the player it is the answer.
void PairPanel::invite(int player)
{
    const auto &invitation = m_courtroom.room().pairInvitation();
    const bool isAnswer = invitation && invitation->from == player;
    m_courtroom.command(isAnswer ? u"/accept"_s : u"/grouppair %1"_s.arg(player));
}

bool PairPanel::updateList()
{
    return pairsPlayers() ? updatePlayers() : updateCharacters();
}

bool PairPanel::updatePlayers()
{
    const Room &room = m_courtroom.room();
    const auto &members = room.pairGroup().members;
    const values::Search search(m_search);
    QList<ui::Model::Entry> shown;
    for (const courtroom::Player &player : room.playersHere()) {
        const QString name = courtroom::nameOf(player);
        const QStringList known{QString::number(player.id), name, player.character, player.oocName};
        const bool isMember = std::ranges::contains(members, player.id, &courtroom::PairGroup::Member::number);
        if (player.id == room.number() || isMember || !search.finds(known.join(u' '))) {
            continue;
        }
        const QString icon
            = player.character.isEmpty() ? QString() : room.assets().characterIcon(player.character).toString();
        shown.append({{u"id"_s, QString::number(player.id)},
                      {u"name"_s, name.isEmpty() ? tr("Player %1").arg(player.id) : name},
                      {u"initials"_s, (player.character.isEmpty() ? name : player.character).left(2)},
                      {u"icon"_s, icon}});
    }
    if (shown == m_shown) {
        return false;
    }
    m_shown = shown;
    return true;
}

bool PairPanel::updateCharacters()
{
    const Room &room = m_courtroom.room();
    const View view{.partner = m_courtroom.pairing().partner, .own = room.character(), .search = m_search};
    const bool isNewList = room.characters() != m_characters || room.assets().base() != m_assetBase;
    if (!isNewList && view == m_view) {
        return false;
    }
    m_view = view;
    if (isNewList) {
        m_characters = room.characters();
        m_assetBase = room.assets().base();
        sortCharacters();
    }

    const values::Search search(m_search);
    m_shown = m_sorted;
    if (!search.isEmpty()) {
        m_shown.removeIf([&search](const ui::Model::Entry &entry) { return !search.finds(entry.value(u"name"_s)); });
        std::ranges::stable_partition(
            m_shown, [&search](const ui::Model::Entry &entry) { return search.isStartOf(entry.value(u"name"_s)); });
    }
    const QString partner = view.partner ? QString::number(*view.partner) : QString();
    const QString own = view.own ? QString::number(*view.own) : QString();
    for (ui::Model::Entry &entry : m_shown) {
        const QString id = entry.value(u"id"_s);
        if (id == partner) {
            entry.insert(u"on"_s, flag(true));
        }
        if (id == own) {
            entry.insert(u"own"_s, flag(true));
        }
    }
    return true;
}

void PairPanel::addTo(ui::Model &model) const
{
    const Room &room = m_courtroom.room();
    const Pairing &pairing = m_courtroom.pairing();
    const courtroom::ServerFeatures &features = room.features();
    // Partner and offsets travel with the shownames.
    const bool hasPartners = features.has(feature::shownames);
    const bool hasFlip = features.has(feature::flipping);
    const bool canChoose = pairsPlayers() ? room.canInvite() : hasPartners;
    model.texts.insert({{u"pairing.partners"_s, flag(canChoose)},
                        {u"pairing.players"_s, flag(pairsPlayers())},
                        {u"pairing.alone"_s, flag(pairsPlayers() && m_shown.isEmpty() && m_search.isEmpty())},
                        {u"pairing.offsets"_s, flag(hasPartners)},
                        {u"pairing.vertical"_s, flag(hasPartners && features.has(feature::verticalOffsets))},
                        {u"pairing.order"_s, flag(hasPartners && features.has(feature::effects))},
                        {u"pairing.flip"_s, flag(hasFlip)},
                        {u"pairing.place"_s, flag(hasPartners || hasFlip)},
                        {u"pairing.none"_s, flag(!hasPartners && !hasFlip)},
                        {u"pairing.x"_s, QString::number(pairing.offset.x)},
                        {u"pairing.y"_s, QString::number(-pairing.offset.y)},
                        {u"pairing.x.locked"_s, flag(pairing.isXLocked)},
                        {u"pairing.y.locked"_s, flag(pairing.isYLocked)},
                        {u"pairing.front"_s, flag(pairing.isSpeakerInFront)},
                        {u"pairing.behind"_s, flag(!pairing.isSpeakerInFront)},
                        {u"pairing.flipped"_s, flag(pairing.isFlipped)},
                        {u"pairing.partner"_s, pairing.partnerName},
                        {u"pairing.self"_s, flag(pairing.partner && pairing.partner == room.character())},
                        {u"pairing.search"_s, m_search},
                        {u"pairing.empty"_s, flag(m_shown.isEmpty() && !m_search.isEmpty())}});
    model.lists.insert(u"pairing"_s, m_shown);
}

} // namespace ao::app

#include "moc_pairpanel.cpp"
