#include "platform/logfile.h"

#include <cstdio>
#include <print>
#include <utility>

namespace ao::platform {

LogFile::LogFile(QString path, QString previousPath)
    : m_path(std::move(path)), m_previousPath(std::move(previousPath)),
      m_writer([this](const std::stop_token &stop) { run(stop); })
{
}

LogFile::~LogFile()
{
    m_writer.request_stop();
    m_writer.join();
}

void LogFile::append(QByteArrayView bytes)
{
    {
        const std::scoped_lock lock(m_queueMutex);
        m_queue.append(bytes);
    }
    m_queueChanged.notify_one();
}

void LogFile::appendNow(QByteArrayView bytes)
{
    const std::scoped_lock lock(m_fileMutex);
    openOnce();
    write(takeQueued());
    write(bytes.toByteArray());
}

void LogFile::run(const std::stop_token &stop)
{
    {
        const std::scoped_lock lock(m_fileMutex);
        openOnce();
    }
    while (!stop.stop_requested()) {
        {
            std::unique_lock lock(m_queueMutex);
            m_queueChanged.wait(lock, stop, [this] { return !m_queue.isEmpty(); });
        }
        const std::scoped_lock lock(m_fileMutex);
        write(takeQueued());
    }
    const std::scoped_lock lock(m_fileMutex);
    write(takeQueued());
}

QByteArray LogFile::takeQueued()
{
    const std::scoped_lock lock(m_queueMutex);
    return std::exchange(m_queue, QByteArray());
}

void LogFile::openOnce()
{
    if (m_openTried) {
        return;
    }
    m_openTried = true;

    if (QFile::exists(m_path)) {
        QFile::remove(m_previousPath);
        QFile::rename(m_path, m_previousPath);
    }
    m_file.setFileName(m_path);
    if (!m_file.open(QIODevice::WriteOnly | QIODevice::Truncate)) {
        // Not through Qt's logging: its handler would queue the message for this file.
        std::println(stderr, "log file {} cannot be written: {}", m_path.toStdString(),
                     m_file.errorString().toStdString());
    }
}

void LogFile::write(const QByteArray &bytes)
{
    if (bytes.isEmpty() || !m_file.isOpen()) {
        return;
    }
    m_file.write(bytes);
    m_file.flush();
}

} // namespace ao::platform
