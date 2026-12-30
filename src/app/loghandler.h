// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include <QtLogging>

namespace ao::app {

class LogFile;

// Sends every Qt message to the log file too; only one may exist, and it must outlive every thread that logs.
class LogHandler
{
public:
    explicit LogHandler(LogFile &file);
    ~LogHandler();

    LogHandler(const LogHandler &) = delete;
    LogHandler &operator=(const LogHandler &) = delete;
    LogHandler(LogHandler &&) = delete;
    LogHandler &operator=(LogHandler &&) = delete;

private:
    QtMessageHandler m_previous = nullptr;
};

} // namespace ao::app
