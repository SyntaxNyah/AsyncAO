// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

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

Evidence::Item emptyItem()
{
    return {.name = {}, .description = {}, .image = noPicture};
}

} // namespace

Evidence::Evidence(Room &room, Inventory &inventory) : m_room(room), m_inventory(inventory)
{
    connect(&m_room, &Room::evidenceChanged, this, &Evidence::updateChosen);
    connect(&m_inventory, &Inventory::changed, this, &Evidence::updateChosen);
}

Evidence::~Evidence() = default;

void Evidence::updateChosen()
{
    if (!m_chosen) {
        Q_EMIT changed();
        return;
    }
    const QList<Item> &items = list();
    const qsizetype index = *m_chosen;
    if (index < items.size() && items.at(index) == m_item) {
        Q_EMIT changed();
        return;
    }
    const bool isWritten = isModified();
    if (const qsizetype moved = items.indexOf(m_item); moved >= 0) {
        m_chosen = moved;
    } else if (index < items.size() && isEditOf(items.at(index), m_item)) {
        m_item = items.at(index);
        m_hasNewer = isWritten && m_draft != m_item;
        if (m_draft && !isWritten) {
            m_draft = m_item;
        }
    } else {
        forgetChosen();
        // What the player has written stays, as a new piece.
        if (!isWritten) {
            reset();
        }
    }
    Q_EMIT changed();
}

void Evidence::reset()
{
    m_draft.reset();
    m_isAsking = false;
    m_hasNewer = false;
}

void Evidence::forgetChosen()
{
    m_chosen.reset();
    m_isPresented = false;
    m_isCopied = false;
    m_hasNewer = false;
}

void Evidence::choose(qsizetype index)
{
    if (index < 0 || index >= list().size()) {
        return;
    }
    if (m_draft && m_chosen != index) {
        close();
        if (m_draft) {
            return;
        }
    }
    m_isCopied = false;
    m_chosen = index;
    m_item = list().at(index);
    Q_EMIT changed();
}

void Evidence::setPresented(bool isPresented)
{
    const bool presents = isPresented && m_chosen && !m_showsInventory;
    if (m_isPresented != presents) {
        m_isPresented = presents;
        Q_EMIT changed();
    }
}

void Evidence::open()
{
    if (m_chosen && !m_draft) {
        m_draft = m_item;
        m_isCopied = false;
        Q_EMIT changed();
    }
}

void Evidence::begin()
{
    close();
    if (!m_draft) {
        forgetChosen();
        m_draft = emptyItem();
        Q_EMIT changed();
    }
}

void Evidence::write(QString Item::*part, const QString &text)
{
    if (m_draft) {
        (*m_draft).*part = text;
        m_isAsking = false;
        Q_EMIT changed();
    }
}

bool Evidence::isModified() const
{
    return m_draft && m_draft != (m_chosen ? m_item : emptyItem());
}

void Evidence::close()
{
    if (isModified()) {
        m_isAsking = true;
    } else {
        reset();
    }
    Q_EMIT changed();
}

void Evidence::keepWriting()
{
    m_isAsking = false;
    Q_EMIT changed();
}

void Evidence::discard()
{
    reset();
    Q_EMIT changed();
}

bool Evidence::save()
{
    if (!m_draft || m_draft->name.trimmed().isEmpty()) {
        return false;
    }
    Item item = *m_draft;
    if (item.image.trimmed().isEmpty()) {
        item.image = noPicture;
    }
    const bool staysOpen = m_chosen && !m_isAsking;
    reset();
    if (m_chosen) {
        // Known like this from now on, as the server sends it back.
        m_item = item;
        if (staysOpen) {
            m_draft = item;
        }
        if (m_showsInventory) {
            m_inventory.edit(*m_chosen, item);
        } else {
            m_room.editEvidence(*m_chosen, item);
        }
    } else if (m_showsInventory) {
        m_inventory.add(item);
    } else {
        m_room.addEvidence(item);
    }
    Q_EMIT changed();
    return true;
}

void Evidence::remove()
{
    if (const auto index = m_chosen) {
        reset();
        forgetChosen();
        if (m_showsInventory) {
            m_inventory.remove(*index);
        } else {
            m_room.removeEvidence(*index);
        }
        Q_EMIT changed();
    }
}

void Evidence::copy()
{
    if (!m_chosen) {
        return;
    }
    if (m_showsInventory) {
        m_room.addEvidence(m_item);
    } else {
        m_inventory.add(m_item);
    }
    m_isCopied = true;
    Q_EMIT changed();
}

void Evidence::setShowsInventory(bool isOwn)
{
    if (m_showsInventory == isOwn) {
        return;
    }
    close();
    if (!m_draft) {
        forgetChosen();
        m_showsInventory = isOwn;
        Q_EMIT changed();
    }
}

void Evidence::useNewerVersion()
{
    if (m_draft && m_chosen) {
        reset();
        m_draft = m_item;
        Q_EMIT changed();
    }
}

} // namespace ao::app

#include "moc_evidence.cpp"
