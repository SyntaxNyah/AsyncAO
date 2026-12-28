// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/demoplayer.h"

#include "app/stageoptions.h"
#include "courtroom/messagetext.h"

#include <QFileInfo>
#include <QtConcurrentRun>

#include <algorithm>
#include <utility>

namespace ao::app {

using namespace Qt::StringLiterals;
using namespace std::chrono_literals;
using std::chrono::milliseconds;

namespace {

// How often the position is told.
constexpr milliseconds tellTime{100};
constexpr milliseconds songWait{250};
// When pauses are left out, this much of them stays.
constexpr milliseconds longestPause{1500};
constexpr milliseconds beforeNext{500};

QString plainText(const courtroom::ChatMessage &message)
{
    return courtroom::readMessageText(message.text, message.textColor, {}).text;
}

struct ReadDemo
{
    demo::Script script;
    demo::Demo demo;
};

std::expected<ReadDemo, QString> read(const QString &path, const demo::Script &known)
{
    const auto script = known.isEmpty() ? demo::readScriptFile(path) : known;
    if (!script) {
        return std::unexpected(script.error());
    }
    return demo::readDemo(*script).transform(
        [&script](const demo::Demo &demo) { return ReadDemo{.script = *script, .demo = demo}; });
}

} // namespace

DemoPlayer::DemoPlayer(const QString &path, config::Settings &settings, Media &media, QString assets,
                       audio::AudioPlayer::Device device, timing::TimeSource &time, const demo::Script &script)
    : m_settings(settings), m_media(media), m_name(QFileInfo(path).completeBaseName()),
      m_otherAssets(std::move(assets)), m_time(time), m_player(device, nullptr, time), m_volumes(settings, m_player),
      m_sprites(media.manager()), m_sounds(media.manager()), m_music(media.manager(), m_player),
      m_stage(m_viewports, media.manager(), m_sprites, m_sounds, m_player),
      m_announcements(m_stage, m_sprites, m_sounds, media.manager(), m_player)
{
    m_stage.setPaused(true);
    m_stage.setOptions(stageOptions(settings));
    connect(&settings, &config::Settings::valueChanged, this, [this](const QString &key) {
        m_stage.setOptions(stageOptions(m_settings));
        if (key == m_settings.demoAssets.key()) {
            useAssets();
        }
        Q_EMIT changed();
    });
    m_volumes.connectApplicationState();

    connect(&m_nextEvent, &timing::Alarm::rang, this, &DemoPlayer::advance);
    connect(&m_songWait, &timing::Alarm::rang, this, &DemoPlayer::updateSongs);
    connect(&m_stage, &stage::Stage::began, this, [this](const stage::PreparedMessage &message) {
        if (const auto event = m_waiting.constFind(&message.message()); event != m_waiting.constEnd()) {
            if (!isComment(message.message())) {
                m_shownMessage = *event;
            }
            setLineOf(*event);
            m_waiting.erase(event);
        }
        Q_EMIT changed();
    });
    connect(&m_stage, &stage::Stage::skipped, this,
            [this](const courtroom::ChatMessage &message) { m_waiting.remove(&message); });
    connect(&m_stage, &stage::Stage::evidenceChanged, this, &DemoPlayer::updateShownEvidence);
    connect(&m_stage, &stage::Stage::effectsChanged, this, &DemoPlayer::changed);
    connect(&m_announcements, &Announcements::changed, this, &DemoPlayer::changed);

    QtConcurrent::run(read, path, script).then(this, [this](const std::expected<ReadDemo, QString> &read) {
        if (read) {
            open(read->script, read->demo);
        } else {
            m_state = State::Failed;
            m_problem = read.error();
            Q_EMIT changed();
        }
    });
}

DemoPlayer::~DemoPlayer() = default;

bool DemoPlayer::isLoading() const
{
    return m_stage.isLoading() || m_sprites.isLoading() || m_sounds.isLoading() || m_announcements.isLoading()
        || m_music.isLoading() || !m_player.hasSongsAhead();
}

void DemoPlayer::open(const demo::Script &script, const demo::Demo &demo)
{
    m_script = script;
    m_demo = demo;
    m_state = State::Ready;
    listLines();
    useAssets();
    seek(0ms);
}

void DemoPlayer::change(const QHash<qsizetype, demo::Record> &records)
{
    if (m_state != State::Ready) {
        return;
    }
    pause();
    m_awaited = record().value_or(0);
    for (const auto &[place, record] : records.asKeyValueRange()) {
        m_script[place] = record;
    }
    QtConcurrent::run([script = m_script] {
        return demo::readDemo(script);
    }).then(this, [this, number = ++m_change](const std::expected<demo::Demo, QString> &demo) {
        if (number != m_change || !demo) {
            return;
        }
        m_demo = *demo;
        // Other events have these places now.
        m_heardSongs.fill(-1);
        m_line.reset();
        listLines();
        Q_EMIT linesChanged();
        goToRecord(*std::exchange(m_awaited, {}));
    });
}

void DemoPlayer::goToRecord(qsizetype record)
{
    if (m_awaited) {
        m_awaited = record;
        return;
    }
    const auto line
        = std::ranges::lower_bound(m_lines, record, {}, [this](const DemoLine &each) { return recordOf(each); });
    goToLine(std::min(line - m_lines.begin(), m_lines.size() - 1));
}

std::optional<qsizetype> DemoPlayer::record() const
{
    return m_awaited || !m_line ? m_awaited : std::optional(recordOf(m_lines.at(*m_line)));
}

std::optional<qsizetype> DemoPlayer::recordBeside(qsizetype record, int direction) const
{
    const auto line
        = std::ranges::lower_bound(m_lines, record, {}, [this](const DemoLine &each) { return recordOf(each); });
    for (qsizetype i = line - m_lines.begin() + std::min(direction, 0); i >= 0 && i < m_lines.size(); i += direction) {
        const qsizetype beside = recordOf(m_lines.at(i));
        // One that was just deleted still has its line.
        if (beside != record && !m_script.at(beside).packets.isEmpty()) {
            return beside;
        }
    }
    return std::nullopt;
}

void DemoPlayer::listLines()
{
    m_lines.clear();
    const auto nameOf = [this](const courtroom::Song &song) {
        return song.showname.isEmpty() ? m_demo.characters.value(song.characterId) : song.showname;
    };
    for (qsizetype i = 0; i < m_demo.events.size(); ++i) {
        const demo::Event &event = m_demo.events.at(i);
        DemoLine line{.event = i, .time = event.time, .name = {}, .text = {}};
        if (const auto *message = std::get_if<demo::Message>(&event.what)) {
            const courtroom::ChatMessage &content = **message;
            line.name = content.showname.trimmed().isEmpty() ? content.character : content.showname;
            line.text = plainText(content);
        } else if (const auto *song = std::get_if<courtroom::Song>(&event.what)) {
            line.kind = DemoLine::Kind::Song;
            line.name = nameOf(*song);
            line.text = courtroom::songName(song->track);
        } else if (const auto *ooc = std::get_if<demo::OocMessage>(&event.what)) {
            line.kind = DemoLine::Kind::Ooc;
            line.name = ooc->name;
            line.text = ooc->text;
        } else {
            continue;
        }
        // Each is one line of the list.
        line.text = line.text.simplified();
        m_lines.append(line);
    }
}

void DemoPlayer::useAssets()
{
    const QString chosenAssets = m_settings.demoAssets().trimmed();
    m_assets = courtroom::AssetAddresses(knowsAssets()                ? m_demo.assets
                                             : chosenAssets.isEmpty() ? m_otherAssets
                                                                      : chosenAssets);
    m_media.useServer(m_assets.base(), m_name);
    m_announcements.setAssets(m_assets);
    m_stage.setAssets(m_assets);
    Q_EMIT changed();
}

milliseconds DemoPlayer::position() const
{
    const milliseconds position
        = m_isPlaying ? m_start + std::chrono::duration_cast<milliseconds>(m_time.now() - m_startTime) : m_start;
    return std::min(position, m_demo.length);
}

void DemoPlayer::play()
{
    if (m_state != State::Ready || m_isPlaying) {
        return;
    }
    if (position() >= m_demo.length) {
        seek(0ms);
    }
    m_isPlaying = true;
    m_startTime = m_time.now();
    updateSongs();
    m_stage.setPaused(false);
    advance();
    Q_EMIT clocksChanged();
    Q_EMIT changed();
}

void DemoPlayer::pause()
{
    if (!m_isPlaying) {
        return;
    }
    m_start = position();
    m_isPlaying = false;
    m_nextEvent.stop();
    m_songWait.stop();
    m_stage.setPaused(true);
    Q_EMIT clocksChanged();
    Q_EMIT moved();
    Q_EMIT changed();
}

void DemoPlayer::stop()
{
    pause();
    seek(0ms);
}

void DemoPlayer::advance()
{
    const milliseconds now = position();
    while (m_moment.next < m_demo.events.size() && m_demo.events.at(m_moment.next).time <= now) {
        processNextEvent();
    }
    const bool hasNext = m_moment.next < m_demo.events.size();
    if (!hasNext && now >= m_demo.length && m_stage.isIdle()) {
        pause();
        return;
    }
    milliseconds untilNext = hasNext ? m_demo.events.at(m_moment.next).time - now : tellTime;
    if (hasNext && untilNext > longestPause && m_settings.demoSkipsPauses() && m_stage.isIdle()) {
        m_start = now + untilNext - beforeNext;
        m_startTime = m_time.now();
        untilNext = beforeNext;
        Q_EMIT clocksChanged();
    }
    Q_EMIT moved();
    m_nextEvent.start(std::clamp(untilNext, 1ms, tellTime));
}

void DemoPlayer::processNextEvent()
{
    const qsizetype number = m_moment.next;
    const demo::Event &event = m_demo.events.at(number);
    demo::advance(m_moment, m_demo);
    if (const auto *message = std::get_if<demo::Message>(&event.what)) {
        const demo::Message wanted = asWanted(*message, m_settings);
        m_waiting.insert(wanted.get(), number);
        m_stage.add(wanted);
    } else if (const auto *background = std::get_if<courtroom::AreaBackground>(&event.what)) {
        m_stage.setBackground(*background);
    } else if (std::holds_alternative<courtroom::Song>(event.what)) {
        updateSongs();
        setLineOf(number);
    } else if (std::holds_alternative<demo::OocMessage>(event.what)) {
        setLineOf(number);
    } else if (const auto *announcement = std::get_if<demo::Announcement>(&event.what)) {
        m_announcements.announce(announcement->animation, announcement->name);
    } else if (std::holds_alternative<demo::Testimony>(event.what)) {
        m_announcements.setTestimony(m_moment.recordsTestimony);
    } else if (std::holds_alternative<ao2::TI>(event.what)) {
        Q_EMIT clocksChanged();
    } else {
        Q_EMIT changed();
    }
}

void DemoPlayer::seek(milliseconds time)
{
    if (m_state != State::Ready) {
        return;
    }
    const milliseconds position = std::clamp(time, 0ms, m_demo.length);
    const demo::Moment moment = demo::momentAt(m_demo, position);
    show(moment, position, moment.message ? position - m_demo.events.at(*moment.message).time : 0ms);
}

void DemoPlayer::goToEvent(qsizetype event)
{
    if (m_awaited) {
        m_awaited = m_demo.events.at(event).record;
    }
    const demo::Moment moment = demo::momentAfter(m_demo, event);
    milliseconds position = m_demo.events.at(event).time;
    milliseconds played = moment.message ? position - m_demo.events.at(*moment.message).time : 0ms;
    if (!m_isPlaying && moment.message == event) {
        // Nobody wants to see an empty chatbox.
        const milliseconds whole = demo::lengthOf(*messageAt(event));
        const milliseconds end
            = moment.next < m_demo.events.size() ? m_demo.events.at(moment.next).time : m_demo.length;
        position = std::clamp(position + whole, position, std::max(position, end - 1ms));
        played = whole;
    }
    show(moment, position, played);
}

void DemoPlayer::show(const demo::Moment &moment, milliseconds position, milliseconds played)
{
    m_moment = moment;
    m_start = position;
    m_startTime = m_time.now();
    m_waiting.clear();
    m_shownMessage = moment.message;

    courtroom::AreaBackground background = moment.background;
    if (moment.message) {
        // The stage goes from one message to the other, and does not start over.
        background.position.reset();
        m_stage.setBackground(background);
        const demo::Message wanted = asWanted(messageAt(*moment.message), m_settings);
        m_stage.jumpTo(wanted, played, textBefore(*moment.message));
    } else {
        m_stage.clear();
        m_stage.setBackground(background);
    }
    m_announcements.setTestimony(moment.recordsTestimony);
    setLineOf(moment.next - 1);
    if (m_isPlaying) {
        m_songWait.start(songWait);
        m_nextEvent.start(0ms);
    }
    Q_EMIT clocksChanged();
    Q_EMIT moved();
    Q_EMIT changed();
}

void DemoPlayer::updateSongs()
{
    if (!m_isPlaying) {
        return;
    }
    for (std::size_t channel = 0; channel < m_heardSongs.size(); ++channel) {
        const std::optional<qsizetype> &wanted = m_moment.songs.at(channel);
        if (std::exchange(m_heardSongs.at(channel), wanted) == wanted) {
            continue;
        }
        courtroom::Song song;
        song.channel = static_cast<ao2::MusicChannel>(channel);
        if (wanted) {
            song = std::get<courtroom::Song>(m_demo.events.at(*wanted).what);
        }
        m_music.play(song, m_assets);
    }
}

demo::Message DemoPlayer::messageAt(qsizetype event) const
{
    return std::get<demo::Message>(m_demo.events.at(event).what);
}

std::optional<qsizetype> DemoPlayer::messageBeside(qsizetype event, int direction) const
{
    for (qsizetype i = event + direction; i >= 0 && i < m_demo.events.size(); i += direction) {
        const auto *message = std::get_if<demo::Message>(&m_demo.events.at(i).what);
        if (message != nullptr && !isComment(**message)) {
            return i;
        }
    }
    return std::nullopt;
}

void DemoPlayer::step(int steps)
{
    if (m_state != State::Ready) {
        return;
    }
    // Between two messages the next event is the end of what was before.
    const qsizetype from = m_shownMessage.value_or(steps > 0 ? m_moment.next - 1 : m_moment.next);
    if (const auto message = messageBeside(from, steps)) {
        goToEvent(*message);
    } else if (steps < 0) {
        seek(0ms);
    }
}

void DemoPlayer::goToLine(qsizetype line)
{
    if (line >= 0 && line < m_lines.size()) {
        goToEvent(m_lines.at(line).event);
    }
}

void DemoPlayer::setLineOf(qsizetype event)
{
    const auto after = std::ranges::upper_bound(m_lines, event, {}, &DemoLine::event);
    const auto line = after == m_lines.begin() ? std::nullopt : std::optional(after - m_lines.begin() - 1);
    if (std::exchange(m_line, line) != line) {
        Q_EMIT lineChanged();
    }
}

stage::PastText DemoPlayer::textBefore(qsizetype message) const
{
    // As many as anybody would write, and not a whole demo.
    constexpr int mostParts = 50;
    stage::PastText before;
    std::optional<qsizetype> at = message;
    for (int i = 0; i < mostParts && messageAt(*at)->isAdditive; ++i) {
        at = messageBeside(*at, -1);
        if (!at) {
            break;
        }
        const demo::Message past = messageAt(*at);
        const courtroom::MessageText text = courtroom::readMessageText(past->text, past->textColor, {});
        before.text.prepend(text.text);
        before.styles = text.styles + before.styles;
    }
    return before;
}

void DemoPlayer::updateShownEvidence()
{
    m_shownEvidence.reset();
    const auto &evidence = m_stage.evidence();
    if (evidence && evidence->index < m_moment.evidence.size()) {
        m_shownEvidence = {.index = evidence->index,
                           .item = m_moment.evidence.at(evidence->index),
                           .isOnTheLeft = evidence->isOnTheLeft};
    }
    Q_EMIT changed();
}

CourtState DemoPlayer::courtState() const
{
    return {.recordsTestimony = m_moment.recordsTestimony, .health = m_moment.health, .changes = {}};
}

courtroom::ServerClocks DemoPlayer::clocks() const
{
    using Clock = courtroom::ServerClock::Clock;
    courtroom::ServerClocks clocks = m_moment.clocks;
    const milliseconds now = position();
    for (courtroom::ServerClock &clock : clocks) {
        const milliseconds left = clock.remaining(Clock::time_point(now));
        if (clock.end && m_isPlaying) {
            clock.end = m_time.now() + left;
        } else {
            clock.end.reset();
            clock.rest = left;
        }
    }
    return clocks;
}

void DemoPlayer::playSound(const QString &name)
{
    m_sounds.play(m_assets.sound(name), m_player);
}

} // namespace ao::app

#include "moc_demoplayer.cpp"
