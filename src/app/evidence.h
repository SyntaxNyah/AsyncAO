// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "app/inventory.h"
#include "app/room.h"

#include <QObject>
#include <QString>

#include <ao2/packets.h>
#include <optional>

namespace ao::app {

// What the player does with the evidence of the area, or with their own: the piece they picked, whether the next
// message presents it, and the piece that is open, which can be changed right away as in AO2-Client (evidence.cpp).
// Everybody can change the list meanwhile, and the player's piece is followed through that.
class Evidence : public QObject
{
    Q_OBJECT

public:
    using Item = ao2::LEEvidenceItem;

    Evidence(Room &room, Inventory &inventory);
    Q_DISABLE_COPY_MOVE(Evidence)
    ~Evidence() override;

    [[nodiscard]] const QList<Item> &list() const { return m_showsInventory ? m_inventory.list() : m_room.evidence(); }
    // Whether it is about the player's own evidence, which cannot be presented.
    [[nodiscard]] bool showsInventory() const { return m_showsInventory; }
    // Nothing happens while the player is asked what to do with their changes.
    void setShowsInventory(bool isOwn);
    // Its place in the list.
    [[nodiscard]] std::optional<qsizetype> chosen() const { return m_chosen; }
    void choose(qsizetype index);

    // The one that goes with the next message.
    [[nodiscard]] std::optional<qsizetype> presented() const { return m_isPresented ? m_chosen : std::nullopt; }
    void setPresented(bool isPresented);

    // The open piece as the player has written it, the chosen one or a new one.
    [[nodiscard]] const std::optional<Item> &draft() const { return m_draft; }
    [[nodiscard]] bool isNew() const { return m_draft && !m_chosen; }
    // Opens the chosen piece, or an empty one.
    void open();
    void begin();
    void write(QString Item::*part, const QString &text);
    // Whether there is something to save.
    [[nodiscard]] bool isModified() const;
    // Back to the list, unless there are changes: then the player is asked about them.
    void close();
    [[nodiscard]] bool isAsking() const { return m_isAsking; }
    void keepWriting();
    void discard();
    // False without a name. A piece stays open, but not after the player was asked, and not a new one.
    [[nodiscard]] bool save();
    void remove();
    // Puts the chosen piece into the other list too.
    void copy();
    // True after copying, until the player does something else.
    [[nodiscard]] bool isCopied() const { return m_isCopied; }

    // Somebody else has changed the piece since the player began to edit it.
    [[nodiscard]] bool hasNewer() const { return m_hasNewer; }
    void useNewerVersion();

Q_SIGNALS:
    void changed();

private:
    void updateChosen();
    void reset();
    void forgetChosen();

    Room &m_room;
    Inventory &m_inventory;
    bool m_showsInventory = false;
    bool m_isCopied = false;
    std::optional<qsizetype> m_chosen;
    // How the player knows it, to find it again.
    Item m_item;
    bool m_isPresented = false;
    std::optional<Item> m_draft;
    bool m_isAsking = false;
    bool m_hasNewer = false;
};

} // namespace ao::app
