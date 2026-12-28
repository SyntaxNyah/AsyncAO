// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include <QFuture>
#include <QList>
#include <QObject>
#include <QString>
#include <QStringList>
#include <QThreadPool>

namespace ao::config {
class Settings;
}

namespace ao::app {

class Courtroom;
class Room;

// One visit to a server.
struct ChatLogFile
{
    // The folder it is in.
    QString server;
    // Without the ending. It begins with when that was.
    QString name;
    // Which files the visit has.
    bool hasLog = true;
    bool hasDemo = false;

    // In the time of this computer, or the name of a file that says no time.
    [[nodiscard]] QString when() const;

    // The same visit.
    friend bool operator==(const ChatLogFile &a, const ChatLogFile &b)
    {
        return a.server == b.server && a.name == b.name;
    }
};

struct SavedLine
{
    QString server;
    QString text;
};

// What was said on the servers, in the files of AO2-Client: a folder for each server, and a log and a demo for each
// visit.
class ChatLogs : public QObject
{
    Q_OBJECT

public:
    // The most lines that are read at once.
    static constexpr qsizetype mostLines = 20'000;

    explicit ChatLogs(QString folder);
    Q_DISABLE_COPY_MOVE(ChatLogs)
    // Waits until everything is saved.
    ~ChatLogs() override;

    [[nodiscard]] const QString &folder() const { return m_folder; }

    // A new visit that begins now. Its file is made with the first line.
    [[nodiscard]] static ChatLogFile start(const QString &serverName);
    // What was said, or everything that happened.
    enum class Kind { Log, Demo };
    void append(const ChatLogFile &file, const QString &line, Kind kind = Kind::Log);
    [[nodiscard]] QString demoPath(const ChatLogFile &file) const;

    // The newest first.
    [[nodiscard]] QFuture<QList<ChatLogFile>> files();
    // The lines of these, one file after the other. When there are too many, those of the last files are left out.
    [[nodiscard]] QFuture<QList<SavedLine>> read(const QList<ChatLogFile> &files);

private:
    QString m_folder;
    // One after the other, so that the lines stay in order.
    QThreadPool m_files;
};

// Saves what is said in a courtroom, while the player wants that.
class ChatRecord : public QObject
{
    Q_OBJECT

public:
    ChatRecord(ChatLogs &logs, const Room &room, const Courtroom &courtroom, const config::Settings &settings,
               ChatLogFile file);

private:
    void write(const QString &line);
    [[nodiscard]] QString firstLine() const;

    ChatLogs &m_logs;
    const Room &m_room;
    const config::Settings &m_settings;
    ChatLogFile m_file;
    bool m_hasBegun = false;
};

} // namespace ao::app
