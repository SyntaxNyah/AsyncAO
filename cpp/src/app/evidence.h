#pragma once

#include "app/inventory.h"
#include "app/room.h"

#include <QObject>
#include <QString>

#include <ao2/packets.h>
#include <optional>

namespace ao::app {

// What the player does with the evidence of the area, or with their own: the piece they look at, whether the next
// message presents it, and what they are writing. Everybody can change the list meanwhile, and the player's piece is
// followed through that.
class Evidence : public QObject
{
    Q_OBJECT

public:
    using Item = ao2::LEEvidenceItem;

    Evidence(Room &room, Inventory &inventory);
    Q_DISABLE_COPY_MOVE(Evidence)
    ~Evidence() override;

    [[nodiscard]] const QList<Item> &list() const { return m_isOwn ? m_inventory.list() : m_room.evidence(); }
    // Whether it is about the player's own evidence, which cannot be presented.
    [[nodiscard]] bool isOwn() const { return m_isOwn; }
    void setOwn(bool isOwn);
    // Its place in the list.
    [[nodiscard]] std::optional<qsizetype> chosen() const { return m_chosen; }
    void choose(qsizetype index);
    // Back to the list. What was being written is dropped.
    void close();

    // The one that goes with the next message.
    [[nodiscard]] std::optional<qsizetype> presented() const { return m_isPresented ? m_chosen : std::nullopt; }
    void setPresented(bool isPresented);

    // What the player is writing, of the chosen piece or of a new one.
    [[nodiscard]] const std::optional<Item> &draft() const { return m_draft; }
    [[nodiscard]] bool isNew() const { return m_draft && !m_chosen; }
    void edit();
    void begin();
    void write(QString Item::*part, const QString &text);
    void cancel();
    // False without a name.
    [[nodiscard]] bool save();
    void remove();
    // Puts the chosen piece into the other list too.
    void copy();
    // Until the player does something else.
    [[nodiscard]] bool isCopied() const { return m_isCopied; }

    // Somebody else has changed the piece since the player began to edit it.
    [[nodiscard]] bool hasNewer() const { return m_hasNewer; }
    void takeNewer();

Q_SIGNALS:
    void changed();

private:
    void follow();

    Room &m_room;
    Inventory &m_inventory;
    bool m_isOwn = false;
    bool m_isCopied = false;
    std::optional<qsizetype> m_chosen;
    // How the player knows it, to find it again.
    Item m_item;
    bool m_isPresented = false;
    std::optional<Item> m_draft;
    bool m_hasNewer = false;
};

} // namespace ao::app
