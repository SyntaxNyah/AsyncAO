// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "../audio/wavfile.h"
#include "audio/audioplayer.h"
#include "courtroomserver.h"
#include "input.h"

#include <QTest>

#include <vector>

using namespace Qt::StringLiterals;
using ao::app::Courtroom;
using ao::app::stubs::CourtroomTest;

namespace {

constexpr int rate = 48000;
constexpr std::size_t block = 480;

// Each frame's height says which one it is.
ao::audio::Frame counted(std::size_t index)
{
    constexpr float step = 1.F / (1 << 23);
    return {.left = static_cast<float>(index + 1) * step, .right = 0};
}

QByteArray song(std::size_t length)
{
    ao::audio::Frames frames(length);
    for (std::size_t i = 0; i < length; ++i) {
        frames[i] = counted(i);
    }
    return wavFile(frames, rate);
}

} // namespace

class MusicPartTest : public CourtroomTest
{
    Q_OBJECT

private Q_SLOTS:
    void initTestCase() { loadDefaultTheme(); }
    void cleanup() { leave(); }

    void songsAreListedByCategory();
    void categoriesOpenAndClose();
    void enterInAnEmptySearchClosesTheCategories();
    void theSearchShowsTheHeadings();
    void aClickAsksTheServerForTheSong();
    void theTicksAreSentAsFlags();
    void aSongIsPlayedByAPartOfItsName();
    void favoritesComeFirst();
    void anySongIsOneOfTheListed();
    void anObjectionStopsTheMusic();
    void aSongThatPlaysOnceEnds();
    void stoppingAsksForSilence_data();
    void stoppingAsksForSilence();
    void anOldIdPlaysNothing();
    void theSongOfTheServerIsPlayed();
    void ambienceHasItsOwnChannel();
    void theLoopFileIsUsed();
    void aSongThatArrivesLateDoesNotStart();
    void aMissingSongStopsTheOneBefore();
    void musicGoesOnWithoutThePageAndEndsWithTheCourtroom();
    void oddListsAndNamesDoNoHarm();
    void anEmptyThemeWorks();

private:
    void open(const QString &features = u"cccc_ic_support"_s,
              const QString &list = u"Lobby#== Court ==#Trial/Cross.opus#Objection.mp3#== Rain ==#Storm.ogg"_s);
    // The names listed, headings in brackets.
    [[nodiscard]] QString listed() const;
    [[nodiscard]] QString lastAsked() const;
    void serveSong(const QString &name, std::size_t length = rate);
    // Takes sound from the player, as a device would.
    ao::audio::Frames mix();
    [[nodiscard]] bool isHeard(std::size_t channel);
    void type(const QString &text);
};

void MusicPartTest::open(const QString &features, const QString &list)
{
    enter(features, list);
    click(u"panel-music"_s);
}

QString MusicPartTest::listed() const
{
    QStringList names;
    const QList<ao::ui::Model::Entry> entries = m_page->model().lists.value(u"music"_s);
    for (const ao::ui::Model::Entry &entry : entries) {
        const QString name = entry.value(u"name"_s);
        names.append(entry.value(u"heading"_s).isEmpty() ? name : u"[%1]"_s.arg(name));
    }
    return names.join(u' ');
}

QString MusicPartTest::lastAsked() const
{
    for (qsizetype i = m_received->size() - 1; i >= 0; --i) {
        const QString frame = m_received->at(i).constFirst().toString();
        if (frame.startsWith(u"MC#")) {
            return frame;
        }
    }
    return {};
}

void MusicPartTest::serveSong(const QString &name, std::size_t length)
{
    m_web->serve(u"/base/sounds/music/"_s + name, song(length));
}

ao::audio::Frames MusicPartTest::mix()
{
    std::vector<float> samples(2 * block);
    m_sound->mixer().mix(samples, ao::audio::Clock::now());
    ao::audio::Frames frames;
    for (std::size_t i = 0; i < block; ++i) {
        const ao::audio::Frame frame{.left = samples[2 * i], .right = samples[2 * i + 1]};
        if (frame != ao::audio::Frame()) {
            frames.push_back(frame);
        }
    }
    return frames;
}

