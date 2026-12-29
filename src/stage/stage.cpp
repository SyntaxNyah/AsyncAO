// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "stage/stage.h"

#include "stage/figurelayer.h"
#include "stage/scaling.h"
#include "stage/textprogress.h"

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
constexpr milliseconds beforeInterruption{1500};
// A message whose files take longer than this plays without them.
constexpr milliseconds longestWait{5000};
// Messages behind the one that plays whose files are loaded.
constexpr std::size_t mostPrepared = 3;
// More than anybody can read; the oldest go first.
constexpr std::size_t mostQueued = 200;
// How long the camera takes from one member of a pair group to the next.
constexpr images::Time cameraTime{600};
// Additive messages could go on for ever; a text longer than this starts over.
constexpr qsizetype longestBefore = 10000;

QPointF shareOf(const ao2::Offset &offset)
{
    constexpr double percent = 100;
    return {offset.x / percent, offset.y / percent};
}

// A court seen from the bench: the defence is on the left.
const QStringList &placesInCourt()
{
    static const QStringList places{u"hld"_s, u"def"_s, u"wit"_s, u"pro"_s, u"hlp"_s};
    return places;
}

// Everything between those who are in a wide court.
QStringList sidesOf(const courtroom::ChatMessage &message)
{
    const QStringList &places = placesInCourt();
    const qsizetype speakerIndex = places.indexOf(message.position);
    if (!message.group || message.group->layout != courtroom::PairLayout::Wide || speakerIndex < 0) {
        return {};
    }
    qsizetype first = speakerIndex;
    qsizetype last = speakerIndex;
    for (const courtroom::PairScene::Figure &figure : message.group->figures) {
        if (const qsizetype index = places.indexOf(figure.position); index >= 0) {
            first = std::min(first, index);
            last = std::max(last, index);
        }
    }
    QStringList sides = places.sliced(first, last - first + 1);
    sides.removeAll(message.position);
    return sides;
}

bool hasCamera(const courtroom::ChatMessage &message)
{
    using enum courtroom::PairLayout;
    return message.group && (message.group->layout == Follow || message.group->layout == Wide);
}

constexpr bool isDialog(Pose pose)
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

// The name that frame effects have for it: the one of its file in the character's folder.
QString nameOf(const SpritePointer &sprite)
{
    // characters/<name>/ comes before it.
    constexpr int partsOfFolder = 2;
    const QString path = sprite->url.path(QUrl::FullyDecoded);
    const qsizetype folder = path.lastIndexOf(u"characters/"_s);
    const QString name = path.sliced(std::max<qsizetype>(folder, 0)).section(u'/', partsOfFolder);
    return name.first(std::max<qsizetype>(name.lastIndexOf(u'.'), 0));
}

} // namespace

Stage::Stage(Viewports &viewports, media::MediaManager &media, Sprites &sprites, Sounds &sounds,
             audio::AudioPlayer &player, QObject *parent)
    : QObject(parent), m_viewport(viewports.scene), m_overChatbox(viewports.overChatbox), m_sticker(viewports.sticker),
      m_media(media), m_sprites(sprites), m_sounds(sounds), m_player(player), m_background(sprites),
      m_comments(viewports.comment, m_background, media, sprites, sounds, player)
{
    connect(&m_comments, &Comments::began, this, &Stage::began);
    connect(&m_comments, &Comments::skipped, this, &Stage::skipped);
    connect(&m_nextStep, &timing::Alarm::rang, this, &Stage::advance);
    // Queued, as many frames can come at once, and a message must not go while it tells of a file.
    connect(&m_sprites, &Sprites::changed, this, &Stage::advance, Qt::QueuedConnection);
    connect(&m_sprites, &Sprites::missingPictureChanged, this, &Stage::showLayers);
    // The place of a wide background depends on the shape of the stage.
    connect(&m_viewport, &QQuickItem::widthChanged, this, &Stage::showLayers);
    connect(&m_viewport, &QQuickItem::heightChanged, this, &Stage::showLayers);
}

Stage::~Stage()
{
    stopPlaying();
}

// Its picture stays until something else is shown.
void Stage::stopPlaying()
{
    m_player.stop(audio::Group::Blips);
    m_player.stop(audio::Group::Shouts);
    m_player.stop(audio::Group::Effects);
    m_queue.clear();
    m_waitingSince.reset();
    m_playing.reset();
}

void Stage::skip(const Queued &queued)
{
    Q_EMIT skipped(*queued.message);
    for (const auto &comment : queued.comments) {
        Q_EMIT skipped(*comment);
    }
}

