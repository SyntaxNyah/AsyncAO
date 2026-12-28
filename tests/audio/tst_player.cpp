// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "audio/audioplayer.h"
#include "audio/soundfile.h"
#include "wavfile.h"

#include <QElapsedTimer>
#include <QFile>
#include <QMediaDevices>
#include <QSignalSpy>
#include <QTest>

#include <cmath>
#include <numbers>

using namespace ao::audio;
using namespace ao::media;
using namespace std::chrono_literals;
using namespace Qt::StringLiterals;

namespace {

constexpr std::size_t block = 480;

// Each frame's height says which one it is.
Frames counted(std::size_t count)
{
    constexpr float step = 1.F / (1 << 23);
    Frames frames(count);
    for (std::size_t i = 0; i < count; ++i) {
        frames[i] = {.left = static_cast<float>(i + 1) * step, .right = 0};
    }
    return frames;
}

std::shared_ptr<GrowingFile> complete(const QByteArray &bytes)
{
    return std::make_shared<GrowingFile>(bytes);
}

QByteArray fileNamed(const QString &name)
{
    QFile file(QStringLiteral(SOUND_FILES) + name);
    return file.open(QIODevice::ReadOnly) ? file.readAll() : QByteArray();
}

} // namespace

class TestPlayer : public QObject
{
    Q_OBJECT

private:
    // Takes sound from the player faster than it would be played, and as soon as it is decoded. Silence is left out.
    static Frames listen(AudioPlayer &player, std::size_t count)
    {
        Frames heard;
        const QDeadlineTimer end(20s);
        auto time = Clock::now();
        while (heard.size() < count && !end.hasExpired()) {
            std::vector<float> samples(2 * block);
            player.mixer().mix(samples, time);
            time += 10ms;
            bool isSilent = true;
            for (std::size_t i = 0; i < block; ++i) {
                const Frame frame{.left = samples[2 * i], .right = samples[2 * i + 1]};
                if (frame != Frame()) {
                    isSilent = false;
                    heard.push_back(frame);
                }
            }
            if (isSilent) {
                QTest::qWait(1);
            } else {
                QCoreApplication::processEvents();
            }
        }
        return heard;
    }

private Q_SLOTS:
    // Qt deletes its list of devices in this thread. On Windows it crashes there if a thread that has ended made it.
    static void initTestCase() { (void)QMediaDevices::audioOutputs(); }

    void loopsOnTheFrame_data()
    {
        QTest::addColumn<int>("frames");
        QTest::addColumn<double>("start");
        QTest::addColumn<double>("end");
        QTest::addColumn<bool>("isInSeconds");
        QTest::newRow("whole file") << 30000 << 0. << 0. << false;
        QTest::newRow("from a frame to another") << 90000 << 12345. << 67891. << false;
        QTest::newRow("in seconds") << 90000 << 0.25 << 1.5 << true;
        QTest::newRow("from a frame to the end") << 90000 << 40001. << 0. << false;
        QTest::newRow("very short") << 9000 << 5000. << 5007. << false;
        QTest::newRow("points outside of it") << 9000 << 20000. << 30000. << false;
        QTest::newRow("longer than what is kept") << 48000 * 34 << 3. << 48000. * 33 << false;
    }

    // Not one frame is missing, silent or heard twice where the song repeats.
    void loopsOnTheFrame()
    {
        QFETCH(const int, frames);
        QFETCH(const double, start);
        QFETCH(const double, end);
        QFETCH(const bool, isInSeconds);
        const double unit = isInSeconds ? mixRate : 1;
        const auto first = start * unit < frames ? static_cast<std::size_t>(start * unit) : 0;
        const auto last = end > start && end * unit <= frames ? static_cast<std::size_t>(end * unit)
                                                              : static_cast<std::size_t>(frames);
        const Frames song = counted(static_cast<std::size_t>(frames));
        AudioPlayer player(AudioPlayer::Device::None);
        player.playSong(0,
                        {.file = complete(wavFile(song, mixRate)),
                         .isLooping = true,
                         .loop = isInSeconds ? LoopPoints{.start = {.seconds = start}, .end = {.seconds = end}}
                                             : LoopPoints{.start = {.samples = start}, .end = {.samples = end}}});
        const Frames heard = listen(player, last + std::min<std::size_t>(2 * (last - first) + 100, 200000));
        std::size_t at = 0;
        for (std::size_t i = 0; i < heard.size(); ++i) {
            if (heard[i].left != song[at].left) {
                qWarning() << "frame" << i << "is" << heard[i].left * (1 << 23) << "and not" << at + 1;
                QFAIL("The loop is not exact");
            }
            if (++at == last) {
                at = first;
            }
        }
        QVERIFY(heard.size() > last);
    }

    void loopsEveryFormatWithoutAGap_data()
    {
        QTest::addColumn<QString>("name");
        QTest::addColumn<double>("height");
        QTest::newRow("mp3") << u"tone.mp3"_s << 0.465;
        QTest::newRow("flac") << u"tone.flac"_s << 0.488;
        // What wrote these made them as loud as they can be.
        QTest::newRow("ogg") << u"tone.ogg"_s << 1.;
        QTest::newRow("opus") << u"tone.opus"_s << 1.;
    }