bool MusicPartTest::isHeard(std::size_t channel)
{
    mix();
    return m_sound->position(channel).has_value();
}

void MusicPartTest::type(const QString &text)
{
    click(u"music-search"_s);
    for (const QChar letter : text) {
        QTest::keyClick(m_window.get(), letter.toLatin1());
    }
}

void MusicPartTest::songsAreListedByCategory()
{
    open();
    QCOMPARE(listed(), u"[== Court ==] Cross Objection [== Rain ==] Storm"_s);

    send(u"FM#~stop.mp3#== Stop ==#a/b.opus#%"_s);
    QTRY_COMPARE(listed(), u"b"_s.prepend(u"[== Stop ==] "_s));
}

void MusicPartTest::categoriesOpenAndClose()
{
    open();
    click(u"music-0-0"_s);
    QCOMPARE(listed(), u"[== Court ==] [== Rain ==] Storm"_s);
    click(u"music-0-0"_s);
    QCOMPARE(listed(), u"[== Court ==] Cross Objection [== Rain ==] Storm"_s);
    click(u"music-close"_s);
    QCOMPARE(listed(), u"[== Court ==] [== Rain ==]"_s);
    click(u"music-open"_s);
    QCOMPARE(listed(), u"[== Court ==] Cross Objection [== Rain ==] Storm"_s);
}

void MusicPartTest::enterInAnEmptySearchClosesTheCategories()
{
    open();
    const QString all = listed();

    Q_EMIT m_screen->actionRequested(written(u"music.submit"_s));
    const QString closed = listed();
    QVERIFY(closed.contains(u'[') && !closed.contains(u"Storm"));

    Q_EMIT m_screen->actionRequested(written(u"music.open"_s));
    QCOMPARE(listed(), all);
}

void MusicPartTest::theSearchShowsTheHeadings()
{
    open();
    click(u"music-close"_s);
    type(u"storm"_s);
    QCOMPARE(listed(), u"[== Rain ==] Storm"_s);
    click(u"music-search-clear"_s);
    type(u"zzz"_s);
    QCOMPARE(listed(), QString());
    QVERIFY(!text(u"music.unfound"_s).isEmpty());
    click(u"music-search-clear"_s);
    // The folder is part of what is searched.
    type(u"trial"_s);
    QCOMPARE(listed(), u"[== Court ==] Cross"_s);
}

void MusicPartTest::aClickAsksTheServerForTheSong()
{
    open();
    click(u"music-0-2"_s);
    QTRY_COMPARE(lastAsked(), u"MC#Objection.mp3#-1#%"_s);

    send(u"PV#1#CID#1#%"_s);
    QTRY_VERIFY(m_room->character().has_value());
    click(u"music-0-1"_s);
    QTRY_COMPARE(lastAsked(), u"MC#Trial/Cross.opus#1#%"_s);
}

void MusicPartTest::theTicksAreSentAsFlags()
{
    open(u"cccc_ic_support#effects"_s);
    click(u"music-0-2"_s);
    // Fading out is on from the start.
    QTRY_COMPARE(lastAsked(), u"MC#Objection.mp3#-1##2#%"_s);

    click(u"music-fadein"_s);
    click(u"music-sync"_s);
    click(u"music-fadeout"_s);
    click(u"music-once"_s);
    click(u"music-0-2"_s);
    QTRY_COMPARE(lastAsked(), u"MC#Objection.mp3#-1##13#%"_s);
}

void MusicPartTest::aSongIsPlayedByAPartOfItsName()
{
    open();
    send(u"PV#1#CID#0#%"_s);
    QTRY_VERIFY(m_room->character().has_value());

    Q_EMIT m_screen->actionRequested(written(u"music.song( storm )"_s));
    QTRY_VERIFY(lastAsked().startsWith(u"MC#Storm.ogg#"));
    m_received->clear();
    // Neither a heading nor a name that is not there asks for anything.
    for (const QString &name : {u"Rain"_s, u"nothing"_s, QString(), u"cross"_s}) {
        Q_EMIT m_screen->actionRequested(written(u"music.song(%1)"_s.arg(name)));
    }
    QTRY_COMPARE(m_received->size(), 1);
    QVERIFY(lastAsked().startsWith(u"MC#Trial/Cross.opus#"));
}

