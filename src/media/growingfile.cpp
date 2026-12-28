// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "media/growingfile.h"

#include <QDeadlineTimer>
#include <QMutexLocker>

#include <algorithm>
#include <chrono>
#include <limits>
#include <utility>

namespace ao::media {
namespace {

// A decoder looks at the end of a file to learn its length. That far past what is there, it is told that the file ends,
// so that playing starts before the download is complete; anything nearer is worth waiting for.
constexpr qint64 worthWaiting = qint64{64} * 1024;

// How soon a reader that waits notices that it was cancelled.
constexpr std::chrono::milliseconds cancelCheck{20};

class Reader : public QIODevice
{
    Q_OBJECT

public:
    Reader(std::shared_ptr<GrowingFile> file, std::shared_ptr<const std::atomic<bool>> isCancelled)
        : m_file(std::move(file)), m_isCancelled(std::move(isCancelled))
    {
    }

    [[nodiscard]] bool isSequential() const override { return m_file->size() == GrowingFile::unknownSize; }
    [[nodiscard]] qint64 size() const override { return isSequential() ? QIODevice::size() : m_file->size(); }
    [[nodiscard]] bool atEnd() const override { return !isSequential() && m_position >= m_file->size(); }

    bool seek(qint64 position) override
    {
        if (!QIODevice::seek(position)) {
            return false;
        }
        m_position = position;
        m_looksAhead = position > m_file->available() + worthWaiting;
        return true;
    }

protected:
    qint64 readData(char *data, qint64 length) override
    {
        if (m_looksAhead && m_position >= m_file->available()) {
            return 0;
        }
        const qint64 count = m_file->read(m_position, data, length, *m_isCancelled);
        m_position += std::max<qint64>(count, 0);
        return count;
    }
    qint64 writeData(const char *, qint64) override { return -1; }

private:
    std::shared_ptr<GrowingFile> m_file;
    std::shared_ptr<const std::atomic<bool>> m_isCancelled;
    qint64 m_position = 0;
    bool m_looksAhead = false;
};

} // namespace

GrowingFile::GrowingFile(qint64 size) : m_size(size < 0 ? unknownSize : size) { }

GrowingFile::GrowingFile(const QByteArray &bytes) : m_bytes(bytes), m_size(bytes.size()), m_state(State::Complete) { }

void GrowingFile::append(const QByteArray &bytes)
{
    const QMutexLocker lock(&m_mutex);
    if (m_state == State::Growing) {
        m_bytes.append(bytes);
        m_grown.wakeAll();
    }
}

void GrowingFile::finish()
{
    const QMutexLocker lock(&m_mutex);
    if (m_state == State::Growing) {
        m_state = State::Complete;
        m_size = m_bytes.size();
        m_grown.wakeAll();
    }
}

void GrowingFile::abort()
{
    const QMutexLocker lock(&m_mutex);
    if (m_state == State::Growing) {
        m_state = State::Aborted;
        m_grown.wakeAll();
    }
}

bool GrowingFile::isAborted() const
{
    const QMutexLocker lock(&m_mutex);
    return m_state == State::Aborted;
}

qint64 GrowingFile::size() const
{
    const QMutexLocker lock(&m_mutex);
    return m_size;
}

QByteArray GrowingFile::bytes() const
{
    const QMutexLocker lock(&m_mutex);
    return m_bytes;
}

qint64 GrowingFile::available() const
{
    const QMutexLocker lock(&m_mutex);
    return m_state == State::Growing ? m_bytes.size() : std::numeric_limits<qint64>::max() - worthWaiting;
}

qint64 GrowingFile::read(qint64 position, char *data, qint64 length, const std::atomic<bool> &isCancelled)
{
    const QMutexLocker lock(&m_mutex);
    while (m_state == State::Growing && m_bytes.size() <= position && !isCancelled) {
        m_grown.wait(&m_mutex, QDeadlineTimer(cancelCheck));
    }
    if (m_state == State::Aborted || isCancelled) {
        return -1;
    }
    const qint64 count = std::clamp<qint64>(m_bytes.size() - position, 0, length);
    if (count > 0) {
        std::ranges::copy(QByteArrayView(m_bytes).sliced(position, count), data);
    }
    return count;
}

std::unique_ptr<QIODevice> GrowingFile::open(const std::shared_ptr<GrowingFile> &file,
                                             const std::shared_ptr<const std::atomic<bool>> &isCancelled)
{
    auto reader = std::make_unique<Reader>(file, isCancelled);
    reader->open(QIODevice::ReadOnly | QIODevice::Unbuffered);
    return reader;
}

} // namespace ao::media

#include "growingfile.moc"
