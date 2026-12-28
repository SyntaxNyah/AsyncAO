// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "../audio/wavfile.h"
#include "app/volumes.h"
#include "audio/audioplayer.h"
#include "courtroomserver.h"

#include <QTest>

#include <algorithm>
#include <cmath>
#include <vector>

using namespace Qt::StringLiterals;
using ao::app::Volumes;
using ao::app::stubs::CourtroomTest;
using ao::audio::AudioPlayer;
using ao::audio::Frames;
using ao::audio::Group;

namespace {

constexpr int rate = 48000;
constexpr float height = 0.5F;

// The loudest that is heard once a volume had the time to change.
float loudest(AudioPlayer &player)
{
    constexpr std::size_t block = 4800;
    std::vector<float> samples(2 * block);
    player.mixer().mix(samples, ao::audio::Clock::now());
    player.mixer().mix(samples, ao::audio::Clock::now());
    return std::ranges::max(samples, {}, [](float sample) { return std::abs(sample); });
}

} // namespace

class SoundPartTest : public CourtroomTest
{
    Q_OBJECT

private Q_SLOTS:
    void initTestCase() { loadDefaultTheme(); }
    void cleanup() { leave(); }

    void theSlidersChangeTheSettings();
    void eachSoundHasItsVolume_data();
    void eachSoundHasItsVolume();
    void eachMusicChannelHasItsVolume_data();
    void eachMusicChannelHasItsVolume();
};

void SoundPartTest::theSlidersChangeTheSettings()
{
    enter(u"cccc_ic_support"_s);
    click(u"panel-sound"_s);
    QCOMPARE(text(u"audio.music"_s), u"50"_s);

    const auto press = [this](const QString &slider, Qt::Key key) {
        click(slider);
        QTest::keyClick(m_window.get(), key);
    };
    QCOMPARE(text(u"audio.master"_s), u"100"_s);
    press(u"volume-master"_s, Qt::Key_Home);
    QCOMPARE(m_settings->masterVolume(), 0);
    press(u"volume-music"_s, Qt::Key_Home);
    press(u"volume-sounds"_s, Qt::Key_End);
    press(u"volume-blips"_s, Qt::Key_Home);
    QTest::keyClick(m_window.get(), Qt::Key_Right);
    QCOMPARE(m_settings->musicVolume(), 0);
    QCOMPARE(m_settings->soundVolume(), 100);
    QCOMPARE(m_settings->blipVolume(), 1);

    // Also what is changed elsewhere, and only what a volume can be.
    m_settings->musicVolume.set(500);
    QCOMPARE(text(u"audio.music"_s), u"100"_s);
}

void SoundPartTest::eachSoundHasItsVolume_data()
{
    QTest::addColumn<Group>("group");
    QTest::addColumn<QString>("setting");
    QTest::newRow("blips") << Group::Blips << u"audio/blips"_s;
    QTest::newRow("shouts") << Group::Shouts << u"audio/sounds"_s;
    QTest::newRow("effects") << Group::Effects << u"audio/sounds"_s;
    QTest::newRow("alerts") << Group::Alerts << u"audio/sounds"_s;
}

void SoundPartTest::eachSoundHasItsVolume()
{
    QFETCH(const Group, group);
    QFETCH(const QString, setting);
    enter(u"cccc_ic_support"_s);
    for (const QString &key : {u"audio/music"_s, u"audio/sounds"_s, u"audio/blips"_s}) {
        m_settings->setValue(key, 0);
    }
    m_settings->setValue(setting, 100);
    AudioPlayer player(AudioPlayer::Device::None);
    Volumes volumes(*m_settings, player);
    (void)loudest(player);
    player.play(group, std::make_shared<const Frames>(rate, ao::audio::Frame{.left = height, .right = height}),
                ao::audio::Clock::now(), true);
    QCOMPARE(loudest(player), height);

    // As for a server that is not in front, whatever happens to the settings.
    volumes.setSilent(true);
    m_settings->setValue(setting, 90);
    (void)loudest(player);
    QCOMPARE(loudest(player), 0.F);
    volumes.setSilent(false);

    m_settings->setValue(setting, 100);
    m_settings->backgroundVolume.set(0);
    volumes.setInBackground(true);
    (void)loudest(player);
    QCOMPARE(loudest(player), group == Group::Alerts ? height : 0.F);
    volumes.setInBackground(false);

    m_settings->setValue(setting, 50);
    (void)loudest(player);
    const float half = loudest(player);
    QVERIFY(half > 0 && half < height);
    m_settings->masterVolume.set(0);
    (void)loudest(player);
    QCOMPARE(loudest(player), 0.F);
    m_settings->masterVolume.set(100);
    (void)loudest(player);
    QCOMPARE(loudest(player), half);
    m_settings->setValue(setting, 0);
    (void)loudest(player);
    QCOMPARE(loudest(player), 0.F);
}

void SoundPartTest::eachMusicChannelHasItsVolume_data()
{
    QTest::addColumn<int>("channel");
    QTest::addColumn<QString>("setting");
    QTest::newRow("music") << 0 << u"audio/music"_s;
    QTest::newRow("ambience") << 1 << u"audio/sounds"_s;
}

void SoundPartTest::eachMusicChannelHasItsVolume()
{
    QFETCH(const int, channel);
    QFETCH(const QString, setting);
    enter(u"cccc_ic_support"_s);
    for (const QString &key : {u"audio/music"_s, u"audio/sounds"_s, u"audio/blips"_s}) {
        m_settings->setValue(key, 0);
    }
    m_settings->setValue(setting, 100);
    AudioPlayer player(AudioPlayer::Device::None);
    const Volumes volumes(*m_settings, player);
    const Frames steady(rate, ao::audio::Frame{.left = height, .right = height});
    player.playSong(static_cast<std::size_t>(channel),
                    {.file = std::make_shared<ao::media::GrowingFile>(wavFile(steady, rate)), .isLooping = true});
    // Each look uses up what it hears, and QTRY_VERIFY would look twice.
    QVERIFY(QTest::qWaitFor([&player] { return loudest(player) > height / 2; }));
    m_settings->masterVolume.set(0);
    (void)loudest(player);
    QCOMPARE(loudest(player), 0.F);
    m_settings->masterVolume.set(100);
    QVERIFY(QTest::qWaitFor([&player] { return loudest(player) > height / 2; }));
    m_settings->setValue(setting, 0);
    (void)loudest(player);
    QCOMPARE(loudest(player), 0.F);
}

QTEST_MAIN(SoundPartTest)

#include "tst_soundpart.moc"