void Stage::clear()
{
    const std::deque<Queued> dropped = m_queue;
    stopPlaying();
    for (const Queued &queued : dropped) {
        skip(queued);
    }
    m_newest.reset();
    m_comments.clear();
    m_figures = {};
    m_camera.reset();
    m_shownMoment.reset();
    m_effects.clear();
    m_text = {};
    Q_EMIT textChanged();
    showEvidence(std::nullopt);
    advance();
}

void Stage::jumpTo(const std::shared_ptr<const courtroom::ChatMessage> &message, milliseconds played,
                   const PastText &before)
{
    stopPlaying();
    m_comments.clear();
    m_newest = message;
    m_queue.push_back({.message = message,
                       .prepared = nullptr,
                       .scenery = std::nullopt,
                       .jump = Jump{.played = Time(played), .before = before}});
    prepareNext();
    advance();
}

void Stage::setPaused(bool isPaused)
{
    if (std::exchange(m_isPaused, isPaused) == isPaused) {
        return;
    }
    for (viewport::Viewport *viewport : {&m_viewport, &m_overChatbox, &m_sticker}) {
        viewport->setPaused(isPaused);
    }
    m_player.setPaused(isPaused);
    m_comments.setPaused(isPaused);
    if (m_playing) {
        m_playing->soundStart = soundTimeOf(m_playing->start);
    }
    advance();
}

bool Stage::isIdle() const
{
    return m_queue.empty() && m_viewport.now() >= nextStart() && m_comments.isIdle();
}

bool Stage::isRightTaken() const
{
    // The stage may still be on its way there.
    const bool hasSpeaker = m_playing && !m_playing->message->message().emote.isEmpty();
    const QString &position = hasSpeaker ? m_playing->message->message().position : m_position;
    return position.startsWith(u"pro") || position == u"hld";
}

bool Stage::isLoading() const
{
    const auto waits = [](const MessagePointer &message) { return message != nullptr && !message->isReady(); };
    return !m_background.file() || m_comments.isLoading() || (m_playing && waits(m_playing->message))
        || std::ranges::any_of(m_queue, waits, &Queued::prepared);
}

audio::Clock::time_point Stage::soundTimeOf(Time moment) const
{
    return time().now() + std::chrono::duration_cast<audio::Clock::duration>(moment - m_viewport.now());
}

void Stage::setOptions(const StageOptions &options)
{
    const bool scalesAnew = options.usualScaling != m_options.usualScaling;
    m_options = options;
    m_comments.setOptions({.isShown = options.comments,
                           .usualScaling = options.usualScaling,
                           .textSpeed = options.textSpeed,
                           .textStay = options.textStay});
    if (scalesAnew) {
        showLayers();
    }
}

void Stage::setAssets(const courtroom::AssetAddresses &assets)
{
    if (m_background.assets().base() == assets.base()) {
        return;
    }
    m_background.setAssets(assets);
    loadBackground(m_background.name());
}

void Stage::setBackground(const courtroom::AreaBackground &background)
{
    if (background.position) {
        // The stage starts over.
        m_figures = {};
        m_camera.reset();
        m_sides.clear();
        m_comments.clear();
        m_effects.clear();
        m_text = {};
        Q_EMIT textChanged();
        showEvidence(std::nullopt);
        if (!background.position->isEmpty()) {
            m_position = *background.position;
        }
    }
    loadBackground(background.name);
}

void Stage::loadBackground(const QString &name)
{
    m_background.setName(name);
    if (m_background.assets().isEmpty() || name.isEmpty()) {
        useBackgroundFile({});
        return;
    }
    m_nextScenery.reset();
    for (Queued &queued : m_queue) {
        queued.scenery.reset();
    }
    showLayers();
    m_media.get({.name = m_background.assets().backgroundFile(name)}, media::Urgency::Now)
        .then(this, [this, name](const media::MediaResult &found) {
            if (name == m_background.name()) {
                useBackgroundFile(found ? courtroom::BackgroundFile(found->bytes) : courtroom::BackgroundFile());
            }
        });
}

void Stage::useBackgroundFile(const courtroom::BackgroundFile &file)
{
    m_background.setFile(file);
    m_comments.onBackgroundChanged();
    Q_EMIT backgroundFileChanged();
    for (Queued &queued : m_queue) {
        queued.scenery.reset();
    }
    usePosition(m_position, m_sides);
    prepareNext();
    advance();
}

void Stage::usePosition(const QString &position, const QStringList &sides)
{
    m_position = position;
    m_sides = sides;
    // Otherwise it comes with the file.
    if (auto scenery = sceneryAt(position, sides)) {
        m_nextScenery = std::move(scenery);
    }
    showLayers();
}

std::optional<Stage::Scenery> Stage::sceneryAt(const QString &position, const QStringList &sides) const
{
    const auto view = m_background.at(position);
    if (!view) {
        return std::nullopt;
    }
    Scenery scenery{.view = *view};
    // A picture of the whole court has them already.
    if (!view->file.origin(position)) {
        for (const QString &side : sides) {
            if (const auto beside = m_background.at(side)) {
                scenery.sides.append(*beside);
            }
        }
    }
    return scenery;
}

