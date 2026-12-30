// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/logfile.h"

#include <cstdio>
#include <print>
#include <string>

namespace ao::app {

namespace {

void keepAsPrevious(const QString &path, const QString &previousPath)
{
    if (!QFile::exists(path)) {
        return;
    }
    QFile::remove(previousPath);
    QFile::rename(path, previousPath);
}

} // namespace

LogFile::LogFile(const QString &path, const QString &previousPath) : m_file(path)
{
    keepAsPrevious(path, previousPath);

    const bool opened = m_file.open(QIODevice::WriteOnly | QIODevice::Truncate);
    if (!opened) {
        // Not through Qt's logging: its handler would write the message to this file.
        const std::string pathText = path.toStdString();
        const std::string reason = m_file.errorString().toStdString();
        std::println(stderr, "log file {} cannot be written: {}", pathText, reason);
    }
}

void LogFile::append(QByteArrayView bytes)
{
    const std::scoped_lock lock(m_mutex);

    if (!m_file.isOpen()) {
        return;
    }
    m_file.write(bytes.data(), bytes.size());
    m_file.flush();
}

} // namespace ao::app
