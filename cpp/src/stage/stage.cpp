#include "stage/stage.h"

#include <QFileInfo>

#include <algorithm>
#include <iterator>
#include <utility>

namespace ao::stage {

using namespace Qt::StringLiterals;
using courtroom::Pose;
using courtroom::StageMoment;
using std::chrono::milliseconds;

namespace {

// How long a text stays before the next message (stay_time), and how long a message lasts that a shout interrupts
// (objection_threshold), as in AO2-Client.
constexpr milliseconds textStay{200};
constexpr milliseconds beforeInterruption{1500};
// A message whose files take longer than this plays without them.
constexpr milliseconds longestWait{5000};
// Blips are handed to the player this long before they are heard, so that a busy moment does not delay them.
constexpr milliseconds blipLead{400};
// Messages behind the one that plays whose files are loaded.
constexpr std::size_t mostPrepared = 3;
// More than anybody can read; the oldest go first.
constexpr std::size_t mostQueued = 200;
// Additive messages could go on for ever; a text longer than this starts over.
constexpr qsizetype longestBefore = 10000;

viewport::Scaling scalingOf(courtroom::PictureScaling scaling)
{
    switch (scaling) {
    case courtroom::PictureScaling::Smooth:
        return viewport::Scaling::Smooth;
    case courtroom::PictureScaling::Pixels:
        return viewport::Scaling::Pixels;
    case courtroom::PictureScaling::Automatic:
        break;
    }
    return viewport::Scaling::Automatic;
}

viewport::Fit fitOf(bool isStretched)
{
    return isStretched ? viewport::Fit::Stretch : viewport::Fit::Height;
}

QPointF shareOf(const ao2::Offset &offset)
{
    constexpr double percent = 100;
    return {offset.x / percent, offset.y / percent};
}

bool isDialog(Pose pose)
{
    return pose == Pose::Talking || pose == Pose::Idle;
}

SpritePointer pictureOf(const PreparedMessage &message, Pose pose)
{
    const PreparedMessage::Pictures &pictures = message.pictures();
    switch (pose) {
    case Pose::Preanimation:
        return pictures.preanimation;
    case Pose::Talking:
        return pictures.talking;
    case Pose::AfterText:
        return pictures.afterText;
    case Pose::Idle:
    case Pose::Unchanged:
        break;
    }
    return pictures.idle;
}

bool hasPicture(const SpritePointer &sprite)
{
    return sprite != nullptr && !sprite->picture.isEmpty();
}

} // namespace

Stage::Stage(viewport::Viewport &viewport, media::MediaManager &media, Sprites &sprites, Sounds &sounds,
             audio::Player &player, QObject *parent)
    : QObject(parent), m_viewport(viewport), m_media(media), m_sprites(sprites), m_sounds(sounds), m_player(player)
{
    m_timer.setSingleShot(true);
    m_timer.setTimerType(Qt::PreciseTimer);
    connect(&m_timer, &QTimer::timeout, this, &Stage::advance);
    // Queued, as many frames can come at once, and a message must not go while it tells of a file.
    connect(&m_sprites, &Sprites::changed, this, &Stage::advance, Qt::QueuedConnection);
    // The place of a wide background depends on the shape of the stage.
    connect(&m_viewport, &QQuickItem::widthChanged, this, &Stage::showLayers);
    connect(&m_viewport, &QQuickItem::heightChanged, this, &Stage::showLayers);
}

Stage::~Stage()
{
    m_player.stop(audio::Group::Blips);
    m_player.stop(audio::Group::Shouts);
    m_player.stop(audio::Group::Effects);
}

void Stage::setAssets(const courtroom::AssetAddresses &assets)
{
    if (m_assets.base() == assets.base()) {
        return;
    }
    m_assets = assets;
    setBackground(m_background);
}

void Stage::setBackground(const courtroom::Background &background)
{
    m_background = background;
    if (background.position) {
        // The stage starts over.
        m_figures = {};
        m_text = {};
        Q_EMIT textChanged();
        showEvidence(std::nullopt);
        if (!background.position->isEmpty()) {
            m_position = *background.position;
        }
    }
    if (m_assets.isEmpty() || background.name.isEmpty()) {
        useBackgroundFile({});
        return;
    }
    m_backgroundFile.reset();
    m_nextScenery.reset();
    for (Queued &queued : m_queue) {
        queued.scenery.reset();
    }
    showLayers();
    m_media
        .get({.name = m_assets.backgroundFile(background.name), .otherSpellings = {}, .group = media::Group::Exact},
             media::Urgency::Now)
        .then(this, [this, name = background.name](const media::MediaResult &found) {
            if (name == m_background.name) {
                useBackgroundFile(found ? courtroom::BackgroundFile(found->bytes) : courtroom::BackgroundFile());
            }
        });
}

void Stage::useBackgroundFile(const courtroom::BackgroundFile &file)
{
    m_backgroundFile = file;
    Q_EMIT backgroundFileChanged();
    for (Queued &queued : m_queue) {
        queued.scenery.reset();
    }
    usePosition(m_position);
    prepareNext();
    advance();
}

void Stage::usePosition(const QString &position)
{
    m_position = position;
    // Otherwise it comes with the file.
    if (m_backgroundFile) {
        m_nextScenery = sceneryAt(*m_backgroundFile, position);
    }
    showLayers();
}

bool Stage::isJudge(const QString &position) const
{
    return m_backgroundFile.value_or(courtroom::BackgroundFile()).isJudge(position);
}

Stage::Scenery Stage::sceneryAt(const courtroom::BackgroundFile &file, const QString &position)
{
    QList<QUrl> names;
    if (!m_assets.isEmpty() && !m_background.name.isEmpty()) {
        const QStringList pictures = file.pictures(position);
        for (const QString &picture : pictures) {
            names.append(m_assets.backgroundPicture(m_background.name, picture));
        }
    }
    return {
        .file = file, .position = position, .picture = m_sprites.get(names, media::Group::Background), .desk = nullptr};
}

bool Stage::isReady(Scenery &scenery)
{
    if (!hasPicture(scenery.picture)) {
        return scenery.picture->isDone;
    }
    if (scenery.desk == nullptr) {
        const QString picture = QFileInfo(scenery.picture->url.path(QUrl::FullyDecoded)).completeBaseName();
        scenery.desk = m_sprites.get({m_assets.backgroundPicture(m_background.name, scenery.file.desk(picture))},
                                     media::Group::Background);
    }
    return hasPicture(scenery.desk) || scenery.desk->isDone;
}

void Stage::changeScenery()
{
    if (!m_nextScenery || !isReady(*m_nextScenery)) {
        return;
    }
    const bool isSame = m_nextScenery->picture == m_scenery.picture;
    m_nextScenery->start = isSame ? m_scenery.start : m_viewport.now();
    m_scenery = *std::exchange(m_nextScenery, std::nullopt);
}

void Stage::add(const std::shared_ptr<const courtroom::ChatMessage> &message)
{
    if (m_queue.size() >= mostQueued) {
        const auto oldest = m_queue.front().message;
        m_queue.pop_front();
        Q_EMIT skipped(*oldest);
    }
    m_queue.push_back({.message = message, .prepared = nullptr, .scenery = std::nullopt});
    prepareNext();
    advance();
}

void Stage::prepareNext()
{
    const std::size_t count = std::min(m_queue.size(), mostPrepared);
    for (std::size_t i = 0; i < count; ++i) {
        Queued &queued = m_queue.at(i);
        if (queued.prepared == nullptr) {
            queued.prepared = std::make_shared<PreparedMessage>(queued.message, m_assets, m_media, m_sprites, m_sounds);
            connect(queued.prepared.get(), &PreparedMessage::changed, this, &Stage::advance, Qt::QueuedConnection);
        }
        if (!queued.scenery && m_backgroundFile) {
            queued.scenery = sceneryAt(*m_backgroundFile, queued.message->position);
        }
    }
}

bool Stage::isNextShout() const
{
    return !m_queue.empty() && m_queue.front().message->shout != ao2::ShoutModifier::none;
}

Stage::Time Stage::nextStart() const
{
    if (!m_playing) {
        return Time(0);
    }
    const Time end = m_playing->start + m_playing->plan.end;
    const Time start = isNextShout() ? end : end + textStay;
    return m_playing->cut ? std::min(start, *m_playing->cut) : start;
}

void Stage::advance()
{
    const Time now = m_viewport.now();
    updatePlan(now);
    follow(now);
    if (beginNext(now)) {
        follow(now);
    }
    showLayers();
    wakeForNext(now);
}

bool Stage::beginNext(Time now)
{
    if (m_queue.empty() || now < nextStart()) {
        m_waitingSince.reset();
        return false;
    }
    const Time waitingSince = m_waitingSince.value_or(now);
    m_waitingSince = waitingSince;
    Queued &first = m_queue.front();
    const bool hasScenery = first.scenery && isReady(*first.scenery);
    if ((!hasScenery || !first.prepared->isReady()) && now < waitingSince + longestWait) {
        return false;
    }
    m_waitingSince.reset();
    const MessagePointer next = first.prepared;
    m_queue.pop_front();
    prepareNext();
    play(next, now);
    return true;
}

void Stage::play(const MessagePointer &message, Time now)
{
    const courtroom::ChatMessage &content = message->message();
    Playing playing{.message = message,
                    .lengths = message->lengths(),
                    .plan = planOf(*message, message->lengths()),
                    .start = now,
                    .soundStart = audio::Clock::now(),
                    .cut = std::nullopt};
    if (isNextShout()) {
        playing.cut = now + playing.plan.shoutEnd + beforeInterruption;
    }
    m_playing = playing;
    m_shownMoment.reset();

    m_player.stop(audio::Group::Blips);
    const PreparedMessage::Heard &sounds = message->sounds();
    if (content.shout != ao2::ShoutModifier::none) {
        m_player.stop(audio::Group::Effects);
        if (sounds.shout != nullptr) {
            m_player.play(audio::Group::Shouts, sounds.shout, playing.soundStart);
        }
    } else if (!content.emote.isEmpty()) {
        m_player.stopLooping(audio::Group::Effects);
    }
    if (playing.plan.sound && content.sound && sounds.message != nullptr) {
        m_player.play(audio::Group::Effects, sounds.message, playing.soundStart + *playing.plan.sound,
                      content.sound->loops);
    }

    PastText before;
    if (content.isAdditive && m_text.before.text.size() < longestBefore) {
        before = {.text = m_text.before.text + m_text.text.text, .styles = m_text.before.styles + m_text.text.styles};
    }
    showEvidence(std::nullopt);
    m_text = {.isVisible = false, .showname = message->showname(), .before = before, .text = playing.plan.text};
    Q_EMIT textChanged();
    Q_EMIT began(*message);
}

courtroom::MessagePlan Stage::planOf(const PreparedMessage &message, const courtroom::PictureLengths &lengths)
{
    const courtroom::ChatMessage &content = message.message();
    const auto textDelay
        = content.preanimation ? message.speakerFile().textDelay(content.preanimation->name) : std::nullopt;
    return courtroom::planMessage(content, lengths, textDelay, {});
}

void Stage::updatePlan(Time now)
{
    if (!m_playing || m_playing->lengths.afterText || now >= m_playing->start + m_playing->plan.end) {
        return;
    }
    const auto afterText = m_playing->message->lengths().afterText;
    if (!afterText) {
        return;
    }
    // Only what follows the text becomes different.
    m_playing->lengths.afterText = afterText;
    m_playing->plan = planOf(*m_playing->message, m_playing->lengths);
}

void Stage::follow(Time now)
{
    if (!m_playing) {
        return;
    }
    Playing &playing = *m_playing;
    const auto time = std::chrono::floor<milliseconds>(now - playing.start);
    const auto moment = playing.plan.at(time);
    if (moment && m_shownMoment != moment->time) {
        showMoment(playing, *moment);
    }
    followText(playing.plan, time);
    if (time >= playing.plan.textStart && !std::exchange(playing.hasShownEvidence, true)) {
        const courtroom::ChatMessage &message = playing.message->message();
        if (message.evidence) {
            // As in AO2-Client, away from the one who speaks.
            const bool isOnTheRight = message.position.startsWith(u"def") || message.position == u"hlp";
            showEvidence(PresentedEvidence{.index = *message.evidence, .isOnTheLeft = !isOnTheRight});
        }
    }
    sendBlips(playing, time);
}

void Stage::showMoment(const Playing &playing, const StageMoment &moment)
{
    const bool isFirst = !m_shownMoment;
    m_shownMoment = moment.time;
    m_hasDesk = moment.hasDesk;
    if (moment.pose != Pose::Unchanged) {
        Figures figures{.message = playing.message,
                        .moment = moment,
                        .start = playing.start,
                        .poseStart = playing.start + Time(moment.poseStart)};
        figures.poseStart = poseStartOf(m_figures, figures);
        m_figures = figures;
    }
    if (isFirst) {
        usePosition(playing.message->message().position);
    }
    if (m_text.isVisible != moment.hasChatbox) {
        m_text.isVisible = moment.hasChatbox;
        Q_EMIT textChanged();
    }
}

// Someone who begins or stops to talk goes on with the frame they are at, if both pictures have as many
// (animationlayer.cpp, synchronize_frame).
Stage::Time Stage::poseStartOf(const Figures &before, const Figures &after) const
{
    if (before.message == nullptr || !isDialog(before.moment.pose) || !isDialog(after.moment.pose)) {
        return after.poseStart;
    }
    const courtroom::ChatMessage &last = before.message->message();
    const courtroom::ChatMessage &next = after.message->message();
    const SpritePointer one = pictureOf(*before.message, before.moment.pose);
    const SpritePointer other = pictureOf(*after.message, after.moment.pose);
    const bool goesOn = last.character == next.character && last.emote == next.emote && hasPicture(one)
        && hasPicture(other) && one->picture.size() == other->picture.size();
    return goesOn ? before.poseStart : after.poseStart;
}

void Stage::followText(const courtroom::MessagePlan &plan, milliseconds time)
{
    const auto next = std::ranges::upper_bound(plan.text.letters, time - plan.textStart, {}, &courtroom::Letter::time);
    const qsizetype shown = next == plan.text.letters.begin() ? 0 : std::prev(next)->end;
    const bool isFinished = time >= plan.end;
    if (shown != m_text.shown || isFinished != m_text.isFinished) {
        m_text.shown = shown;
        m_text.isFinished = isFinished;
        Q_EMIT textChanged();
    }
}

void Stage::showEvidence(const std::optional<PresentedEvidence> &evidence)
{
    if (evidence || m_evidence) {
        m_evidence = evidence;
        Q_EMIT evidenceChanged();
    }
}

void Stage::sendBlips(Playing &playing, milliseconds time)
{
    const courtroom::MessagePlan &plan = playing.plan;
    const audio::SoundPointer &blip = playing.message->sounds().blip;
    if (blip == nullptr) {
        return;
    }
    while (playing.sentBlips < plan.text.blips.size()) {
        const milliseconds at = plan.textStart + plan.text.blips.at(playing.sentBlips);
        if (at > time + blipLead) {
            return;
        }
        m_player.play(audio::Group::Blips, blip, playing.soundStart + at);
        ++playing.sentBlips;
    }
}

void Stage::wakeForNext(Time now)
{
    std::optional<Time> next;
    const auto wakeAt = [&next, now](Time time) {
        if (time > now) {
            next = std::min(next.value_or(time), time);
        }
    };
    if (m_playing) {
        const courtroom::MessagePlan &plan = m_playing->plan;
        const Time start = m_playing->start;
        const auto time = std::chrono::floor<milliseconds>(now - start);
        const auto moment = std::ranges::upper_bound(plan.moments, time, {}, &StageMoment::time);
        if (moment != plan.moments.end()) {
            wakeAt(start + moment->time);
        }
        const auto letter
            = std::ranges::upper_bound(plan.text.letters, time - plan.textStart, {}, &courtroom::Letter::time);
        if (letter != plan.text.letters.end()) {
            wakeAt(start + plan.textStart + letter->time);
        }
        if (m_playing->sentBlips < plan.text.blips.size()) {
            wakeAt(start + plan.textStart + plan.text.blips.at(m_playing->sentBlips) - blipLead);
        }
        wakeAt(start + plan.textStart);
        wakeAt(start + plan.end);
    }
    if (!m_queue.empty()) {
        wakeAt(nextStart());
        if (m_waitingSince) {
            wakeAt(*m_waitingSince + longestWait);
        }
    }
    if (next) {
        // Never early, or it would wake twice.
        m_timer.start(std::chrono::ceil<milliseconds>(*next - now));
    } else {
        m_timer.stop();
    }
}

void Stage::showLayers()
{
    changeScenery();
    QList<viewport::Layer> shown = layers(m_figures);
    if (m_playing && !m_shownMoment && hasPicture(m_playing->message->pictures().shout)) {
        shown.append({.picture = m_playing->message->pictures().shout->picture.playing(1), .start = m_playing->start});
    }
    m_viewport.setLayers(shown);

    // What is known to come next.
    QList<viewport::Layer> following;
    if (m_playing) {
        const std::optional<milliseconds> last = m_shownMoment;
        const auto next = last ? std::ranges::upper_bound(m_playing->plan.moments, *last, {}, &StageMoment::time)
                               : m_playing->plan.moments.begin();
        if (next != m_playing->plan.moments.end() && next->pose != Pose::Unchanged) {
            following = layers({.message = m_playing->message,
                                .moment = *next,
                                .start = m_playing->start,
                                .poseStart = m_playing->start});
        }
    }
    m_viewport.setNextLayers(following);
}

QList<viewport::Layer> Stage::layers(const Figures &figures) const
{
    QList<viewport::Layer> layers;
    addScenery(layers, m_scenery.picture);
    addFigures(layers, figures);
    if (m_hasDesk) {
        addScenery(layers, m_scenery.desk);
    }
    return layers;
}

void Stage::addScenery(QList<viewport::Layer> &layers, const SpritePointer &picture) const
{
    if (!hasPicture(picture)) {
        return;
    }
    viewport::Layer layer{.picture = picture->picture.playing(0),
                          .start = m_scenery.start,
                          .fit = fitOf(m_scenery.file.isStretched()),
                          .scaling = scalingOf(m_scenery.file.scaling())};
    const auto origin = m_scenery.file.origin(m_scenery.position);
    const QSizeF size = m_scenery.picture->picture.image(0).size();
    if (origin && !size.isEmpty() && m_viewport.width() > 0) {
        // Brings that part of a wide picture to the middle of the stage.
        const double fromMiddle = (size.width() / 2) - *origin;
        layer.offset.setX(fromMiddle * m_viewport.height() / size.height() / m_viewport.width());
    }
    layers.append(layer);
}

void Stage::addFigures(QList<viewport::Layer> &layers, const Figures &figures) const
{
    if (figures.message == nullptr) {
        return;
    }
    const courtroom::ChatMessage &message = figures.message->message();
    const PreparedMessage::Pictures &pictures = figures.message->pictures();
    const StageMoment &moment = figures.moment;
    if (moment.hasSpeedLines && hasPicture(pictures.speedLines)) {
        layers.append({.picture = pictures.speedLines->picture.playing(0), .start = figures.poseStart});
    }

    const bool playsOnce = !isDialog(moment.pose);
    SpritePointer picture = pictureOf(*figures.message, moment.pose);
    // One that is still on its way.
    if (!hasPicture(picture)) {
        picture = pictures.idle;
    }
    const auto addSpeaker = [&] {
        if (hasPicture(picture)) {
            const courtroom::CharacterFile &file = figures.message->speakerFile();
            const QString name = moment.pose == Pose::Preanimation && message.preanimation ? message.preanimation->name
                                                                                           : message.emote;
            layers.append({.picture = picture->picture.playing(playsOnce ? 1 : 0),
                           .start = figures.poseStart,
                           .fit = fitOf(file.isStretched(name)),
                           .scaling = scalingOf(file.scaling(name)),
                           .offset = shareOf(moment.offset),
                           .isMirrored = message.isFlipped,
                           .look = message.look});
        }
    };
    const auto addPartner = [&] {
        if (moment.hasPartner && message.partner && hasPicture(pictures.partner)) {
            const courtroom::CharacterFile &file = figures.message->partnerFile();
            layers.append({.picture = pictures.partner->picture.playing(0),
                           .start = figures.start,
                           .fit = fitOf(file.isStretched(message.partner->emote)),
                           .scaling = scalingOf(file.scaling(message.partner->emote)),
                           .offset = shareOf(message.partner->offset),
                           .isMirrored = message.partner->isFlipped,
                           .look = message.partner->look});
        }
    };
    if (message.partner && !message.partner->isSpeakerInFront) {
        addSpeaker();
        addPartner();
    } else {
        addPartner();
        addSpeaker();
    }
}

} // namespace ao::stage

#include "moc_stage.cpp"