bool Stage::isReady(Scenery &scenery) const
{
    bool areReady = m_background.isReady(scenery.view);
    // All of them are asked for at once.
    for (BackgroundView &side : scenery.sides) {
        areReady = m_background.isReady(side) && areReady;
    }
    return areReady;
}

void Stage::changeScenery()
{
    if (!m_nextScenery) {
        return;
    }
    Scenery next = *m_nextScenery;
    if (!isReady(next)) {
        m_nextScenery = std::move(next);
        return;
    }
    next.start = next.view.picture == m_scenery.view.picture ? m_scenery.start : m_viewport.now();
    m_scenery = std::move(next);
    m_nextScenery.reset();
    Q_EMIT sceneryChanged();
}

QList<viewport::Layer> Stage::background() const
{
    QList<viewport::Layer> layers;
    addScenery(layers, m_scenery.view, m_scenery.view.picture);
    return layers;
}

QList<viewport::Layer> Stage::desk() const
{
    QList<viewport::Layer> layers;
    if (m_hasDesk) {
        addScenery(layers, m_scenery.view, m_scenery.view.desk);
    }
    return layers;
}

int Stage::stageHolder() const
{
    if (m_remainingMember && m_remainingMember->message == m_newest) {
        return m_remainingMember->member;
    }
    return m_newest != nullptr && m_newest->group ? m_newest->group->speaker : -1;
}

void Stage::giveStageTo(int member)
{
    if (m_newest != nullptr && m_newest->group && m_newest->group->has(member)) {
        m_remainingMember
            = RemainingMember{.message = m_newest, .member = member, .isSpeaker = m_newest->group->speaker == member};
        showLayers();
    }
}

bool Stage::isForCorner(const courtroom::ChatMessage &message)
{
    if (!message.group || !message.group->isComment() || m_newest == nullptr) {
        return false;
    }
    const courtroom::PairScene &group = *message.group;
    if (const auto &last = m_newest->group) {
        // Only members are told when the others begin to comment.
        if (last->layout != group.layout || last->focus != group.focus) {
            giveStageTo(group.focus);
        }
        // Nobody comments on what somebody outside of the group says.
        return stageHolder() == group.focus;
    }
    // It can be from before the group.
    const courtroom::PairScene::Figure *focus = group.figureOf(group.focus);
    const bool isOfFocus = focus != nullptr && m_newest->character == focus->folder;
    if (!isOfFocus && m_newest->character != message.character) {
        return stageHolder() == group.focus;
    }
    m_remainingMember = RemainingMember{.message = m_newest, .member = group.focus, .isSpeaker = isOfFocus};
    showLayers();
    return true;
}

void Stage::add(const std::shared_ptr<const courtroom::ChatMessage> &message)
{
    if (isForCorner(*message)) {
        // Not before what it is about.
        if (m_queue.empty()) {
            m_comments.add(message);
        } else {
            m_queue.back().comments.append(message);
        }
        return;
    }
    if (m_queue.size() >= mostQueued) {
        const Queued oldest = m_queue.front();
        m_queue.pop_front();
        skip(oldest);
    }
    m_newest = message;
    m_queue.push_back({.message = message, .prepared = nullptr, .scenery = std::nullopt, .jump = std::nullopt});
    prepareNext();
    advance();
}

