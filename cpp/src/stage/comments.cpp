#include "stage/comments.h"

#include "stage/scaling.h"
#include "stage/textprogress.h"

#include <algorithm>
#include <utility>

namespace ao::stage {

using std::chrono::milliseconds;

namespace {

// More than anybody can read; the oldest go first.
constexpr std::size_t mostQueued = 20;
// One whose files take longer than this is said without them.
constexpr milliseconds longestWait{5000};
// How long the text can be read once it is complete.
constexpr milliseconds readingTime{4000};

// Only what is said, for the plan of a comment.
courtroom::ChatMessage wordsOf(const courtroom::ChatMessage &message)
{
    courtroom::ChatMessage words;
    words.emote = message.emote;
    words.desk = message.desk;
    words.text = message.text;
    words.textColor = message.textColor;
    words.letterEffects = message.letterEffects;
    return words;
}

} // namespace

Comments::Comments(viewport::Viewport &viewport, const Background &background, media::MediaManager &media,
                   Sprites &sprites, Sounds &sounds, audio::Player &player, QObject *parent)
    : QObject(parent), m_viewport(viewport), m_background(background), m_media(media), m_sprites(sprites),
      m_sounds(sounds), m_audio(player)
{
    connect(&m_nextStep, &timing::Alarm::rang, this, &Comments::advance);
    connect(&m_sprites, &Sprites::changed, this, &Comments::advance, Qt::QueuedConnection);
    // The place of a wide background depends on the shape of the corner.
    connect(&m_viewport, &QQuickItem::widthChanged, this, &Comments::showPicture);
    connect(&m_viewport, &QQuickItem::heightChanged, this, &Comments::showPicture);
}

Comments::~Comments()
{
    m_audio.stop(audio::Group::CommentBlips);
}

void Comments::setOptions(const Options &options)
{
    const bool wasShown = std::exchange(m_options, options).isShown;
    if (wasShown && !options.isShown) {
        m_audio.stop(audio::Group::CommentBlips);
    }
    advance();
    Q_EMIT changed();
}

void Comments::setPaused(bool isPaused)
{
    m_isPaused = isPaused;
    m_viewport.setPaused(isPaused);
    m_soundStart
        = m_viewport.time().now() + std::chrono::duration_cast<audio::Clock::duration>(m_start - m_viewport.now());
    advance();
}

void Comments::add(const std::shared_ptr<const courtroom::ChatMessage> &message)
{
    if (m_queue.size() >= mostQueued) {
        const MessagePointer oldest = m_queue.front().message;
        m_queue.pop_front();
        Q_EMIT skipped(oldest->message());
    }
    const auto prepared = std::make_shared<PreparedMessage>(message, PreparedMessage::Extras(), m_background.assets(),
                                                            m_media, m_sprites, m_sounds);
    connect(prepared.get(), &PreparedMessage::changed, this, &Comments::advance, Qt::QueuedConnection);
    m_queue.push_back({.message = prepared, .place = m_background.at(message->position)});
    advance();
}

void Comments::followBackground()
{
    for (Queued &queued : m_queue) {
        queued.place = m_background.at(queued.message->message().position);
    }
    if (m_current != nullptr) {
        m_nextPlace = m_background.at(m_current->message().position);
    }
    advance();
}

void Comments::leave()
{
    m_audio.stop(audio::Group::CommentBlips);
    m_waitingSince.reset();
    const std::deque<Queued> dropped = std::exchange(m_queue, {});
    for (const Queued &queued : dropped) {
        Q_EMIT skipped(queued.message->message());
    }
    if (m_current == nullptr) {
        return;
    }
    m_current.reset();
    m_place.reset();
    m_nextPlace.reset();
    m_player = -1;
    m_text = {};
    advance();
    Q_EMIT textChanged();
    Q_EMIT changed();
}

void Comments::clear()
{
    m_known.clear();
    leave();
}

Comments::Time Comments::nextStart() const
{
    return m_current == nullptr ? Time(0) : m_start + m_plan.end + m_options.textStay;
}

bool Comments::isIdle() const
{
    return m_queue.empty() && m_viewport.now() >= nextStart();
}

bool Comments::isLoading() const
{
    return (m_current != nullptr && !m_current->isReady())
        || std::ranges::any_of(m_queue, [](const Queued &queued) { return !queued.message->isReady(); });
}

void Comments::advance()
{
    const Time now = m_viewport.now();
    follow(now);
    if (canBegin(now)) {
        begin(now);
        follow(now);
    }
    changePlace(now);
    showPicture();
    wakeForNext(now);
}

bool Comments::canBegin(Time now)
{
    if (m_queue.empty() || now < nextStart()) {
        m_waitingSince.reset();
        return false;
    }
    const Time since = m_waitingSince.value_or(now);
    m_waitingSince = since;
    Queued &next = m_queue.front();
    const bool hasPlace = next.place && m_background.isReady(*next.place);
    return (hasPlace && next.message->isReady()) || now >= since + longestWait;
}

void Comments::begin(Time now)
{
    m_waitingSince.reset();
    m_current = m_queue.front().message;
    m_nextPlace = m_queue.front().place;
    m_queue.pop_front();
    const courtroom::ChatMessage &message = m_current->message();
    m_plan = courtroom::planMessage(wordsOf(message), {}, std::nullopt, m_options.textSpeed);
    m_start = now;
    m_soundStart = m_viewport.time().now();
    m_sentBlips = 0;
    m_audio.stop(audio::Group::CommentBlips);

    const int player = message.group ? message.group->speaker : -1;
    if (player != m_player) {
        m_player = player;
        m_isKnown = m_known.contains(player);
        m_known.insert(player);
    }
    m_text = {
        .isVisible = !m_plan.text.text.isEmpty(), .showname = m_current->showname(), .before = {}, .text = m_plan.text};
    Q_EMIT textChanged();
    Q_EMIT changed();
    const MessagePointer begun = m_current;
    Q_EMIT began(*begun);
}

void Comments::follow(Time now)
{
    if (m_current == nullptr) {
        return;
    }
    const auto time = std::chrono::floor<milliseconds>(now - m_start);
    const qsizetype shown = lettersAt(m_plan, time);
    const bool isFinished = time >= m_plan.end;
    const bool isVisible = !m_plan.text.text.isEmpty() && time < m_plan.end + readingTime;
    if (shown != m_text.shown || isFinished != m_text.isFinished || isVisible != m_text.isVisible) {
        m_text.shown = shown;
        m_text.isFinished = isFinished;
        m_text.isVisible = isVisible;
        Q_EMIT textChanged();
    }
    const audio::SoundPointer &blip = m_current->sounds().blip;
    if (blip != nullptr && m_options.isShown) {
        m_sentBlips = sendBlips(m_plan, m_sentBlips, time, [&](milliseconds at) {
            m_audio.play(audio::Group::CommentBlips, blip, m_soundStart + at);
        });
    }
}

void Comments::changePlace(Time now)
{
    if (!m_nextPlace || !m_background.isReady(*m_nextPlace)) {
        return;
    }
    if (!m_place || m_place->picture != m_nextPlace->picture) {
        m_placeStart = now;
    }
    m_place = std::exchange(m_nextPlace, std::nullopt);
}

void Comments::addPlace(QList<viewport::Layer> &layers, SpritePointer BackgroundPlace::*picture) const
{
    if (m_place && hasPicture((*m_place).*picture)) {
        layers.append(layerOf(*m_place, (*m_place).*picture, m_viewport.size(), m_options.usualScaling));
        layers.last().start = m_placeStart;
    }
}

void Comments::showPicture()
{
    if (!isVisible()) {
        m_viewport.setLayers({});
        return;
    }
    const courtroom::ChatMessage &message = m_current->message();
    const auto moment = m_plan.at(std::chrono::floor<milliseconds>(m_viewport.now() - m_start));
    QList<viewport::Layer> layers;
    addPlace(layers, &BackgroundPlace::picture);
    const PreparedMessage::Pictures &pictures = m_current->pictures();
    const bool isTalking = moment && moment->pose == courtroom::Pose::Talking && hasPicture(pictures.talking);
    const SpritePointer &picture = isTalking ? pictures.talking : pictures.idle;
    if (hasPicture(picture)) {
        const courtroom::CharacterFile &file = m_current->speakerFile();
        layers.append({.picture = picture->picture.playing(0),
                       .start = m_start,
                       .fit = fitOf(file.isStretched(message.emote)),
                       .scaling = scalingOf(file.scaling(message.emote), m_options.usualScaling),
                       .isMirrored = message.isFlipped,
                       .look = message.look});
    }
    // As on the stage, where one who is seen from near has none.
    if (!message.zooms && (!moment || moment->hasDesk)) {
        addPlace(layers, &BackgroundPlace::desk);
    }
    m_viewport.setLayers(layers);
}

void Comments::wakeForNext(Time now)
{
    std::optional<Time> next;
    const auto wakeAt = [&next, now](Time time) {
        if (time > now) {
            next = std::min(next.value_or(time), time);
        }
    };
    if (m_current != nullptr) {
        const auto time = std::chrono::floor<milliseconds>(now - m_start);
        if (const auto step = nextTextStep(m_plan, m_sentBlips, time)) {
            wakeAt(m_start + *step);
        }
        wakeAt(m_start + m_plan.end + readingTime);
    }
    if (!m_queue.empty()) {
        wakeAt(nextStart());
        if (m_waitingSince) {
            wakeAt(*m_waitingSince + longestWait);
        }
    }
    if (next && !m_isPaused) {
        m_nextStep.start(std::chrono::ceil<milliseconds>(*next - now));
    } else {
        m_nextStep.stop();
    }
}

} // namespace ao::stage

#include "moc_comments.cpp"