    // The tone fits into the file, so that it goes on where the file repeats.
    void loopsEveryFormatWithoutAGap()
    {
        QFETCH(const QString, name);
        QFETCH(const double, height);
        AudioPlayer player(AudioPlayer::Device::None);
        player.playSong(0, {.file = complete(fileNamed(name)), .isLooping = true});
        const Frames heard = listen(player, std::size_t{mixRate} * 7);
        constexpr double tone = 441;
        constexpr std::size_t edge = 2000;
        // What encoded this one spoiled its last 4 ms, so it is compared with itself.
        const SoundPointer spoiled = name.endsWith(u".opus") ? *decodeSound(fileNamed(name)) : nullptr;
        double worst = 0;
        for (std::size_t i = edge; i < std::size_t{mixRate} * 7; ++i) {
            const double wanted = spoiled
                ? static_cast<double>((*spoiled)[i % spoiled->size()].left)
                : height * std::sin(2 * std::numbers::pi * tone * static_cast<double>(i) / mixRate);
            worst = std::max(worst, std::abs(heard[i].left - wanted));
        }
        QVERIFY2(worst < 0.1, qPrintable(QString::number(worst)));
    }

    void playsWhileItArrives()
    {
        // Qt looks at the first 5 MB of a WAV file before it plays it.
        const Frames song = counted(std::size_t{mixRate} * 30);
        const QByteArray bytes = wavFile(song, mixRate);
        const auto file = std::make_shared<GrowingFile>(bytes.size());
        file->append(bytes.first(bytes.size() / 2));
        AudioPlayer player(AudioPlayer::Device::None);
        const QSignalSpy started(&player, &AudioPlayer::songStarted);
        const QSignalSpy ended(&player, &AudioPlayer::songEnded);
        player.playSong(0, {.file = file});
        Frames heard = listen(player, std::size_t{mixRate} * 2);
        QTRY_COMPARE(started.size(), 1);
        QVERIFY(player.position(0).has_value());
        QVERIFY(std::abs(player.position(0)->second - 2) < 0.1);
        file->append(bytes.sliced(bytes.size() / 2));
        file->finish();
        const Frames rest = listen(player, song.size() - heard.size());
        heard.insert(heard.end(), rest.begin(), rest.end());
        QVERIFY(heard == song);
        QTRY_COMPARE(ended.size(), 1);
        QVERIFY(!player.position(0).has_value());
    }

    void stoppingDoesNotWaitForTheDownload()
    {
        const QByteArray bytes = wavFile(counted(std::size_t{mixRate} * 20), mixRate);
        const auto file = std::make_shared<GrowingFile>(bytes.size());
        file->append(bytes.first(bytes.size() / 4));
        QElapsedTimer time;
        {
            AudioPlayer player(AudioPlayer::Device::None);
            player.playSong(0, {.file = file});
            QVERIFY(!listen(player, mixRate).empty());
            time.start();
            player.stopSong(0);
            // The rest of the song never comes, so any wait for it would last.
            QVERIFY(time.elapsed() < 1000);
            time.start();
        }
        QVERIFY(time.elapsed() < 5000);
    }

    void aBadSongLeavesTheLastOne()
    {
        AudioPlayer player(AudioPlayer::Device::None);
        const QSignalSpy failed(&player, &AudioPlayer::songFailed);
        player.playSong(0, {.file = complete(wavFile(counted(30000), mixRate)), .isLooping = true});
        QVERIFY(!listen(player, block).empty());
        player.playSong(0, {.file = complete("no song")});
        QTRY_COMPARE(failed.size(), 1);
        QCOMPARE(listen(player, mixRate).size() >= mixRate, true);
        QVERIFY(player.position(0).has_value());
    }

    void changesTheLoopWhilePlaying()
    {
        const Frames song = counted(std::size_t{mixRate} * 3);
        AudioPlayer player(AudioPlayer::Device::None);
        player.playSong(0, {.file = complete(wavFile(song, mixRate)), .isLooping = true});
        (void)listen(player, std::size_t{mixRate} * 5);
        player.setLoop(0, {.start = {.samples = 1000}, .end = {.samples = 3000}});
        const Frames heard = listen(player, std::size_t{mixRate} * 20);
        const float low = song[1000].left;
        const float high = song[2999].left;
        QVERIFY(std::all_of(heard.end() - mixRate, heard.end(),
                            [low, high](const Frame &frame) { return frame.left >= low && frame.left <= high; }));
    }

    void channelsPlayTogether()
    {
        AudioPlayer player(AudioPlayer::Device::None);
        const Frames steady(mixRate, {.left = 0.25F, .right = 0});
        const QSignalSpy started(&player, &AudioPlayer::songStarted);
        for (std::size_t channel = 0; channel < musicChannels; ++channel) {
            player.playSong(channel, {.file = complete(wavFile(steady, mixRate)), .isLooping = true});
        }
        player.playSong(musicChannels, {.file = complete(wavFile(steady, mixRate))});
        while (started.size() < 2) {
            QVERIFY(!listen(player, block).empty());
        }
        // This listens faster than a song plays, so one of them can run out for a moment.
        QVERIFY(QTest::qWaitFor([&] { return listen(player, mixRate).back().left == 0.5F; }));
    }

    void itOpensTheDefaultDeviceByItself()
    {
        const AudioPlayer player;
        const QSignalSpy devices(&player, &AudioPlayer::devicesChanged);
        const QSignalSpy answered(&player, &AudioPlayer::outputFailed);
        // A computer without a device says that there is none.
        QTRY_VERIFY(!devices.isEmpty());
        QTRY_VERIFY(!answered.isEmpty());
    }
};

QTEST_GUILESS_MAIN(TestPlayer)
#include "tst_player.moc"