void Stage::prepareNext()
{
    const std::size_t count = std::min(m_queue.size(), mostPrepared);
    for (std::size_t i = 0; i < count; ++i) {
        Queued &queued = m_queue.at(i);
        if (queued.prepared == nullptr) {
            queued.prepared = std::make_shared<PreparedMessage>(
                queued.message,
                PreparedMessage::Extras{.chatbox = m_options.ownChatboxes, .sticker = m_options.stickers},
                m_background.assets(), m_media, m_sprites, m_sounds);
            connect(queued.prepared.get(), &PreparedMessage::changed, this, &Stage::advance, Qt::QueuedConnection);
        }
        if (!queued.scenery) {
            queued.scenery = sceneryAt(queued.message->position, sidesOf(*queued.message));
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
    if (m_options.textStay == milliseconds(0)) {
        return m_playing->start;
    }
    const Time end = m_playing->start + m_playing->plan.end;
    const Time start = isNextShout() ? end : end + m_options.textStay;
    return m_playing->cut ? std::min(start, *m_playing->cut) : start;
}

void Stage::advance()
{
    const Time now = m_viewport.now();
    updatePlan(now);
    updatePlayback(now);
    if (beginNext(now)) {
        updatePlayback(now);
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
    const std::optional<Jump> jump = first.jump;
    const auto comments = first.comments;
    m_queue.pop_front();
    prepareNext();
    play(next, now, jump);
    for (const auto &comment : comments) {
        m_comments.add(comment);
    }
    return true;
}

std::optional<milliseconds> Stage::slideTimeOf(const courtroom::ChatMessage &message) const
{
    if (!m_options.slides || !message.slides || message.zooms || message.emote.isEmpty() || !m_background.file()
        || m_camera || hasCamera(message)) {
        return std::nullopt;
    }
    return m_background.file()->slideTime(m_position, message.position);
}

void Stage::play(const MessagePointer &message, Time now, const std::optional<Jump> &jump)
{
    const courtroom::ChatMessage &content = message->message();
    const Time start = jump ? now - jump->played : now;
    if (jump) {
        m_figures = {};
        m_text = {};
        m_text.before = jump->before;
    }
    Playing playing{.message = message,
                    .lengths = message->lengths(),
                    .textSpeed = m_options.textSpeed,
                    .plan = planOf(*message, message->lengths(), m_options.textSpeed, slideTimeOf(content)),
                    .start = start,
                    .soundStart = soundTimeOf(start),
                    .shownSince = now,
                    .cut = std::nullopt};
    if (isNextShout()) {
        playing.cut = start + playing.plan.shoutEnd + beforeInterruption;
    }
    m_playing = playing;
    m_shownMoment.reset();
    m_effects.clear();

    if (!content.group || content.group->layout != courtroom::PairLayout::Commentary
        || content.group->speaker == m_comments.player()) {
        m_comments.emptyCorner();
    }
    m_player.stop(audio::Group::Blips);
    const PreparedMessage::SoundSet &sounds = message->sounds();
    if (content.shout != ao2::ShoutModifier::none) {
        m_player.stop(audio::Group::Effects);
        if (sounds.shout != nullptr && !playing.isPast(milliseconds(0))) {
            m_player.play(audio::Group::Shouts, sounds.shout, playing.soundStart);
        }
    } else if (!content.emote.isEmpty()) {
        m_player.stopLooping(audio::Group::Effects);
    }
    if (playing.plan.sound && content.sound && sounds.message != nullptr && !playing.isPast(*playing.plan.sound)) {
        m_player.play(audio::Group::Effects, sounds.message, playing.soundStart + *playing.plan.sound,
                      content.sound->loops);
    }
    if (sounds.effect != nullptr && !playing.isPast(playing.plan.textStart)) {
        m_player.play(audio::Group::Effects, sounds.effect, playing.soundStart + playing.plan.textStart);
    }

    PastText before;
    if (content.isAdditive && m_text.before.text.size() < longestBefore) {
        before = {.text = m_text.before.text + m_text.text.text, .styles = m_text.before.styles + m_text.text.styles};
    }
    showEvidence(std::nullopt);
    m_text = {.isVisible = false,
              .showname = message->showname(),
              .chatbox = message->chatbox(),
              .before = before,
              .text = playing.plan.text};
    Q_EMIT textChanged();
    Q_EMIT began(*message);
}

courtroom::MessagePlan Stage::planOf(const PreparedMessage &message, const courtroom::PictureLengths &lengths,
                                     const courtroom::TextSpeed &textSpeed, std::optional<milliseconds> slideTime)
{
    const courtroom::ChatMessage &content = message.message();
    const auto textDelay
        = content.preanimation ? message.speakerFile().textDelay(content.preanimation->name) : std::nullopt;
    return courtroom::planMessage(content, lengths, textDelay, textSpeed, slideTime);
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
    const auto &slide = m_playing->plan.slide;
    m_playing->plan = planOf(*m_playing->message, m_playing->lengths, m_playing->textSpeed,
                             slide ? std::optional(slide->length) : std::nullopt);
}

void Stage::updatePlayback(Time now)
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
    updateEffects(playing, time, now);
    runFrameEvents(playing, now);
    updateText(playing.plan, time);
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
        const Time ownStart = figures.poseStart;
        figures.poseStart = poseStartOf(m_figures, figures);
        // A pose that goes on from the one before begins with the frame it is at.
        if (const SpritePointer picture = pictureOf(*figures.message, moment.pose);
            figures.poseStart != ownStart && hasPicture(picture)) {
            const Time shown = ownStart - figures.poseStart;
            const images::Animation loop = picture->picture.playing(0);
            const Time next = loop.nextStartOf(loop.frameAt(shown), shown).value_or(shown);
            figures.seenFrames = next > shown ? std::max(next - loop.length(), Time(0)) : shown;
        }
        m_figures = figures;
    }
    if (isFirst) {
        moveCamera(playing.message->message(), m_viewport.now());
        usePosition(playing.message->message().position, sidesOf(playing.message->message()));
    }
    if (m_text.isVisible != moment.hasChatbox) {
        m_text.isVisible = moment.hasChatbox;
        m_stickerStart = m_sticker.now();
        Q_EMIT textChanged();
    }
}

// Someone who begins or stops to talk goes on with the frame they are at, if both pictures have as many
// (animationlayer.cpp, synchronize_frame).
Stage::Time Stage::poseStartOf(const Figures &before, const Figures &after)
{
    if (before.message == nullptr || !isDialog(before.moment.pose) || !isDialog(after.moment.pose)) {
        return after.poseStart;
    }
    const courtroom::ChatMessage &last = before.message->message();
    const courtroom::ChatMessage &next = after.message->message();
    const SpritePointer previousPicture = pictureOf(*before.message, before.moment.pose);
    const SpritePointer other = pictureOf(*after.message, after.moment.pose);
    const bool goesOn = last.character == next.character && last.emote == next.emote && hasPicture(previousPicture)
        && hasPicture(other) && previousPicture->picture.size() == other->picture.size();
    return goesOn ? before.poseStart : after.poseStart;
}

void Stage::shake(Time now)
{
    if (m_options.shakes) {
        m_effects.shake(now);
    }
}

void Stage::flash(const PreparedMessage &message, Time now)
{
    if (!m_options.effects) {
        return;
    }
    if (hasPicture(message.flash().picture)) {
        m_effects.show(message.flash(), message.message().isFlipped, offsetOfSpeaker(message.message()),
                       m_options.usualScaling, now);
    } else {
        m_effects.flash();
        Q_EMIT effectsChanged();
    }
}

void Stage::updateEffects(Playing &playing, milliseconds time, Time now)
{
    const courtroom::MessagePlan &plan = playing.plan;
    const PreparedMessage &message = *playing.message;
    const std::optional<ao2::Effect> &effect = message.message().effect;
    if (effect && m_options.effects && time >= plan.textStart && !std::exchange(playing.hasShownEffect, true)
        && !playing.isPast(plan.textStart)) {
        const bool isFlash = effect->name.compare(u"realization", Qt::CaseInsensitive) == 0;
        m_effects.show(message.effect(), message.message().isFlipped, offsetOfSpeaker(message.message()),
                       m_options.usualScaling, now);
        if (isFlash && !hasPicture(message.effect().picture)) {
            m_effects.flash();
            Q_EMIT effectsChanged();
        }
    }
    while (playing.shownEffects < plan.effects.size() && plan.effects.at(playing.shownEffects).time <= time) {
        const courtroom::TimedEffect &next = plan.effects.at(playing.shownEffects);
        if (playing.isPast(next.time)) {
            // Nobody has seen it.
        } else if (next.effect == courtroom::TextEffect::Shake) {
            shake(now);
        } else {
            flash(message, now);
        }
        ++playing.shownEffects;
    }
}

void Stage::forEachFrameEvent(const std::function<void(const courtroom::FrameEvent &, Time)> &use) const
{
    if (!m_options.frameEffects || !m_playing || m_figures.message != m_playing->message) {
        return;
    }
    const QList<courtroom::FrameEvent> &events = m_figures.message->frameEvents();
    const Pose pose = m_figures.moment.pose;
    const SpritePointer picture = events.isEmpty() ? nullptr : pictureOf(*m_figures.message, pose);
    if (!hasPicture(picture)) {
        return;
    }
    const QString name = nameOf(picture);
    const images::Animation shown = picture->picture.playing(isDialog(pose) ? 0 : 1);
    for (const courtroom::FrameEvent &event : events) {
        if (event.picture.compare(name, Qt::CaseInsensitive) != 0) {
            continue;
        }
        if (const auto start = shown.nextStartOf(event.frame, m_figures.seenFrames)) {
            use(event, m_figures.poseStart + *start);
        }
    }
}

// AO2-Client's notifyFrameEffect (animationlayer.cpp): each time the frame shows, also when the picture loops.
void Stage::runFrameEvents(const Playing &playing, Time now)
{
    forEachFrameEvent([&](const courtroom::FrameEvent &event, Time start) {
        if (start > now || start < playing.shownSince) {
            return;
        }
        switch (event.kind) {
        case courtroom::FrameEvent::Kind::Shake:
            shake(now);
            break;
        case courtroom::FrameEvent::Kind::Flash:
            flash(*playing.message, now);
            break;
        case courtroom::FrameEvent::Kind::Sound:
            if (const auto sound = playing.message->frameSound(event.sound)) {
                m_player.play(audio::Group::Effects, sound);
            }
            break;
        }
    });
    // Just behind now, so that nothing of this moment comes twice.
    constexpr Time moment{0.001};
    m_figures.seenFrames = std::max(m_figures.seenFrames, now - m_figures.poseStart + moment);
}

void Stage::updateText(const courtroom::MessagePlan &plan, milliseconds time)
{
    const qsizetype shown = lettersAt(plan, time);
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
    const audio::SoundPointer &blip = playing.message->sounds().blip;
    if (blip == nullptr) {
        return;
    }
    playing.sentBlips = stage::sendBlips(playing.plan, playing.sentBlips, time, [&](milliseconds at) {
        if (!playing.isPast(at)) {
            m_player.play(audio::Group::Blips, blip, playing.soundStart + at);
        }
    });
}

void Stage::wakeForNext(Time now)
{
    if (m_isPaused) {
        m_nextStep.stop();
        return;
    }
    timing::NextMoment next(now);
    if (m_playing) {
        const courtroom::MessagePlan &plan = m_playing->plan;
        const Time start = m_playing->start;
        const auto time = std::chrono::floor<milliseconds>(now - start);
        const auto moment = std::ranges::upper_bound(plan.moments, time, {}, &StageMoment::time);
        if (moment != plan.moments.end()) {
            next.add(start + moment->time);
        }
        if (const auto step = nextTextStep(plan, m_playing->sentBlips, time)) {
            next.add(start + *step);
        }
        next.add(start + plan.shoutEnd);
        if (m_playing->shownEffects < plan.effects.size()) {
            next.add(start + plan.effects.at(m_playing->shownEffects).time);
        }
        forEachFrameEvent([&](const courtroom::FrameEvent &, Time event) { next.add(event); });
    }
    if (const auto end = m_effects.nextEnd(now)) {
        next.add(*end);
    }
    if (!m_queue.empty()) {
        next.add(nextStart());
        if (m_waitingSince) {
            next.add(*m_waitingSince + longestWait);
        }
    }
    next.set(m_nextStep);
}

void Stage::showLayers()
{
    changeScenery();
    const Time now = m_viewport.now();
    const bool isBeforeStage = m_playing && !m_shownMoment;
    const auto slide
        = isBeforeStage && now >= m_playing->start + m_playing->plan.shoutEnd ? m_playing->plan.slide : std::nullopt;
    QList<viewport::Layer> shown = m_playing && slide ? slidingLayers(*m_playing, *slide) : layers(m_figures);
    shown += m_effects.layers(courtroom::EffectLook::Layer::OverStage, now);
    if (isBeforeStage && !slide && hasPicture(m_playing->message->pictures().shout)) {
        shown.append({.picture = m_playing->message->pictures().shout->picture.playing(1), .start = m_playing->start});
    }
    m_viewport.setLayers(shown);

    const bool hadEffect = hasEffectOverChatbox();
    QList<viewport::Layer> front = m_effects.layers(courtroom::EffectLook::Layer::OverChatbox, now);
    for (viewport::Layer &layer : front) {
        // Each viewport has a clock of its own.
        layer.start += m_overChatbox.now() - now;
    }
    if (hadEffect || !front.isEmpty()) {
        m_overChatbox.setLayers(front);
    }
    const bool hadSticker = hasSticker();
    m_sticker.setLayers(stickerLayers());
    const bool wasShaking = std::exchange(m_isShaking, m_effects.isShaking(now));
    if (wasShaking != m_isShaking || hadEffect != hasEffectOverChatbox() || hadSticker != hasSticker()) {
        Q_EMIT effectsChanged();
    }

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
    if (m_playing && !m_playing->hasShownEffect) {
        for (const SpritePointer &picture :
             {m_playing->message->effect().picture, m_playing->message->flash().picture}) {
            if (hasPicture(picture)) {
                following.append({.picture = picture->picture});
            }
        }
    }
    m_viewport.setNextLayers(following);
}

QList<viewport::Layer> Stage::layers(const Figures &figures) const
{
    QList<viewport::Layer> layers;
    addSides(layers, &BackgroundView::picture);
    addScenery(layers, m_scenery.view, m_scenery.view.picture);
    addFigures(layers, figures);
    layers += m_effects.layers(courtroom::EffectLook::Layer::BehindDesk, m_viewport.now());
    addSides(layers, &BackgroundView::desk);
    if (m_hasDesk) {
        addScenery(layers, m_scenery.view, m_scenery.view.desk);
    }
    return layers;
}

// AO2-Client's do_transition (courtroom.cpp): the wide background moves under the stage, with both speakers at their
// places on it, as still as in the first frame of their idle pictures.
QList<viewport::Layer> Stage::slidingLayers(const Playing &playing, const courtroom::MessagePlan::Slide &slide) const
{
    const courtroom::ChatMessage &next = playing.message->message();
    const double distance = shiftTo(next.position) - shiftTo(m_scenery.view.position);
    const Time start = playing.start + slide.start;
    const Time length = slide.length;
    const auto addStill = [&](QList<viewport::Layer> &layers, const MessagePointer &message, double from, double to) {
        if (message == nullptr) {
            return;
        }
        const courtroom::ChatMessage &content = message->message();
        const Figures still{.message = message,
                            .moment = {.pose = Pose::Idle, .offset = content.offset, .hasPartner = true},
                            .start = playing.start,
                            .poseStart = playing.start};
        QList<viewport::Layer> figures;
        addFigures(figures, still);
        for (viewport::Layer &layer : figures) {
            const QPointF place = layer.offset;
            layer.picture = layer.picture.atStart();
            layer.offset = place + QPointF(to, 0);
            layer.slide = {.from = place + QPointF(from, 0), .start = start, .length = length};
        }
        layers += figures;
    };
    const auto addMoving = [&](QList<viewport::Layer> &layers, const SpritePointer &picture) {
        const qsizetype countBefore = layers.size();
        addScenery(layers, m_scenery.view, picture);
        for (qsizetype i = countBefore; i < layers.size(); ++i) {
            const QPointF from = layers.at(i).offset;
            layers[i].slide = {.from = from, .start = start, .length = length};
            layers[i].offset = from + QPointF(distance, 0);
        }
    };
    QList<viewport::Layer> layers;
    addMoving(layers, m_scenery.view.picture);
    addStill(layers, m_figures.message, 0, distance);
    addStill(layers, playing.message, -distance, 0);
    if (playing.plan.moments.constFirst().hasDesk) {
        addMoving(layers, m_scenery.view.desk);
    }
    return layers;
}

double Stage::shiftTo(const QString &position) const
{
    return shiftFor(m_scenery.view, position, m_viewport.size());
}

// It comes and goes with the chatbox.
QList<viewport::Layer> Stage::stickerLayers() const
{
    if (!m_text.isVisible || !m_playing || !hasPicture(m_playing->message->pictures().sticker)) {
        return {};
    }
    return {{.picture = m_playing->message->pictures().sticker->picture.playing(0),
             .start = m_stickerStart,
             .scaling = scalingOf(m_playing->message->stickerScaling(), m_options.usualScaling)}};
}

void Stage::addScenery(QList<viewport::Layer> &layers, const BackgroundView &place, const SpritePointer &picture) const
{
    if (!hasPicture(picture)) {
        return;
    }
    viewport::Layer layer = layerOf(place, picture, m_viewport.size(), m_options.usualScaling);
    layer.start = m_scenery.start;
    // The desk stands still.
    if (picture == m_scenery.view.picture) {
        layer.shake = m_effects.shakeOf(SceneEffects::Shaken::Background, m_viewport.now());
    }
    seeFromCamera(layer);
    layers.append(layer);
}

void Stage::addSides(QList<viewport::Layer> &layers, SpritePointer BackgroundView::*picture) const
{
    for (const BackgroundView &side : m_scenery.sides) {
        const qsizetype countBefore = layers.size();
        addScenery(layers, side, side.*picture);
        if (layers.size() > countBefore) {
            viewport::Layer &layer = layers.last();
            const double distance = distanceBetween(m_scenery.view.position, side.position);
            layer.offset.rx() += distance;
            if (layer.slide) {
                layer.slide->from.rx() += distance;
            }
        }
    }
}

bool Stage::areConnected(const QString &from, const QString &to, courtroom::PairLayout layout) const
{
    return from == to || (m_scenery.view.file.origin(from) && m_scenery.view.file.origin(to))
        || (layout == courtroom::PairLayout::Wide && placesInCourt().contains(from) && placesInCourt().contains(to));
}

double Stage::distanceBetween(const QString &from, const QString &to) const
{
    if (from == to) {
        return 0;
    }
    if (m_scenery.view.file.origin(from) && m_scenery.view.file.origin(to)) {
        return shiftTo(from) - shiftTo(to);
    }
    return static_cast<double>(placesInCourt().indexOf(to) - placesInCourt().indexOf(from));
}

void Stage::moveCamera(const courtroom::ChatMessage &message, Time now)
{
    if (message.emote.isEmpty()) {
        return;
    }
    const std::optional<Camera> last = std::exchange(m_camera, std::nullopt);
    if (!message.group || !hasCamera(message)) {
        return;
    }
    Camera next{.layout = message.group->layout,
                .view = {.position = message.position, .offset = shareOf(message.offset).x()},
                .before = std::nullopt,
                .start = now};
    if (m_options.slides && last && last->layout == next.layout
        && areConnected(last->view.position, next.view.position, next.layout)) {
        next.before = last->view;
    }
    m_camera = next;
}

void Stage::seeFromCamera(viewport::Layer &layer) const
{
    if (!m_camera) {
        return;
    }
    const CameraView &view = m_camera->view;
    layer.offset.rx() -= view.offset;
    if (const auto &before = m_camera->before) {
        const double distance = distanceBetween(before->position, view.position) + view.offset - before->offset;
        if (distance != 0) {
            layer.slide
                = {.from = layer.offset + QPointF(distance, 0), .start = m_camera->start, .length = Time(cameraTime)};
        }
    }
}

QPointF Stage::offsetOfSpeaker(const courtroom::ChatMessage &message) const
{
    const QPointF place = shareOf(message.offset);
    return m_camera ? QPointF(0, place.y()) : place;
}

void Stage::addFigures(QList<viewport::Layer> &layers, const Figures &figures) const
{
    if (figures.message == nullptr) {
        return;
    }
    const RemainingMember *remaining = remainingMemberOf(figures);
    const bool hasSpeaker = remaining == nullptr || remaining->isSpeaker;
    const SpritePointer &speedLines = figures.message->pictures().speedLines;
    if (hasSpeaker && figures.moment.hasSpeedLines && hasPicture(speedLines)) {
        layers.append({.picture = speedLines->picture.playing(0), .start = figures.poseStart});
    }
    addCompanions(layers, figures, false);
    if (hasSpeaker) {
        addSpeaker(layers, figures);
    }
    addCompanions(layers, figures, true);
}

const Stage::RemainingMember *Stage::remainingMemberOf(const Figures &figures) const
{
    const bool isOfMessage = m_remainingMember && m_remainingMember->message.get() == &figures.message->message();
    return isOfMessage ? &*m_remainingMember : nullptr;
}

void Stage::addSpeaker(QList<viewport::Layer> &layers, const Figures &figures) const
{
    const Time now = m_viewport.now();
    layers += m_effects.layers(courtroom::EffectLook::Layer::BehindSpeaker, now);

    const Pose pose = figures.moment.pose;
    const SpritePointer ofPose = pictureOf(*figures.message, pose);
    // Nobody is told of a missing preanimation, as in AO2-Client.
    const bool isLeftOut = !isDialog(pose) && isMissing(ofPose);
    const images::Animation picture = m_sprites.shown(isLeftOut ? nullptr : ofPose, figures.message->pictures().idle);
    if (picture.isEmpty()) {
        return;
    }
    const courtroom::ChatMessage &message = figures.message->message();
    const QString emote
        = pose == Pose::Preanimation && message.preanimation ? message.preanimation->name : message.emote;
    const bool playsOnce = !isDialog(pose);
    viewport::Layer layer = figureLayer(picture.playing(playsOnce ? 1 : 0), figures.message->speakerFile(), emote,
                                        m_options.usualScaling);
    layer.start = figures.poseStart;
    layer.offset = shareOf(figures.moment.offset);
    if (m_camera) {
        // In its middle wherever they stand, also in a zoom.
        layer.offset.setX(m_camera->view.offset);
    }
    layer.isMirrored = message.isFlipped;
    layer.look = message.look;
    layer.shake = m_effects.shakeOf(SceneEffects::Shaken::Speaker, now);
    seeFromCamera(layer);
    layers.append(layer);
}

bool Stage::isOnStage(const courtroom::Companion &companion, const Figures &figures) const
{
    if (const RemainingMember *remaining = remainingMemberOf(figures)) {
        return companion.number == remaining->member;
    }
    const auto &group = figures.message->message().group;
    const bool isCommentary = group && group->layout == courtroom::PairLayout::Commentary;
    return figures.moment.hasPartner && !isCommentary;
}

void Stage::addCompanions(QList<viewport::Layer> &layers, const Figures &figures, bool isInFront) const
{
    const QString &speakerPosition = figures.message->message().position;
    for (const PreparedMessage::PreparedCompanion &prepared : figures.message->companions()) {
        const courtroom::Companion &companion = prepared.companion;
        const QString position = companion.position.isEmpty() ? speakerPosition : companion.position;
        const images::Animation picture = m_sprites.shown(prepared.picture, nullptr);
        if (companion.isInFront != isInFront || !isOnStage(companion, figures) || picture.isEmpty()
            || !areConnected(speakerPosition, position, courtroom::PairLayout::Wide)) {
            continue;
        }
        viewport::Layer layer = figureLayer(picture.playing(0), prepared.file, companion.emote, m_options.usualScaling);
        layer.start = figures.start;
        layer.offset = shareOf(companion.offset) + QPointF(distanceBetween(speakerPosition, position), 0);
        layer.isMirrored = companion.isFlipped;
        layer.look = companion.look;
        layer.shake = m_effects.shakeOf(SceneEffects::Shaken::Partner, m_viewport.now());
        seeFromCamera(layer);
        layers.append(layer);
    }
}

} // namespace ao::stage

#include "moc_stage.cpp"
