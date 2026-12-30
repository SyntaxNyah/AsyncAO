// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "audio/silence.h"

#include <QTest>

#include <algorithm>
#include <chrono>
#include <memory>
#include <vector>

using namespace ao::audio;
using namespace std::chrono_literals;

namespace {

std::shared_ptr<SongFeed> songOf(std::size_t frames)
{
    auto feed = std::make_shared<SongFeed>();
    (void)feed->frames.write(Frames(frames));
    feed->isComplete = true;
    return feed;
}

} // namespace

class TestSilence : public QObject
{
    Q_OBJECT

private Q_SLOTS:
    void songsGoOn()
    {
        const auto mixer = std::make_shared<Mixer>();
        const auto feed = songOf(mixRate);
        QVERIFY(mixer->send(PlaySong{.feed = feed}));
        Silence silence(mixer);
        const Clock::time_point start = Clock::now();
        silence.start();
        QTRY_VERIFY(feed->taken >= mixRate / 2);
        // Not faster than it would be heard.
        QVERIFY(Clock::now() - start > 400ms);
        silence.stop();

        const qint64 taken = feed->taken;
        QTest::qWait(100);
        QCOMPARE(feed->taken.load(), taken);
    }

    void soundsAreNotSavedUp()
    {
        const auto mixer = std::make_shared<Mixer>();
        Silence silence(mixer);
        silence.start();
        const auto sound = std::make_shared<const Frames>(mixRate / 20, Frame{.left = 0.5F, .right = 0.5F});
        QVERIFY(mixer->send(PlaySound{.group = Group::Blips, .sound = sound, .at = Clock::now()}));
        QTest::qWait(300);
        silence.stop();

        mixer->restartClock();
        std::vector<float> heard(std::size_t{2} * mixRate / 10);
        mixer->mix(heard, Clock::now());
        QCOMPARE(std::ranges::count(heard, 0.F), std::ssize(heard));
    }
};

QTEST_GUILESS_MAIN(TestSilence)

#include "tst_silence.moc"
