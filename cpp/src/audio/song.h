#pragma once

#include "audio/looppoints.h"
#include "audio/resampler.h"
#include "audio/songfeed.h"
#include "media/growingfile.h"

#include <QObject>
#include <QTimer>

#include <atomic>
#include <memory>
#include <optional>

namespace ao::audio {

class Decoder;

struct SongOptions
{
    bool isLooping = false;
    LoopPoints loop = {};
    double startSecond = 0;
};

// Decodes a song into its feed, a few seconds ahead of what is heard. It loops without a gap: what comes after the end
// of the loop goes through the same resampler as what came before. A file can still be arriving, and then the thread
// this lives on waits for it; each song has a thread of its own.
class Song : public QObject
{
    Q_OBJECT

public:
    Song(std::shared_ptr<media::GrowingFile> file, std::shared_ptr<SongFeed> feed, const SongOptions &options);
    Q_DISABLE_COPY_MOVE(Song)
    ~Song() override;

    // Setting it, from any thread, ends a wait for the file. It outlives the song.
    [[nodiscard]] const std::shared_ptr<std::atomic<bool>> &isCancelled() const { return m_isCancelled; }

public Q_SLOTS:
    void start();
    // The text file with them can come after the song.
    void setLoop(const ao::audio::LoopPoints &loop);

Q_SIGNALS:
    void failed(const QString &text);

private:
    class Pass;

    void feedMore();
    bool feedNext();
    void endPass();
    void beginPass(double second);
    void prepareNext();
    void keep(std::span<const Frame> frames, qint64 at);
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
    std::shared_ptr<SongFeed> m_feed;
    SongOptions m_options;
    std::shared_ptr<std::atomic<bool>> m_isCancelled = std::make_shared<std::atomic<bool>>(false);

    std::unique_ptr<Pass> m_current;
    // The song from the start of the loop on, opened before it is needed.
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

    // Frames for the feed that it had no room for.
    Frames m_pending;
    std::size_t m_pendingDone = 0;
    // What went into the resampler.
    qint64 m_given = 0;
    bool m_isAllFed = false;
    bool m_isOver = false;
    QTimer m_timer;
};

} // namespace ao::audio
