// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "audio/mixer.h"

#include <QTest>

#include <algorithm>
#include <cmath>
#include <utility>

using namespace ao::audio;
using namespace std::chrono_literals;

namespace {

constexpr std::size_t block = 480;
constexpr auto blockTime = 10ms;

SoundPointer steady(std::size_t frames, float height)
{
    return std::make_shared<const Frames>(frames, Frame{.left = height, .right = height});
}

// The mixer as an audio output uses it.
struct Output
{
    Mixer mixer;
    Clock::time_point start = Clock::now();
    std::vector<float> left;

    void run(int blocks, std::chrono::microseconds late = 0us)
    {
        for (int i = 0; i < blocks; ++i) {
            std::vector<float> samples(2 * block);
            mixer.mix(samples, start + blockTime * static_cast<int>(left.size() / block) + late);
            for (std::size_t frame = 0; frame < block; ++frame) {
                left.push_back(samples[2 * frame]);
            }
        }
    }
};

std::shared_ptr<SongFeed> feedOf(const Frames &frames)
{
    auto feed = std::make_shared<SongFeed>();
    (void)feed->frames.write(frames);
    feed->isComplete = true;
    return feed;
}

} // namespace

class TestMixer : public QObject
{
    Q_OBJECT

private Q_SLOTS:
    // Planned sounds are exactly as far apart as they were planned, however unevenly the output asks.
    void startsOnTheFrame()
    {
        Output output;
        // The clock settles.
        output.run(10);
        const SoundPointer click = steady(1, 0.5F);
        std::vector<std::size_t> wanted;
        for (const int ms : {120, 147, 160, 201, 202}) {
            QVERIFY(output.mixer.send(PlaySound{
                .group = Group::Effects, .sound = click, .at = output.start + std::chrono::milliseconds(ms)}));
            wanted.push_back(static_cast<std::size_t>(ms) * mixRate / 1000);
        }
        output.run(5, 300us);
        output.run(10, 0us);
        std::vector<std::size_t> heard;
        for (std::size_t i = 0; i < output.left.size(); ++i) {
            if (output.left[i] > 0) {
                heard.push_back(i);
            }
        }
        QCOMPARE(heard.size(), wanted.size());
        const std::size_t shift = wanted.front() - heard.front();
        for (std::size_t i = 0; i < heard.size(); ++i) {
            QCOMPARE(heard[i] + shift, wanted[i]);
        }
        QVERIFY(shift <= 1);
    }

    void oneMoreEndsTheOldest_data()
    {
        QTest::addColumn<int>("group");
        for (const int group : {0, 1, 2, 3}) {
            QTest::newRow(qPrintable(QStringLiteral("group %1").arg(group))) << group;
        }
    }

    void oneMoreEndsTheOldest()
    {
        QFETCH(const int, group);
        const std::size_t most = voices.at(static_cast<std::size_t>(group));
        constexpr float height = 0.05F;
        Output output;
        output.run(1);
        for (std::size_t i = 0; i < most + 3; ++i) {
            QVERIFY(output.mixer.send(PlaySound{.group = static_cast<Group>(group),
                                                .sound = steady(mixRate, height),
                                                .at = output.start + blockTime * static_cast<int>(i + 1)}));
        }
        output.run(static_cast<int>(most) + 10);
        QVERIFY(std::abs(output.left.back() - height * static_cast<float>(most)) < 0.0001F);
    }

    void aPauseHoldsEverything()
    {
        Output output;
        output.run(1);
        QVERIFY(output.mixer.send(
            PlaySound{.group = Group::Effects, .sound = steady(20 * block, 0.5F), .at = output.start + blockTime}));
        output.run(5);
        QVERIFY(output.left.back() > 0);
        output.mixer.setPaused(true);
        output.run(10);
        QCOMPARE(output.left.back(), 0.F);
        // Planned while it stands still, for the moment after half a second.
        const auto later = blockTime * static_cast<int>(output.left.size() / block) + 500ms;
        QVERIFY(output.mixer.send(
            PlaySound{.group = Group::Effects, .sound = steady(block, 0.5F), .at = output.start + later}));
        output.run(30);
        QVERIFY(std::ranges::all_of(output.left.end() - 30 * block, output.left.end(), [](float x) { return x == 0; }));

        output.mixer.setPaused(false);
        const std::size_t resumed = output.left.size();
        output.run(80);
        const auto heard = std::ranges::count_if(output.left.begin() + static_cast<std::ptrdiff_t>(resumed),
                                                 output.left.end(), [](float x) { return x > 0; });
        // What was left of the first one, and all of the second.
        QVERIFY2(std::cmp_greater(heard, 14 * block) && std::cmp_less(heard, 18 * block),
                 qPrintable(QString::number(heard)));
    }

