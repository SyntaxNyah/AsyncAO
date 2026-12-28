// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include <QList>
#include <QString>
#include <QUrl>

#include <ao2/packets.h>

namespace ao::courtroom {

// The pictures of one emote.
enum class EmotePicture {
    Idle,
    Talking,
    // What is played once after the text.
    AfterText,
};

// Where a server's files are. Folders and files have small letters there, as webAO expects them.
class AssetAddresses
{
public:
    AssetAddresses() = default;
    // As the server sends it, with or without the slash at the end. Anything but a web address counts as none.
    explicit AssetAddresses(const QString &address);

    [[nodiscard]] bool isEmpty() const { return m_base.isEmpty(); }
    // Ends in a slash.
    [[nodiscard]] const QUrl &base() const { return m_base; }

    // Without the format.
    [[nodiscard]] QUrl characterIcon(const QString &character) const;
    // The number counts from 1.
    [[nodiscard]] QUrl emoteButton(const QString &character, qsizetype number, bool isChosen) const;
    [[nodiscard]] QUrl characterFile(const QString &character) const
    {
        return ofCharacter(character, QStringLiteral("char.ini"));
    }
    // A file in the character's folder.
    [[nodiscard]] QUrl ofCharacter(const QString &character, const QString &name) const
    {
        return file(QStringLiteral("characters/%1/%2").arg(character, name));
    }
    [[nodiscard]] QUrl preanimation(const QString &character, const QString &name) const
    {
        return ofCharacter(character, name);
    }
    [[nodiscard]] QUrl backgroundFile(const QString &background) const;
    [[nodiscard]] QUrl backgroundPicture(const QString &background, const QString &picture) const;
    [[nodiscard]] QUrl sound(const QString &name) const;
    // The name of the picture has its format.
    [[nodiscard]] QUrl evidence(const QString &picture) const;
    // Where they are, and the list of them that some servers have.
    [[nodiscard]] QUrl evidenceFolder() const { return file(QStringLiteral("evidence")); }
    [[nodiscard]] QUrl evidenceList() const { return file(QStringLiteral("evidence.json")); }
    // The name of a song has its format.
    [[nodiscard]] QUrl music(const QString &name) const;

    // These may have one of several names, the best one first; none has a format.
    [[nodiscard]] QList<QUrl> emote(const QString &character, const QString &emote, EmotePicture picture) const;
    // customName is the one of the message and may be empty; chatbox is the one the character brings.
    [[nodiscard]] QList<QUrl> shoutPicture(const QString &character, const QString &chatbox, ao2::ShoutModifier shout,
                                           const QString &customName) const;
    [[nodiscard]] QList<QUrl> shoutSound(const QString &character, const QString &chatbox, ao2::ShoutModifier shout,
                                         const QString &customName) const;
    [[nodiscard]] QList<QUrl> speedLines(const QString &character, const QString &chatbox,
                                         const QString &position) const;
    // Of the theme that the server has, then of a shared folder, which may be empty.
    [[nodiscard]] QList<QUrl> effect(const QString &folder, const QString &name) const;
    [[nodiscard]] QList<QUrl> effectFiles(const QString &folder) const
    {
        return effect(folder, QStringLiteral("effects.ini"));
    }
    [[nodiscard]] QList<QUrl> blips(const QString &name) const;

    // In one of the folders that characters and backgrounds share.
    [[nodiscard]] QUrl shared(const QString &folder, const QString &name) const
    {
        return file(QStringLiteral("misc/%1/%2").arg(folder, name));
    }
    // The pictures of a chatbox: with room for a name, without, and wider ones for longer names.
    enum class ChatboxPicture { Usual, Nameless, Wide, Widest };
    [[nodiscard]] QList<QUrl> chatbox(const QString &folder, ChatboxPicture picture) const;
    // A picture for whoever speaks, to lie over the scene and the chatbox. The folder of the chatbox may be empty.
    [[nodiscard]] QList<QUrl> sticker(const QString &character, const QString &chatbox) const;
    // Next to all folders.
    [[nodiscard]] QUrl unsorted(const QString &name) const { return file(name); }

    // Characters the server lets players wear without taking them.
    [[nodiscard]] QUrl iniswapList() const { return file(QStringLiteral("iniswaps.ini")); }

private:
    // Names of others are in it, so it never leads out of the server's folder.
    [[nodiscard]] QUrl file(const QString &path) const;
    // Something a character, its chatbox or the server brings.
    [[nodiscard]] QList<QUrl> ownOrShared(const QString &character, const QString &chatbox, const QString &name) const;

    QUrl m_base;
};

} // namespace ao::courtroom
