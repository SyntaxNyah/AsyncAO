#include "audio/song.h"

#include "audio/decoder.h"

#include <QIODevice>

#include <algorithm>
#include <chrono>
#include <cmath>
#include <utility>

namespace ao::audio {
namespace {

constexpr std::chrono::milliseconds refillTime{50};
// Loops up to this length stay decoded.
constexpr qint64 keptSeconds = 30;
// The next pass is opened when the song is this far past the start of the loop, so that all it reads is there already.
constexpr qint64 openedAfterSeconds = 1;

} // namespace

// One reading of the file, from some second on. Nothing can be skipped in a file, so what lies before is decoded too.
class Song::Pass
{
public:
    Pass(std::unique_ptr<QIODevice> file, double second) : decoder(std::move(file)), m_second(second) { }

    // Decodes up to the start, as far as it can now.
    void prepare()
    {
        while (m_held.empty()) {
            Frames frames = decoder.read();
            if (frames.empty()) {
                return;
            }
            const auto start = static_cast<qint64>(std::llround(m_second * decoder.rate()));
            const qint64 skipped = std::clamp<qint64>(start - m_position, 0, std::ssize(frames));
            frames.erase(frames.begin(), frames.begin() + static_cast<std::ptrdiff_t>(skipped));
            m_position += skipped;
            m_held = std::move(frames);
        }
    }

    [[nodiscard]] Frames read()
    {
        prepare();
        m_position += std::ssize(m_held);
        hasSound = hasSound || !m_held.empty();
        return std::exchange(m_held, {});
    }

    [[nodiscard]] bool isAtEnd() const { return m_held.empty() && decoder.isAtEnd(); }
    // In the file's frames, of what is read next.
    [[nodiscard]] qint64 position() const { return m_position; }
    [[nodiscard]] double second() const { return m_second; }

