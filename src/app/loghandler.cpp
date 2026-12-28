// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/loghandler.h"

#include "app/logfile.h"

#include <QByteArray>
#include <QString>

#include <atomic>

namespace ao::app {

namespace {

// Time, severity and category on every line, plus file and line for warnings and worse.
constexpr const char *messagePattern = "%{time yyyy-MM-dd hh:mm:ss.zzz} %{type} %{category}: %{message}"
                                       "%{if-warning} (%{file}:%{line})%{endif}"
                                       "%{if-critical} (%{file}:%{line})%{endif}"
                                       "%{if-fatal} (%{file}:%{line})%{endif}";

// qInstallMessageHandler takes a plain function, so what it writes to has to be reachable without an object.
std::atomic<LogFile *> activeFile = nullptr;
std::atomic<QtMessageHandler> previousHandler = nullptr;

void writeToFile(LogFile &file, QtMsgType type, const QMessageLogContext &context, const QString &message)
{
    const QString formatted = qFormatLogMessage(type, context, message);

    QByteArray line = formatted.toUtf8();
    line.append('\n');

    file.append(line);
}

void handleMessage(QtMsgType type, const QMessageLogContext &context, const QString &message)
{
    LogFile *file = activeFile.load();
    if (file != nullptr) {
        writeToFile(*file, type, context, message);
    }

    const QtMessageHandler previous = previousHandler.load();
    if (previous != nullptr) {
        previous(type, context, message);
    }
}

} // namespace

LogHandler::LogHandler(LogFile &file)
{
    Q_ASSERT(activeFile.load() == nullptr);

    qSetMessagePattern(QString::fromLatin1(messagePattern));
    activeFile.store(&file);

    m_previous = qInstallMessageHandler(handleMessage);
    previousHandler.store(m_previous);
}

LogHandler::~LogHandler()
{
    qInstallMessageHandler(m_previous);
    activeFile.store(nullptr);
}

} // namespace ao::app