void MusicPartTest::favoritesComeFirst()
{
    open();
    // The star only shows under the mouse.
    const auto star = [this](const QString &id) {
        m_screen->ensurePolished();
        const ao::ui::ElementItem *row = m_screen->item(u"music-"_s + id);
        QVERIFY(row != nullptr);
        QTest::mouseMove(m_window.get(), row->mapToScene(row->boundingRect().center()).toPoint());
        QTRY_VERIFY(m_screen->item(u"music-star-"_s + id)->isVisible());
        click(u"music-star-"_s + id);
    };
    star(u"0-2"_s);
    QCOMPARE(listed(), u"[] Objection [== Court ==] Cross Objection [== Rain ==] Storm"_s);
    click(u"music-0-2-favorite"_s);
    QTRY_VERIFY(lastAsked().startsWith(u"MC#Objection.mp3#"));

    // A list from another area without the song has no heading for it either.
    send(u"FM#== Rain ==#Storm.ogg#%"_s);
    QTRY_COMPARE(listed(), u"[== Rain ==] Storm"_s);
    send(u"FM#== Court ==#Objection.mp3#%"_s);
    QTRY_COMPARE(listed(), u"[] Objection [== Court ==] Objection"_s);
    click(u"music-2-favorites"_s);
    QCOMPARE(listed(), u"[] [== Court ==] Objection"_s);
    type(u"obj"_s);
    QCOMPARE(listed(), u"[== Court ==] Objection"_s);
    click(u"music-search-clear"_s);
    star(u"2-1"_s);
    QCOMPARE(listed(), u"[== Court ==] Objection"_s);
    QVERIFY(m_settings->favoriteSongs().isEmpty());
}

void MusicPartTest::anySongIsOneOfTheListed()
{
    open();
    // The heading of the first folder.
    click(u"music-0-0"_s);
    QCOMPARE(listed(), u"[== Court ==] [== Rain ==] Storm"_s);
    click(u"music-any"_s);
    QTRY_VERIFY(lastAsked().startsWith(u"MC#Storm.ogg#"));
}

void MusicPartTest::anObjectionStopsTheMusic()
{
    open(u"cccc_ic_support#effects"_s);
    send(u"PV#1#CID#0#%"_s);
    QTRY_VERIFY(!m_courtroom->emotes().isEmpty());
    const auto object = [this] {
        if (m_courtroom->shout() != ao2::ShoutModifier::objection) {
            m_courtroom->chooseShout(ao2::ShoutModifier::objection);
        }
        m_courtroom->write(u"No"_s);
        const qsizetype before = m_received->size();
        m_courtroom->say();
        QTRY_VERIFY(m_received->size() > before && m_received->constLast().constFirst().toString().startsWith(u"MS#"));
    };
    object();
    QCOMPARE(lastAsked(), QString());
    m_settings->objectionStopsMusic.set(true);
    QTest::qWait(400); // AO2-Client's shortest time between two messages is 300
    object();
    QCOMPARE(lastAsked(), u"MC#== Court ==#0##0#%"_s);
}

void MusicPartTest::aSongThatPlaysOnceEnds()
{
    constexpr std::size_t length = 4800;
    open();
    serveSong(u"once.wav"_s, length);
    send(u"MC#once.wav#0##1#0#8#%"_s);
    std::size_t heard = 0;
    const auto starts = [&] {
        heard += mix().size();
        return heard > 0;
    };
    QTRY_VERIFY(starts());
    constexpr int silentBlocks = 20;
    for (int silent = 0; silent < silentBlocks; QTest::qWait(1)) {
        const std::size_t more = mix().size();
        heard += more;
        silent = more == 0 ? silent + 1 : 0;
    }
    QVERIFY(heard <= length);
}

void MusicPartTest::stoppingAsksForSilence_data()
{
    QTest::addColumn<QString>("list");
    QTest::addColumn<QString>("asked");
    QTest::newRow("the song for it") << u"Lobby#== A ==#~stop.mp3#a.opus"_s << u"MC#~stop.mp3#-1#%"_s;
    QTest::newRow("a heading") << u"Lobby#== A ==#a.opus"_s << u"MC#== A ==#-1#%"_s;
}

