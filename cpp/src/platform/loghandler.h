#pragma once

#include <QtLogging>

namespace ao::platform {

class LogFile;

// While it exists, every Qt message goes to the log file as well as to the handler installed before it.
// Only one may exist at a time; threads that log must be stopped before it is destroyed.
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

} // namespace ao::platform
