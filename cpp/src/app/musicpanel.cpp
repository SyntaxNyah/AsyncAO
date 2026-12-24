#include "app/musicpanel.h"

#include "ui/condition.h"

#include <QRandomGenerator>

#include <algorithm>

namespace ao::app {

using namespace Qt::StringLiterals;
using ui::flag;

namespace {

// Where the number of an entry would be.
constexpr QLatin1StringView favoritesHeading{"favorites"};

// What has neither a folder nor a format is the heading of a category.
bool isHeading(const QString &entry)
{
    return courtroom::songName(entry) == entry;
}

// AO2-Client does not list the entries that only stop the music.
bool isListed(const QString &entry)
{
    return entry != courtroom::stopSong && QString(entry).remove(u'=').compare(u"stop", Qt::CaseInsensitive) != 0;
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
        if (id.endsWith(favoritesHeading)) {
            m_showsFavorites = !m_showsFavorites;
            relist();
            return;
        }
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
    m_handlers.onAction(u"music.song"_s, [this](const QString &name) { playNamed(name.trimmed()); });
    m_handlers.onAction(u"music.stop"_s, [this](const QString &) { m_courtroom.stopSong(m_courtroom.songEffects()); });
    m_handlers.onAction(u"music.any"_s, [this](const QString &) { playAny(); });
    m_handlers.onAction(u"music.favorite"_s, [this](const QString &id) {
        const QString song = entryOf(id);
        if (!song.isEmpty() && !isHeading(song)) {
            toggleFavorite(song);
        }
    });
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
    effect(u"music.once"_s, &ao2::MusicEffects::no_repeat);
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
    m_showsFavorites = isOpen;
    if (!isOpen) {
        std::ranges::copy_if(m_courtroom.room().musicList(), std::inserter(m_closed, m_closed.end()), isHeading);
    }
    relist();
}

// For each server, as in AO2-Client.
QStringList MusicPanel::favorites() const
{
    return m_courtroom.settings().favoriteSongs().value(m_courtroom.room().server().name).toStringList();
}

void MusicPanel::toggleFavorite(const QString &song)
{
    QStringList songs = favorites();
    if (songs.removeAll(song) == 0) {
        songs.append(song);
    }
    QVariantMap all = m_courtroom.settings().favoriteSongs();
    const QString server = m_courtroom.room().server().name;
    if (songs.isEmpty()) {
        all.remove(server);
    } else {
        all.insert(server, songs);
    }
    m_courtroom.settings().favoriteSongs.set(all);
    relist();
}

// One of those that are listed right now, as in AO2-Client.
void MusicPanel::playNamed(const QString &name)
{
    if (name.isEmpty()) {
        return;
    }
    const QStringList &music = m_courtroom.room().musicList();
    const auto song = std::ranges::find_if(music, [&name](const QString &entry) {
        return !isHeading(entry) && entry.contains(name, Qt::CaseInsensitive);
    });
    if (song != music.end()) {
        m_courtroom.playSong(*song);
    }
}

void MusicPanel::playAny()
{
    QStringList songs;
    for (const ui::Model::Entry &entry : std::as_const(m_entries)) {
        if (entry.value(u"heading"_s).isEmpty()) {
            songs.append(entryOf(entry.value(u"id"_s)));
        }
    }
    if (!songs.isEmpty()) {
        m_courtroom.playSong(songs.at(QRandomGenerator::global()->bounded(songs.size())));
    }
}

void MusicPanel::list()
{
    m_entries.clear();
    const QStringList &music = m_courtroom.room().musicList();
    const auto current = m_courtroom.room().song(ao2::MusicChannel::music);
    const QString playing = current ? current->track : QString();
    const bool isSearching = !m_search.isEmpty();
    const QStringList favorites = this->favorites();
    const auto entry = [this, &music](qsizetype index, bool isOfHeading) {
        const QString &name = music.at(index);
        const bool isOpen = !m_search.isEmpty() || !m_closed.contains(name);
        return ui::Model::Entry{{u"id"_s, u"%1-%2"_s.arg(m_revision).arg(index)},
                                {u"name"_s, courtroom::songName(name)},
                                {u"heading"_s, flag(isOfHeading)},
                                {u"open"_s, flag(isOfHeading && isOpen)}};
    };
    const auto addSong = [this, &music, &playing, &favorites, &entry](qsizetype index, const QString &part) {
        const QString &name = music.at(index);
        ui::Model::Entry song = entry(index, false);
        song[u"id"_s] += part;
        song.insert(u"on"_s, flag(name.compare(playing, Qt::CaseInsensitive) == 0));
        song.insert(u"favorite"_s, flag(favorites.contains(name)));
        m_entries.append(song);
    };
    // They are listed a second time, so the search leaves them where they are.
    if (!isSearching
        && std::ranges::any_of(favorites, [&music](const QString &song) { return music.contains(song); })) {
        m_entries.append(ui::Model::Entry{{u"id"_s, u"%1-%2"_s.arg(m_revision).arg(favoritesHeading)},
                                          {u"heading"_s, flag(true)},
                                          {u"favorites"_s, flag(true)},
                                          {u"open"_s, flag(m_showsFavorites)}});
        for (qsizetype i = 0; m_showsFavorites && i < music.size(); ++i) {
            if (favorites.contains(music.at(i))) {
                addSong(i, u"-favorite"_s);
            }
        }
    }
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
            addSong(i, {});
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
    model.texts.insert(u"music.song"_s, isSong ? courtroom::songName(song->track) : QString());
    model.texts.insert(u"music.by"_s, by);
    model.texts.insert(u"music.loading"_s, flag(state == stage::Music::State::Loading));
    model.texts.insert(u"music.missing"_s, flag(state == stage::Music::State::Missing));
    model.texts.insert(u"music.search"_s, m_searchText);
    model.texts.insert(u"music.fadeout"_s, flag(effects.fade_out));
    model.texts.insert(u"music.fadein"_s, flag(effects.fade_in));
    model.texts.insert(u"music.sync"_s, flag(effects.sync_position));
    model.texts.insert(u"music.once"_s, flag(effects.no_repeat));
    model.texts.insert(u"music.none"_s, flag(room.musicList().isEmpty()));
    model.texts.insert(u"music.unfound"_s, flag(!m_search.isEmpty() && m_entries.isEmpty()));
    model.lists.insert(u"music"_s, m_entries);
}

} // namespace ao::app

#include "moc_musicpanel.cpp"