void MusicPartTest::stoppingAsksForSilence()
{
    QFETCH(const QString, list);
    QFETCH(const QString, asked);
    open(u"cccc_ic_support"_s, list);
    click(u"music-stop"_s);
    QTRY_COMPARE(lastAsked(), asked);
}

void MusicPartTest::anOldIdPlaysNothing()
{
    open();
    send(u"FM#== New ==#Other.opus#Second.opus#%"_s);
    QTRY_COMPARE(listed(), u"[== New ==] Other Second"_s);
    Q_EMIT m_screen->actionRequested(written(u"music.play(0-1)"_s));
    Q_EMIT m_screen->actionRequested(written(u"music.play(1-99)"_s));
    Q_EMIT m_screen->actionRequested(written(u"music.play(nonsense)"_s));
    click(u"music-1-2"_s);
    QTRY_COMPARE(lastAsked(), u"MC#Second.opus#-1#%"_s);
    const auto isSong = [](const QList<QVariant> &call) { return call.constFirst().toString().startsWith(u"MC#"); };
    QCOMPARE(std::ranges::count_if(*m_received, isSong), 1);
}

void MusicPartTest::theSongOfTheServerIsPlayed()
{
    open(u"cccc_ic_support"_s, u"Lobby#== A ==#Court/Trial.wav"_s);
    serveSong(u"court/trial.wav"_s);
    QVERIFY(text(u"music.song"_s).isEmpty());

    send(u"MC#Court/Trial.wav#1#Nick#0#0#0#%"_s);
    QTRY_COMPARE(text(u"music.song"_s), u"Trial"_s);
    QCOMPARE(text(u"music.by"_s), u"Nick"_s);
    QVERIFY(!m_page->model().lists.value(u"music"_s).at(1).value(u"on"_s).isEmpty());
    QTRY_VERIFY(isHeard(0));
    QTRY_VERIFY((mix(), text(u"music.loading"_s).isEmpty()));
    // It does not loop, so nobody looks for a loop file.
    QVERIFY(!m_web->asked().contains(u"/base/sounds/music/court/trial.wav.txt"_s));

    // Without a showname it is the character who asked.
    send(u"MC#~stop.mp3#0##0#0#0#%"_s);
    QTRY_VERIFY(text(u"music.song"_s).isEmpty());
    QTRY_VERIFY(!isHeard(0));
    send(u"MC#Court/Trial.wav#1##0#0#0#%"_s);
    QTRY_COMPARE(text(u"music.by"_s), u"Maya"_s);
    QTRY_VERIFY(isHeard(0));
}

void MusicPartTest::ambienceHasItsOwnChannel()
{
    open();
    serveSong(u"song.wav"_s);
    serveSong(u"rain.wav"_s);
    send(u"MC#song.wav#0##0#0#0#%"_s);
    send(u"MC#rain.wav#-1##1#1#0#%"_s);
    QTRY_VERIFY(isHeard(0) && isHeard(1));
    QCOMPARE(text(u"music.song"_s), u"song"_s);
}

void MusicPartTest::theLoopFileIsUsed()
{
    constexpr std::size_t length = 480'000;
    constexpr std::size_t loopStart = 1000;
    constexpr std::size_t loopEnd = 200'000;
    open();
    const QSignalSpy loops(m_sound.get(), &ao::audio::AudioPlayer::loopChanged);
    serveSong(u"loop.wav"_s, length);
    m_web->serve(u"/base/sounds/music/loop.wav.txt"_s, "loop_start=1000\nloop_end=200000\n");
    send(u"MC#loop.wav#0##1#0#0#%"_s);
    QTRY_VERIFY(m_web->asked().contains(u"/base/sounds/music/loop.wav.txt"_s));
    // The song is heard faster than usual below, so its end could come before the file.
    QTRY_COMPARE(loops.size(), 1);

    ao::audio::Frames heard;
    // As fast as it is decoded, and not as fast as it would be played.
    const auto listen = [&] {
        for (ao::audio::Frames more = mix(); !more.empty() && heard.size() <= loopEnd; more = mix()) {
            heard.insert(heard.end(), more.begin(), more.end());
        }
        return heard.size() > loopEnd;
    };
    QTRY_VERIFY_WITH_TIMEOUT(listen(), 30000);
    QCOMPARE(heard.at(loopEnd - 1).left, counted(loopEnd - 1).left);
    QCOMPARE(heard.at(loopEnd).left, counted(loopStart).left);
}

