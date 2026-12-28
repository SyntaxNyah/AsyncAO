// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "audio/looppoints.h"
#include "audio/resampler.h"
#include "media/growingfile.h"

#include <QObject>

#include <atomic>
#include <memory>
#include <optional>
#include <span>

namespace ao::audio {

struct SoundOptions
{
    bool isLooping = false;
    LoopPoints loop = {};
    double startSecond = 0;
};

// Reads every sound file, piece by piece and at the mixer's rate. It loops without a gap: what comes after the end of
// the loop goes through the same resampler as what came before. A file can still be arriving, and then the thread this
// lives on waits for it.
class SoundReader : public QObject
{
    Q_OBJECT

public:
    // Setting isCancelled, from any thread, ends a wait for the file.
    SoundReader(std::shared_ptr<media::GrowingFile> file, std::shared_ptr<const std::atomic<bool>> isCancelled,
                const SoundOptions &options, QObject *parent = nullptr);
    Q_DISABLE_COPY_MOVE(SoundReader)
    ~SoundReader() override;

    void start();
    void setLoop(const LoopPoints &loop);
    // The next piece; empty when there is none yet. Decoding goes on only as it is read.
    [[nodiscard]] Frames read();
    // No more frames come, because the file has ended or failed.
    [[nodiscard]] bool isAtEnd() const { return m_isAllRead && m_output.empty(); }

Q_SIGNALS:
    // There is something to read, or the end was reached.
    void ready();
    void failed(const QString &text);
    // These two come during read(). From this frame of what is read on, it is the file from this second on.
    void passBegan(qint64 frame, double second);
    void lengthKnown(double seconds);

private:
    class Pass;

    void advance();
    bool readNext();
    void endPass();
    void beginPass(double second);
    void prepareNext();
    void keepForLoop(std::span<const Frame> frames, qint64 at);
    void append(const Frames &frames);
    // Through the resampler.
    void give(std::span<const Frame> frames);
    void fail(const QString &text);
    [[nodiscard]] std::unique_ptr<Pass> open(double second);
    [[nodiscard]] qint64 frameOf(const LoopPoint &point) const;
    [[nodiscard]] qint64 loopStart() const;
    // 0 for the end of the file.
    [[nodiscard]] qint64 loopEnd() const;

    std::shared_ptr<media::GrowingFile> m_file;
    std::shared_ptr<const std::atomic<bool>> m_isCancelled;
    SoundOptions m_options;

    std::unique_ptr<Pass> m_current;
    // The file from the start of the loop on, opened before it is needed.
    std::unique_ptr<Pass> m_next;
    std::optional<Resampler> m_resampler;
    int m_rate = 0;
    int m_channels = 0;
    // In the file's frames, 0 while it is not known.
    qint64 m_length = 0;

    // A short loop is kept, because decoding up to its start could take longer than playing it.
    Frames m_kept;
    // m_kept is the whole loop.
    bool m_isKept = false;
    std::size_t m_keptPosition = 0;

    // Decoded, and not read yet.
    Frames m_output;
    // What went into the resampler.
    qint64 m_given = 0;
    bool m_isAllRead = false;
};

} // namespace ao::audio
