#pragma once

#include <QByteArray>
#include <QByteArrayView>
#include <QFile>
#include <QString>

#include <condition_variable>
#include <mutex>
#include <stop_token>
#include <thread>

namespace ao::platform {

// A log file that any thread can append to; its own writer thread does all file access.
class LogFile
{
public:
    // The file at path is moved to previousPath (replacing it) before the first line is written.
    LogFile(QString path, QString previousPath);
    // Writes everything appended so far.
    ~LogFile();

    LogFile(const LogFile &) = delete;
    LogFile &operator=(const LogFile &) = delete;
    LogFile(LogFile &&) = delete;
    LogFile &operator=(LogFile &&) = delete;

    // Queues the bytes for the writer thread; never waits for the disk.
    void append(QByteArrayView bytes);
    // Writes everything queued and then the bytes on the calling thread, for a message after which the process ends.
    void appendNow(QByteArrayView bytes);

private:
    void run(const std::stop_token &stop);
    [[nodiscard]] QByteArray takeQueued();
    void openOnce();
    void write(const QByteArray &bytes);

    const QString m_path;
    const QString m_previousPath;

    std::mutex m_queueMutex;
    std::condition_variable_any m_queueChanged;
    QByteArray m_queue;

    // Guards m_file and m_openTried; the writer thread holds it while it writes.
    std::mutex m_fileMutex;
    QFile m_file;
    bool m_openTried = false;

    // Declared last: started after the members it uses exist, stopped and joined before they are destroyed.
    std::jthread m_writer;
};

} // namespace ao::platform
