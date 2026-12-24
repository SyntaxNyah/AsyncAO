#include "app/evidence.h"

#include <utility>

namespace ao::app {

using namespace Qt::StringLiterals;

namespace {

// AO2-Client gives this one to new evidence, and every server has it.
constexpr QLatin1StringView noPicture{"empty.png"};

// Somebody can have changed one part of a piece, but another area has different ones at the same places.
bool isEditOf(const Evidence::Item &item, const Evidence::Item &before)
{
    return item.name == before.name || (!item.description.isEmpty() && item.description == before.description);
}

} // namespace

Evidence::Evidence(Room &room, Inventory &inventory) : m_room(room), m_inventory(inventory)
{
    connect(&m_room, &Room::evidenceChanged, this, &Evidence::follow);
    connect(&m_inventory, &Inventory::changed, this, &Evidence::follow);
}

Evidence::~Evidence() = default;

void Evidence::follow()
{
    if (m_chosen) {
        const QList<Item> &items = list();
        const qsizetype place = *m_chosen;
        if (items.value(place) != m_item || place >= items.size()) {
            if (const qsizetype moved = items.indexOf(m_item); moved >= 0) {
                m_chosen = moved;
            } else if (place < items.size() && isEditOf(items.at(place), m_item)) {
                m_item = items.at(place);
                m_hasNewer = m_draft.has_value();
            } else {
                // What the player has written stays, as a new piece.
                m_chosen.reset();
                m_isPresented = false;
                m_hasNewer = false;
            }
        }
    }
    Q_EMIT changed();
}

void Evidence::choose(qsizetype index)
{
    if (index < 0 || index >= list().size()) {
        return;
    }
    m_isPresented = m_isPresented && m_chosen == index;
    m_isCopied = false;
    m_chosen = index;
    m_item = list().at(index);
    m_draft.reset();
    m_hasNewer = false;
    Q_EMIT changed();
}

void Evidence::close()
{
    m_chosen.reset();
    m_isPresented = false;
    m_isCopied = false;
    m_draft.reset();
    m_hasNewer = false;
    Q_EMIT changed();
}

void Evidence::setPresented(bool isPresented)
{
    const bool presents = isPresented && m_chosen && !m_isOwn;
    if (m_isPresented != presents) {
        m_isPresented = presents;
        Q_EMIT changed();
    }
}

void Evidence::edit()
{
    if (m_chosen) {
        m_draft = m_item;
        m_isCopied = false;
        m_hasNewer = false;
        Q_EMIT changed();
    }
}

void Evidence::begin()
{
    close();
    m_draft = Item{.name = {}, .description = {}, .image = noPicture};
    Q_EMIT changed();
}

void Evidence::write(QString Item::*part, const QString &text)
{
    if (m_draft) {
        (*m_draft).*part = text;
        Q_EMIT changed();
    }
}

void Evidence::cancel()
{
    m_draft.reset();
    m_hasNewer = false;
    Q_EMIT changed();
}

bool Evidence::save()
{
    if (!m_draft || m_draft->name.trimmed().isEmpty()) {
        return false;
    }
    if (m_draft->image.trimmed().isEmpty()) {
        m_draft->image = noPicture;
    }
    const Item item = *std::exchange(m_draft, std::nullopt);
    m_hasNewer = false;
    if (m_chosen) {
        // Known like this from now on, as the server sends it back.
        m_item = item;
        if (m_isOwn) {
            m_inventory.edit(*m_chosen, item);
        } else {
            m_room.editEvidence(*m_chosen, item);
        }
    } else if (m_isOwn) {
        m_inventory.add(item);
    } else {
        m_room.addEvidence(item);
    }
    Q_EMIT changed();
    return true;
}

void Evidence::remove()
{
    if (const auto place = m_chosen) {
        close();
        if (m_isOwn) {
            m_inventory.remove(*place);
        } else {
            m_room.removeEvidence(*place);
        }
    }
}

void Evidence::copy()
{
    if (!m_chosen) {
        return;
    }
    if (m_isOwn) {
        m_room.addEvidence(m_item);
    } else {
        m_inventory.add(m_item);
    }
    m_isCopied = true;
    Q_EMIT changed();
}

void Evidence::setOwn(bool isOwn)
{
    if (m_isOwn != isOwn) {
        m_isOwn = isOwn;
        close();
    }
}

void Evidence::takeNewer()
{
    edit();
}

} // namespace ao::app

#include "moc_evidence.cpp"
