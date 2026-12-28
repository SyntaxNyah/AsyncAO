// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "values/delayedsaver.h"

#include <QByteArray>
#include <QDateTime>
#include <QList>
#include <QObject>
#include <QString>
#include <QStringList>

#include <expected>
#include <optional>

namespace ao::wardrobe {

// A character the player saved.
struct Entry
{
    // Its folder below characters/ on a server. Tells entries apart, whatever the case of its letters.
    QString character;
    // Shown instead of the name, only to the player.
    QString nickname;
    // The ids of the folders it is in, in the order they were added.
    QStringList folders;
    // Invalid when it was never worn.
    QDateTime lastWorn;
    bool operator==(const Entry &) const = default;
};

struct Folder
{
    QString id;
    QString name;
    // The address of the server it was made on, or empty.
    QString server;
    QString icon;
    QString color;
    // The name of a picture file in the folder for them. It wins over the icon.
    QString image;
    bool operator==(const Folder &) const = default;
};

struct Content
{
    // entries and folders are in the player's order.
    QList<Entry> entries;
    QList<Folder> folders;
    bool operator==(const Content &) const = default;
};

inline constexpr qsizetype mostEntries = 4096;
inline constexpr qsizetype mostFolders = 200;
// The limit for the names of folders and for nicknames, in characters.
inline constexpr qsizetype longestName = 40;

// The format is that of AsyncAO 2, so its file can be used here. Nothing when it is no such file; entries and folders
// that cannot be used are left out.
[[nodiscard]] std::optional<Content> parseContent(const QByteArray &json);
[[nodiscard]] QByteArray toJson(const Content &content);

enum class NameProblem {
    Empty,
    // Another folder has it.
    Taken,
    // There are as many folders as there can be.
    TooMany,
};

// The characters the player saved on all servers, in a file of their own. Used on the thread it lives on; reading and
// writing the file happens on another one. It is empty, and nothing can be changed, until the file is read.
class Wardrobe : public QObject
{
    Q_OBJECT

public:
    explicit Wardrobe(const QString &file, QObject *parent = nullptr);
    Q_DISABLE_COPY_MOVE(Wardrobe)
    // Waits until everything is saved.
    ~Wardrobe() override;

    [[nodiscard]] bool isLoaded() const { return m_isLoaded; }
    [[nodiscard]] const Content &content() const { return m_content; }
    [[nodiscard]] bool contains(const QString &character) const { return entryIndex(character) >= 0; }

    // Adds those that are not saved yet to a folder, or to none, and says how many these were.
    qsizetype add(const QStringList &characters, const QString &folder = {});
    void remove(const QString &character);
    // To the place of another one: behind it on the way down, before it on the way up.
    void move(const QString &character, const QString &target);
    // Without a name, or with its own, it has no nickname.
    void setNickname(const QString &character, const QString &nickname);
    void setWorn(const QString &character, const QDateTime &when);

    // An entry can be in several folders.
    void addToFolder(const QString &character, const QString &folder);
    void removeFromFolder(const QString &character, const QString &folder);
    void removeFromAllFolders(const QString &character);
    // To no folder when the second is empty; it stays in all others it is in.
    void moveToFolder(const QString &character, const QString &from, const QString &to);

    // Why the folder cannot have the name; nothing when it can. The id is empty for a new one.
    [[nodiscard]] std::optional<NameProblem> problemWith(const QString &name, const QString &id = {}) const;
    // Returns the new folder's id.
    std::expected<QString, NameProblem> addFolder(const QString &name, const QString &server, const QString &icon,
                                                  const QString &color);
    std::optional<NameProblem> renameFolder(const QString &id, const QString &name);
    // Entries that are only in this folder can go with it.
    void deleteFolder(const QString &id, bool keepEntries);
    void moveFolder(const QString &id, const QString &target);
    // Takes its picture away.
    void setFolderIcon(const QString &id, const QString &icon);
    void setFolderColor(const QString &id, const QString &color);
    void setFolderImage(const QString &id, const QString &image);

Q_SIGNALS:
    // Also sent once the file has been read.
    void changed();

private:
    [[nodiscard]] values::DelayedSaver::Write nextWrite() const;
    void change();
    [[nodiscard]] qsizetype entryIndex(const QString &character) const;
    [[nodiscard]] qsizetype folderIndex(const QString &id) const;

    QString m_file;
    Content m_content;
    bool m_isLoaded = false;
    // False when the file is there but could not be read: then it is not written over.
    bool m_canSave = true;
    values::DelayedSaver m_saver{[this] { return nextWrite(); }};
};

} // namespace ao::wardrobe