void MusicPartTest::aSongThatArrivesLateDoesNotStart()
{
    open();
    serveSong(u"first.wav"_s);
    serveSong(u"other.wav"_s);
    // Silence is there at once, the song only after it has been downloaded.
    send(u"MC#first.wav#0##0#0#0#%"_s);
    send(u"MC#~stop.mp3#0##0#0#0#%"_s);
    // Asked for after it, so that it has arrived once this one is heard.
    send(u"MC#other.wav#0##0#1#0#%"_s);
    QTRY_VERIFY(isHeard(1));
    QVERIFY(!m_sound->position(0).has_value());
    QVERIFY(text(u"music.song"_s).isEmpty());
}

void MusicPartTest::aMissingSongStopsTheOneBefore()
{
    open();
    serveSong(u"song.wav"_s);
    send(u"MC#song.wav#0##0#0#0#%"_s);
    QTRY_VERIFY(isHeard(0));
    send(u"MC#nothing.wav#0##0#0#0#%"_s);
    QTRY_VERIFY(!text(u"music.missing"_s).isEmpty());
    QTRY_VERIFY(!isHeard(0));

    // A file that is no sound.
    m_web->serve(u"/base/sounds/music/broken.wav"_s, "not a song");
    send(u"MC#song.wav#0##0#0#0#%"_s);
    QTRY_VERIFY(isHeard(0));
    send(u"MC#broken.wav#0##0#0#0#%"_s);
    QTRY_VERIFY(!text(u"music.missing"_s).isEmpty());
    QTRY_VERIFY(!isHeard(0));
}

void MusicPartTest::musicGoesOnWithoutThePageAndEndsWithTheCourtroom()
{
    open();
    serveSong(u"song.wav"_s);
    delete std::exchange(m_screen, nullptr);
    send(u"MC#song.wav#0##0#0#0#%"_s);
    QTRY_VERIFY(isHeard(0));
    m_courtroom.reset();
    QTRY_VERIFY(!isHeard(0));

    // A new one begins with what the server asked for last.
    m_courtroom
        = std::make_shared<Courtroom>(m_room, *m_settings, *m_passwords, *m_inventory, m_media->manager(), *m_sound);
    QTRY_VERIFY(isHeard(0));
}

void MusicPartTest::oddListsAndNamesDoNoHarm()
{
    open(u"cccc_ic_support"_s, u"Lobby#== first ==#{s.id} <dollar>.opus#..<percent>.mp3##== only a heading ==#stop"_s);
    QCOMPARE(listed(), u"[== first ==] {s.id} $ ..% [] [== only a heading ==]"_s);
    send(u"MC#../../../secret.wav#99999#<and>#1#0#0#%"_s);
    QTRY_VERIFY(!text(u"music.missing"_s).isEmpty());
    QVERIFY(std::ranges::all_of(m_web->asked(), [](const QString &path) { return path.startsWith(u"/base/"_s); }));
    send(u"MC#http://#-7#%"_s);
    send(u"MC#song.wav#0##0#7#0#%"_s);
    send(u"MC#https://[#0#%"_s);
    send(u"FM#%"_s);
    QTRY_VERIFY(!text(u"music.none"_s).isEmpty());
}

void MusicPartTest::anEmptyThemeWorks()
{
    open();
    serveSong(u"song.wav"_s);
    delete std::exchange(m_screen, nullptr);
    const QTemporaryDir folder;
    m_theme = ao::app::stubs::emptyTheme(folder, u"courtroom"_s);
    QVERIFY(m_theme.has_value());
    openPage();
    send(u"MC#song.wav#0##0#0#0#%"_s);
    send(u"FM#== A ==#a.opus#%"_s);
    QTRY_VERIFY(isHeard(0));
    QTRY_COMPARE(listed(), u"[== A ==] a"_s);
    loadDefaultTheme();
}

QTEST_MAIN(MusicPartTest)

#include "tst_musicpart.moc"
