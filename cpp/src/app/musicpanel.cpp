#include "app/musicpanel.h"

#include "ui/condition.h"

#include <QUrl>

#include <algorithm>

namespace ao::app {

using namespace Qt::StringLiterals;
using ui::flag;

namespace {

// The song servers know as silence.
constexpr QLatin1StringView stopSong{"~stop.mp3"};

// Without folder and format, as AO2-Client lists it.
QString shownName(const QString &entry)
{
    const qsizetype dot = entry.lastIndexOf(u'.');
    const QString name = dot < 0 ? entry : entry.first(dot);
    return name.sliced(name.lastIndexOf(u'/') + 1);
}

// What has neither a folder nor a format is the heading of a category.
bool isHeading(const QString &entry)
{
    return shownName(entry) == entry;
}

// AO2-Client does not list the entries that only stop the music.
bool isListed(const QString &entry)
{
    return entry != stopSong && QString(entry).remove(u'=').compare(u"stop", Qt::CaseInsensitive) != 0;
}

QString playingName(const QString &track)
{
    return track.startsWith(u"http", Qt::CaseInsensitive) ? shownName(QUrl(track).fileName()) : shownName(track);
}

} // namespace

MusicPanel::MusicPanel(ui::Screen &screen, Courtroom &courtroom, QObject *page)
    : QObject(page), m_screen(screen), m_courtroom(courtroom)
{
    handleInput();
    connect(&m_courtroom.room(), &Room::musicListChanged, this, [this] {
        ++m_revision;
        relist();
    });
    connect(&m_courtroom.room(), &Room::songChanged, this, &MusicPanel::relist);
    connect(&m_courtroom.music(), &stage::Music::changed, this, &MusicPanel::changed);
    list();
}

MusicPanel::~MusicPanel() = default;

void MusicPanel::handleInput()
{
    m_handlers.onValue(u"music.search"_s, [this](const QString &text) {
        m_searchText = text;
        m_search = values::Search(text);
        relist();
    });
    m_handlers.onAction(u"music.clear"_s, [this](const QString &) {
        m_searchText.clear();
        m_search = {};
        m_screen.focus(u"music-search"_s);
        relist();
    });
    // As in AO2-Client, Enter in an empty search closes every category.
    m_handlers.onAction(u"music.submit"_s, [this](const QString &) {
        if (m_searchText.isEmpty()) {
            setAllOpen(false);
        }
    });
    m_handlers.onAction(u"music.open"_s, [this](const QString &) { setAllOpen(true); });
    m_handlers.onAction(u"music.close"_s, [this](const QString &) { setAllOpen(false); });
    m_handlers.onAction(u"music.folder"_s, [this](const QString &id) {
        const QString heading = entryOf(id);
        if (!heading.isEmpty()) {
            if (!m_closed.remove(heading)) {
                m_closed.insert(heading);
            }
            relist();
        }
    });
    m_handlers.onAction(u"music.play"_s, [this](const QString &id) {
        const QString song = entryOf(id);
        if (!song.isEmpty()) {
            m_courtroom.playSong(song);
        }
    });
    m_handlers.onAction(u"music.stop"_s, [this](const QString &) { stop(); });
    const auto effect = [this](const QString &name, bool ao2::MusicEffects::*flagOfIt) {
        m_handlers.onValue(name, [this, flagOfIt](const QString &isOn) {
            ao2::MusicEffects effects = m_courtroom.songEffects();
            effects.*flagOfIt = ui::isTrue(isOn);
            m_courtroom.setSongEffects(effects);
            Q_EMIT changed();
        });
    };
    effect(u"music.fadeout"_s, &ao2::MusicEffects::fade_out);
    effect(u"music.fadein"_s, &ao2::MusicEffects::fade_in);
    effect(u"music.sync"_s, &ao2::MusicEffects::sync_position);
}

QString MusicPanel::entryOf(const QString &id) const
{
    const QStringList parts = id.split(u'-');
    bool isNumber = false;
    const qsizetype index = parts.value(1).toLongLong(&isNumber);
    if (!isNumber || parts.value(0).toInt() != m_revision) {
        return {};
    }
    return m_courtroom.room().musicList().value(index);
}

void MusicPanel::setAllOpen(bool isOpen)
{
    m_closed.clear();
    if (!isOpen) {
        std::ranges::copy_if(m_courtroom.room().musicList(), std::inserter(m_closed, m_closed.end()), isHeading);
    }
    relist();
}

// AO2-Client takes a heading for silence when the list has no song for it.
void MusicPanel::stop()
{
    const QStringList &music = m_courtroom.room().musicList();
    QString silence = stopSong;
    if (!music.contains(silence)) {
        const auto heading = std::ranges::find_if(music, [](const QString &entry) { return !entry.contains(u'.'); });
        if (heading != music.end()) {
            silence = *heading;
        }
    }
    m_courtroom.playSong(silence);
}

void MusicPanel::list()
{
    m_entries.clear();
    const QStringList &music = m_courtroom.room().musicList();
    const auto current = m_courtroom.room().song(ao2::MusicChannel::music);
    const QString playing = current ? current->track : QString();
    const bool isSearching = !m_search.isEmpty();
    const auto entry = [this, &music](qsizetype index, bool isOfHeading) {
        const QString &name = music.at(index);
        const bool isOpen = !m_search.isEmpty() || !m_closed.contains(name);
        return ui::Model::Entry{{u"id"_s, u"%1-%2"_s.arg(m_revision).arg(index)},
                                {u"name"_s, shownName(name)},
                                {u"heading"_s, flag(isOfHeading)},
                                {u"open"_s, flag(isOfHeading && isOpen)}};
    };
    // The heading above, while the search has not listed it.
    qsizetype unlisted = -1;
    bool isClosed = false;
    for (qsizetype i = 0; i < music.size(); ++i) {
        const QString &name = music.at(i);
        if (!isListed(name)) {
            continue;
        }
        const bool isFound = !isSearching || m_search.finds(name);
        if (isHeading(name)) {
            isClosed = !isSearching && m_closed.contains(name);
            unlisted = isFound ? -1 : i;
            if (isFound) {
                m_entries.append(entry(i, true));
            }
        } else if (isFound && !isClosed) {
            if (unlisted >= 0) {
                m_entries.append(entry(std::exchange(unlisted, -1), true));
            }
            ui::Model::Entry song = entry(i, false);
            song.insert(u"on"_s, flag(name.compare(playing, Qt::CaseInsensitive) == 0));
            m_entries.append(song);
        }
    }
}

// The page builds its model often, so the list is only made when something in it changes.
void MusicPanel::relist()
{
    list();
    Q_EMIT changed();
}

void MusicPanel::addTo(ui::Model &model) const
{
    const Room &room = m_courtroom.room();
    const auto song = room.song(ao2::MusicChannel::music);
    const bool isSong = song && !song->track.isEmpty();
    QString by;
    if (isSong) {
        by = song->showname.isEmpty() ? room.characters().value(song->characterId) : song->showname;
    }
    const stage::Music::State state = m_courtroom.music().state();
    const ao2::MusicEffects &effects = m_courtroom.songEffects();
    model.texts.insert(u"music.song"_s, isSong ? playingName(song->track) : QString());
    model.texts.insert(u"music.by"_s, by);
    model.texts.insert(u"music.loading"_s, flag(state == stage::Music::State::Loading));
    model.texts.insert(u"music.missing"_s, flag(state == stage::Music::State::Missing));
    model.texts.insert(u"music.search"_s, m_searchText);
    model.texts.insert(u"music.fadeout"_s, flag(effects.fade_out));
    model.texts.insert(u"music.fadein"_s, flag(effects.fade_in));
    model.texts.insert(u"music.sync"_s, flag(effects.sync_position));
    model.texts.insert(u"music.none"_s, flag(room.musicList().isEmpty()));
    model.texts.insert(u"music.unfound"_s, flag(!m_search.isEmpty() && m_entries.isEmpty()));
    model.lists.insert(u"music"_s, m_entries);
}

} // namespace ao::app

#include "moc_musicpanel.cpp"
