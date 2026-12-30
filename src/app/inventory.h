// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include <QList>
#include <QObject>
#include <QString>
#include <QStringList>
#include <QThreadPool>

#include <ao2/packets.h>

namespace ao::app {

// The player's own evidence, which nobody else sees and which stays from server to server. The files are those of
// AO2-Client's "inventories" folder.
class Inventory : public QObject
{
    Q_OBJECT

public:
    using Item = ao2::LEEvidenceItem;

    // Reads what was there last time.
    explicit Inventory(QString folder);
    Q_DISABLE_COPY_MOVE(Inventory)
    // Waits until everything is saved.
    ~Inventory() override;

    [[nodiscard]] const QList<Item> &list() const { return m_items; }
    void add(const Item &item);
    void edit(qsizetype index, const Item &item);
    void remove(qsizetype index);

    // The lists that the player has saved under a name, once they were looked for.
    [[nodiscard]] const QStringList &saved() const { return m_saved; }
    void lookForSaved();
    // False for a name that no file can have. One that is already there is replaced.
    [[nodiscard]] bool saveAs(const QString &name);
    // Takes the place of the whole list.
    void load(const QString &name);

    [[nodiscard]] const QString &folder() const { return m_folder; }

Q_SIGNALS:
    void changed();
    void savedChanged();
    // A file could not be read or written.
    void failed(const QString &name);

private:
    void change(const QList<Item> &items);
    void write(const QString &name);
    [[nodiscard]] QString pathOf(const QString &name) const;

    QString m_folder;
    QList<Item> m_items;
    QStringList m_saved;
    // Has one thread, so that files are written one after the other.
    QThreadPool m_files;
};

} // namespace ao::app
