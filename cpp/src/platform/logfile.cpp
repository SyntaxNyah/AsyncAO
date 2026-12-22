#include "platform/logfile.h"

#include <cstdio>
#include <print>

namespace ao::platform {

LogFile::LogFile(const QString &path, const QString &previousPath) : m_file(path)
{
    if (QFile::exists(path)) {
        QFile::remove(previousPath);
        QFile::rename(path, previousPath);
    }
    if (!m_file.open(QIODevice::WriteOnly | QIODevice::Truncate)) {
        // Not through Qt's logging: its handler would write the message to this file.
        std::println(stderr, "log file {} cannot be written: {}", path.toStdString(),
                     m_file.errorString().toStdString());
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

} // namespace ao::platform