    void loopsAndStops()
    {
        Output output;
        output.run(1);
        QVERIFY(output.mixer.send(PlaySound{.sound = steady(100, 0.25F), .at = output.start, .isLooping = true}));
        QVERIFY(output.mixer.send(PlaySound{.sound = steady(mixRate, 0.5F), .at = output.start}));
        output.run(3);
        QCOMPARE(output.left.back(), 0.75F);
        QVERIFY(output.mixer.send(StopSounds{.group = Group::Effects, .isOnlyLooping = true}));
        output.run(2);
        QCOMPARE(output.left.back(), 0.5F);
        QVERIFY(output.mixer.send(StopSounds{.group = Group::Effects}));
        output.run(2);
        QCOMPARE(output.left.back(), 0.F);
    }

    void changesVolumeWithoutAClick()
    {
        Output output;
        QVERIFY(output.mixer.send(PlaySound{.sound = steady(mixRate, 1), .at = output.start}));
        output.run(2);
        output.mixer.setVolume(Group::Effects, 0.2F);
        output.run(3);
        QVERIFY(std::abs(output.left.back() - 0.2F) < 0.0001F);
        for (std::size_t i = block + 1; i < output.left.size(); ++i) {
            QVERIFY(std::abs(output.left[i] - output.left[i - 1]) < 0.01F);
        }
    }

    // The new song has what the last one would have had next, to the frame.
    void goesOnInStep()
    {
        Frames ramp(std::size_t{mixRate} * 2);
        for (std::size_t i = 0; i < ramp.size(); ++i) {
            ramp[i].left = static_cast<float>(i) / static_cast<float>(ramp.size());
        }
        Output output;
        const auto first = feedOf(ramp);
        QVERIFY(output.mixer.send(PlaySong{.feed = first}));
        output.run(5);
        const qint64 at = first->taken;
        const auto second = std::make_shared<SongFeed>();
        QVERIFY(output.mixer.send(PlaySong{.feed = second, .inStepFrom = at}));
        // It takes a while to come.
        output.run(7);
        (void)second->frames.write(std::span(ramp).subspan(static_cast<std::size_t>(at)));
        second->isComplete = true;
        output.run(10);
        QVERIFY(second->hasStarted);
        for (std::size_t i = 13 * block; i < output.left.size(); ++i) {
            QCOMPARE(output.left[i], ramp[i].left);
        }
    }

    void crossfades()
    {
        Output output;
        QVERIFY(output.mixer.send(PlaySong{.feed = feedOf(Frames(std::size_t{mixRate} * 2, {.left = 0.25F}))}));
        output.run(3);
        QCOMPARE(output.left.back(), 0.25F);
        QVERIFY(output.mixer.send(PlaySong{
            .feed = feedOf(Frames(std::size_t{mixRate} * 2, {.left = 0.5F})), .fadeIn = 100ms, .fadeOut = 200ms}));
        output.run(30);
        QCOMPARE(output.left.back(), 0.5F);
        for (std::size_t i = 1; i < output.left.size(); ++i) {
            QVERIFY(i < block || std::abs(output.left[i] - output.left[i - 1]) < 0.001F);
        }
        QVERIFY(output.mixer.send(StopSong{}));
        output.run(3);
        QCOMPARE(output.left.back(), 0.F);
    }

    void freesOnlyWhereItWasSent()
    {
        Output output;
        const std::weak_ptr<const Frames> sound = [&output] {
            SoundPointer pointer = steady(10, 1);
            (void)output.mixer.send(PlaySound{.sound = pointer, .at = output.start});
            return pointer;
        }();
        output.run(3);
        QVERIFY(!sound.expired());
        output.mixer.collect();
        QVERIFY(sound.expired());
    }
};

QTEST_GUILESS_MAIN(TestMixer)
#include "tst_mixer.moc"
