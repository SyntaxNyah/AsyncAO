// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include <QByteArrayView>
#include <QFile>
#include <QString>

#include <mutex>

namespace ao::app {

// A log file that any thread can append to.
class LogFile
{
public:
    // Moves the file at path to previousPath (replacing it), then starts a new file at path.
    LogFile(const QString &path, const QString &previousPath);

    LogFile(const LogFile &) = delete;
    LogFile &operator=(const LogFile &) = delete;
    LogFile(LogFile &&) = delete;
    LogFile &operator=(LogFile &&) = delete;
    ~LogFile() = default;

    // Hands the bytes to the operating system before returning, so they survive a crash of this process.
    void append(QByteArrayView bytes);

private:
    std::mutex m_mutex;
    QFile m_file;
};

} // namespace ao::app