    Decoder decoder;
    bool hasSound = false;

private:
    double m_second;
    qint64 m_position = 0;
    Frames m_held;
};

Song::Song(std::shared_ptr<media::GrowingFile> file, std::shared_ptr<SongFeed> feed, const SongOptions &options)
    : m_file(std::move(file)), m_feed(std::move(feed)), m_options(options), m_timer(this)
{
    m_timer.setInterval(refillTime);
    connect(&m_timer, &QTimer::timeout, this, &Song::feedMore);
}

Song::~Song() = default;

void Song::start()
{
    m_timer.start();
    m_current = open(m_options.startSecond);
}

std::unique_ptr<Song::Pass> Song::open(double second)
{
    auto pass = std::make_unique<Pass>(media::GrowingFile::open(m_file, m_isCancelled), second);
    // Queued: it can lead to the end of the pass, and so of the decoder that says it.
    connect(&pass->decoder, &Decoder::ready, this, &Song::feedMore, Qt::QueuedConnection);
    connect(&pass->decoder, &Decoder::failed, this, &Song::fail, Qt::QueuedConnection);
    pass->decoder.start();
    return pass;
}

void Song::setLoop(const LoopPoints &loop)
{
    if (loop == m_options.loop) {
        return;
    }
    if (m_isKept && !m_isOver) {
        // The pass being played is only in memory; the song goes on from the new start after it.
        m_isKept = false;
        m_kept.erase(m_kept.begin(), m_kept.begin() + static_cast<std::ptrdiff_t>(m_keptPosition));
        give(m_kept);
        m_options.loop = loop;
        m_kept.clear();
        m_next.reset();
        beginPass(static_cast<double>(loopStart()) / m_rate);
        return;
    }
    m_options.loop = loop;
    m_kept.clear();
    m_next.reset();
}

qint64 Song::frameOf(const LoopPoint &point) const
{
    // AO2-Client takes every file for stereo (AOMusicPlayer::playStream), so a sample of a mono file counts twice.
    const int framesPerSample = m_channels == 1 ? 2 : 1;
    return std::llround(point.samples * framesPerSample + point.seconds * m_rate);
}

qint64 Song::loopStart() const
{
    const qint64 frame = frameOf(m_options.loop.start);
    return m_length > 0 && frame >= m_length ? 0 : frame;
}

qint64 Song::loopEnd() const
{
    const qint64 end = frameOf(m_options.loop.end);
    return end > loopStart() ? end : 0;
}

void Song::fail(const QString &text)
{
    if (m_isOver) {
        return;
    }
    // What was decoded before is still played.
    m_isAllFed = true;
    m_current.reset();
    m_next.reset();
    if (!m_feed->hasStarted) {
        m_isOver = true;
        m_timer.stop();
    }
    if (!*m_isCancelled) {
        Q_EMIT failed(text);
    }
}

void Song::feedMore()
{
    if (m_isOver || *m_isCancelled) {
        return;
    }
    while (true) {
        m_pendingDone += m_feed->frames.write(std::span(m_pending).subspan(m_pendingDone));
        if (m_pendingDone < m_pending.size()) {
            break;
        }
        m_pending.clear();
        m_pendingDone = 0;
        if (m_isAllFed) {
            m_feed->isComplete = true;
            m_isOver = true;
            m_timer.stop();
            break;
        }
        if (!feedNext()) {
            break;
        }
    }
    prepareNext();
}

void Song::append(const Frames &frames)
{
    m_pending.insert(m_pending.end(), frames.begin(), frames.end());
}

void Song::give(std::span<const Frame> frames)
{
    if (m_resampler) {
        append(m_resampler->convert(frames));
        m_given += std::ssize(frames);
    }
}

bool Song::feedNext()
{
    if (m_isKept) {
        // In parts of a second, so that a change of the loop is heard soon.
        const std::size_t count = std::min(m_kept.size() - m_keptPosition, static_cast<std::size_t>(m_rate));
        give(std::span(m_kept).subspan(m_keptPosition, count));
        m_keptPosition += count;
        if (m_keptPosition == m_kept.size()) {
            m_keptPosition = 0;
            m_feed->addPass(m_given * mixRate / m_rate, static_cast<double>(loopStart()) / m_rate);
        }
        return true;
    }
    if (!m_current) {
        return false;
    }

    const bool isFirst = !m_current->hasSound;
    Frames frames = m_current->read();
    if (m_current->decoder.rate() != 0 && !m_resampler) {
        const int rate = m_current->decoder.rate();
        if (rate < Resampler::lowestRate || rate > Resampler::highestRate) {
            fail(tr("The sample rate of the song is not supported."));
            return false;
        }
        m_rate = rate;
        m_channels = m_current->decoder.channels();
        m_resampler.emplace(rate);
    }
    if (frames.empty()) {
        if (!m_current->isAtEnd()) {
            return false;
        }
        m_length = m_current->position();
        m_feed->setLength(m_rate == 0 ? 0 : static_cast<double>(m_length) / m_rate);
        endPass();
        return true;
    }

    const qint64 begin = m_current->position() - std::ssize(frames);
    if (isFirst) {
        m_feed->addPass(m_given * mixRate / m_rate, static_cast<double>(begin) / m_rate);
    }
    // An end that is already behind is for the next pass.
    const qint64 end = m_options.isLooping ? loopEnd() : 0;
    const bool isLoopEnd = end > begin && end <= m_current->position();
    if (isLoopEnd) {
        frames.resize(static_cast<std::size_t>(end - begin));
    }
    keep(frames, begin);
    give(frames);
    if (isLoopEnd) {
        endPass();
    }
    return true;
}

void Song::keep(std::span<const Frame> frames, qint64 at)
{
    if (!m_options.isLooping) {
        return;
    }
    const qint64 wanted = loopStart() + std::ssize(m_kept);
    const qint64 most = keptSeconds * m_rate;
    if (std::ssize(m_kept) > most || wanted < at || wanted >= at + std::ssize(frames)) {
        return;
    }
    const std::span rest = frames.subspan(static_cast<std::size_t>(wanted - at));
    m_kept.insert(m_kept.end(), rest.begin(), rest.end());
}

void Song::endPass()
{
    if (!m_current->hasSound) {
        if (m_length == 0) {
            m_current.reset();
            fail(tr("There is no sound in the song."));
            return;
        }
        // It was to start after its end, and begins as if it had looped until there.
        beginPass(std::fmod(m_current->second(), static_cast<double>(m_length) / m_rate));
        return;
    }
    if (!m_options.isLooping) {
        if (m_resampler) {
            append(m_resampler->finish());
        }
        m_isAllFed = true;
        m_current.reset();
        return;
    }
    const qint64 end = loopEnd();
    const qint64 loopLength = (end > 0 && (m_length == 0 || end < m_length) ? end : m_length) - loopStart();
    if (loopLength > 0 && std::ssize(m_kept) == loopLength) {
        m_isKept = true;
        m_keptPosition = 0;
        m_current.reset();
        m_next.reset();
        m_feed->addPass(m_given * mixRate / m_rate, static_cast<double>(loopStart()) / m_rate);
        return;
    }
    if (m_next) {
        m_kept.clear();
        m_current = std::move(m_next);
        return;
    }
    beginPass(static_cast<double>(loopStart()) / m_rate);
}

void Song::beginPass(double second)
{
    m_kept.clear();
    m_current = open(second);
}

void Song::prepareNext()
{
    if (!m_options.isLooping || !m_current || m_isKept || m_rate == 0) {
        return;
    }
    if (!m_next) {
        const bool isShort = std::ssize(m_kept) > 0 && std::ssize(m_kept) <= keptSeconds * m_rate;
        const bool isPastStart = m_current->position() > loopStart() + openedAfterSeconds * m_rate;
        if (isShort || !isPastStart) {
            return;
        }
        m_next = open(static_cast<double>(loopStart()) / m_rate);
    }
    m_next->prepare();
}

} // namespace ao::audio

#include "moc_song.cpp"
