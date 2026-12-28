// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/chatlogs.h"

#include "app/courtroom.h"
#include "app/room.h"
#include "config/settings.h"
#include "demo/demofile.h"

#include <QDateTime>
#include <QDir>
#include <QFile>
#include <QFileInfo>
#include <QHash>
#include <QLoggingCategory>
#include <QTextStream>
#include <QTimeZone>
#include <QtConcurrentRun>

#include <algorithm>
#include <utility>

namespace ao::app {

using namespace Qt::StringLiterals;

namespace {

Q_STATIC_LOGGING_CATEGORY(lcChatLog, "ao.app.chatlog", QtInfoMsg)

constexpr QLatin1StringView ending{".log"};
constexpr qsizetype longestFolderName = 100;
constexpr qsizetype mostFiles = 5000;

QString pathOf(const QString &folder, const ChatLogFile &file, QLatin1StringView kind)
{
    return u"%1/%2/%3%4"_s.arg(folder, file.server, file.name, kind);
}

// Without what no file system takes, and as AO2-Client has it for all other names.
QString folderNameOf(const QString &server)
{
    QString name;
    std::ranges::copy_if(server, std::back_inserter(name),
                         [](QChar letter) { return letter >= u' ' && !uR"(<>:"/\|?*)"_s.contains(letter); });
    name = name.left(longestFolderName).trimmed();
    while (name.endsWith(u'.')) {
        name.chop(1);
    }
    return name.isEmpty() ? u"server"_s : name;
}

void appendTo(const QString &path, const QString &line)
{
    QFile file(path);
    if (!QDir().mkpath(QFileInfo(path).path()) || !file.open(QIODevice::Append | QIODevice::Text)) {
        qCWarning(lcChatLog).noquote() << path << "cannot be written:" << file.errorString();
        return;
    }
    file.write(line.toUtf8() + '\n');
}

QList<ChatLogFile> filesIn(const QString &folder)
{
    QList<ChatLogFile> files;
    const QStringList servers = QDir(folder).entryList(QDir::Dirs | QDir::NoDotAndDotDot, QDir::Name);
    for (const QString &server : servers) {
        const QDir visits(folder + u'/' + server);
        const QStringList logs = visits.entryList({u"*"_s + ending}, QDir::Files);
        for (const QString &name : logs) {
            files.append({.server = server, .name = name.chopped(ending.size())});
        }
        const qsizetype first = files.size() - logs.size();
        const QStringList demos = visits.entryList({u"*"_s + demo::fileEnding}, QDir::Files);
        QHash<QString, qsizetype> places;
        for (qsizetype i = first; i < files.size(); ++i) {
            places.insert(files.at(i).name, i);
        }
        for (const QString &name : demos) {
            const QString visit = name.chopped(demo::fileEnding.size());
            if (const auto found = places.constFind(visit); found != places.constEnd()) {
                files[*found].hasDemo = true;
            } else {
                files.append({.server = server, .name = visit, .hasLog = false, .hasDemo = true});
            }
        }
    }
    // They begin with their time.
    std::ranges::stable_sort(files, std::ranges::greater(), &ChatLogFile::name);
    files.resize(std::min(files.size(), mostFiles));
    return files;
}

QList<SavedLine> linesOf(const QString &folder, const QList<ChatLogFile> &files)
{
    // Somebody could have put any file there.
    constexpr qint64 mostBytes = 16LL * 1024 * 1024;
    constexpr qint64 longestLine = 10'000;
    QList<SavedLine> lines;
    for (const ChatLogFile &each : files) {
        if (!each.hasLog) {
            continue;
        }
        QFile file(pathOf(folder, each, ending));
        if (!file.open(QIODevice::ReadOnly | QIODevice::Text)) {
            qCWarning(lcChatLog).noquote() << file.fileName() << "cannot be read:" << file.errorString();
            continue;
        }
        file.seek(std::max<qint64>(file.size() - mostBytes, 0));
        QTextStream stream(&file);
        QList<SavedLine> ownLines;
        while (!stream.atEnd()) {
            if (const QString line = stream.readLine(longestLine); !line.isEmpty()) {
                ownLines.append({.server = each.server, .text = line});
            }
        }
        // The end of a visit is newer than its beginning.
        ownLines.remove(0, std::max<qsizetype>(lines.size() + ownLines.size() - ChatLogs::mostLines, 0));
        lines.append(ownLines);
        if (lines.size() >= ChatLogs::mostLines) {
            break;
        }
    }
    return lines;
}

QString now()
{
    return QDateTime::currentDateTimeUtc().toString();
}

// The words of AO2-Client.
QString textOf(const LogLine &line)
{
    QString speakerName = line.name;
    if (!line.character.isEmpty() && line.character != line.name) {
        speakerName += u" (%1)"_s.arg(line.character);
    }
    switch (line.kind) {
    case LogLine::Kind::Message:
        return u"%1: %2"_s.arg(speakerName, line.text);
    case LogLine::Kind::Shout:
        return u"%1 shouts: %2"_s.arg(speakerName, line.text);
    case LogLine::Kind::Evidence:
        return u"%1 has presented evidence: %2"_s.arg(speakerName, line.text);
    case LogLine::Kind::Song:
        return u"%1 has played a song: %2"_s.arg(speakerName, line.text);
    case LogLine::Kind::Silence:
        return u"%1 has stopped the music"_s.arg(speakerName);
    }
    return speakerName;
}

} // namespace

QString ChatLogFile::when() const
{
    const QString format = u"yyyy-MM-dd hh-mm-ss"_s;
    QDateTime time = QDateTime::fromString(name.first(std::min(name.size(), format.size())), format);
    time.setTimeZone(QTimeZone::UTC);
    return time.isValid() ? time.toLocalTime().toString(u"yyyy-MM-dd HH:mm"_s) : name;
}

ChatLogs::ChatLogs(QString folder) : m_folder(std::move(folder))
{
    m_files.setMaxThreadCount(1);
}

ChatLogs::~ChatLogs()
{
    m_files.waitForDone();
}

ChatLogFile ChatLogs::start(const QString &serverName)
{
    return {.server = folderNameOf(serverName),
            .name = QDateTime::currentDateTimeUtc().toString(u"yyyy-MM-dd hh-mm-ss t"_s)};
}

void ChatLogs::append(const ChatLogFile &file, const QString &line, Kind kind)
{
    const QString path = kind == Kind::Log ? pathOf(m_folder, file, ending) : demoPath(file);
    m_files.start([path, line] { appendTo(path, line); });
}

QString ChatLogs::demoPath(const ChatLogFile &file) const
{
    return pathOf(m_folder, file, demo::fileEnding);
}

QFuture<QList<ChatLogFile>> ChatLogs::files()
{
    return QtConcurrent::run(&m_files, filesIn, m_folder);
}

QFuture<QList<SavedLine>> ChatLogs::read(const QList<ChatLogFile> &files)
{
    return QtConcurrent::run(&m_files, linesOf, m_folder, files);
}

ChatRecord::ChatRecord(ChatLogs &logs, const Room &room, const Courtroom &courtroom, const config::Settings &settings,
                       ChatLogFile file)
    : m_logs(logs), m_room(room), m_settings(settings), m_file(std::move(file))
{
    connect(&courtroom, &Courtroom::logged, this,
            [this](const LogLine &line) { write(u"[%1] %2"_s.arg(now(), textOf(line))); });
    connect(&courtroom, &Courtroom::oocLogged, this,
            [this](const OocLine &line) { write(u"[OOC][%1] %2: %3"_s.arg(now(), line.name, line.text)); });
}

QString ChatRecord::firstLine() const
{
    return u"Joined server %1 hosted on address %2 on %3"_s.arg(m_room.server().name, m_room.server().url.toString(),
                                                                now());
}

void ChatRecord::write(const QString &line)
{
    if (!m_settings.savesLogs()) {
        return;
    }
    if (!m_hasBegun) {
        m_hasBegun = true;
        m_logs.append(m_file, firstLine());
    }
    // A line of the file is one of the log.
    m_logs.append(m_file, QString(line).replace(u'\n', u' '));
}

} // namespace ao::app

#include "moc_chatlogs.cpp"
