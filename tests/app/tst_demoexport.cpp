// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "../audio/wavfile.h"
#include "app/demoexport.h"
#include "audio/soundfile.h"
#include "courtroomserver.h"
#include "videosupport.h"

#include <QFile>
#include <QMediaPlayer>
#include <QVideoFrame>
#include <QVideoSink>
#include <QtEndian>

#include <cmath>
#include <numbers>

using namespace Qt::StringLiterals;
using namespace std::chrono_literals;
using ao::app::DemoExport;
using ao::app::Media;
using ao::app::Pictures;
using ao::app::stubs::canMakeVideos;
using ao::app::stubs::PasswordStub;
using ao::app::stubs::picture;
using ao::app::stubs::WebStub;
using ao::config::Settings;
using ao::passwords::PasswordStore;
using std::chrono::milliseconds;

namespace {

constexpr QSize videoSize(320, 240);
// A computer without a graphics card draws about 60 in a second.
constexpr int fewPictures = 15;

QString says(const QString &text)
{
    return u"MS#1#-#Phoenix#normal#%1#def#1#0#0#0#0#0#0#0#0#%"_s.arg(text);
}

// How many pictures or pieces of sound each track of an MP4 file has.
QList<quint32> samplesIn(const QByteArray &file)
{
    // The box "stsz" has its version and the size of all samples before that.
    constexpr qsizetype before = 12;
    QList<quint32> counts;
    for (qsizetype at = file.indexOf("stsz"); at >= 0; at = file.indexOf("stsz", at + 1)) {
        if (at + before + static_cast<qsizetype>(sizeof(quint32)) <= file.size()) {
            counts.append(qFromBigEndian<quint32>(file.sliced(at + before, sizeof(quint32)).constData()));
        }
    }
    return counts;
}

struct SeenPicture
{
    milliseconds time{0};
    QSize size;
    QColor color;
};

// What a player shows of a video.
QList<SeenPicture> watch(const QString &path)
{
    QList<SeenPicture> seen;
    QMediaPlayer player;
    QVideoSink sink;
    player.setVideoSink(&sink);
    QObject::connect(&sink, &QVideoSink::videoFrameChanged, &player, [&seen](const QVideoFrame &frame) {
        if (frame.isValid()) {
            const QImage image = frame.toImage();
            seen.append({.time = std::chrono::duration_cast<milliseconds>(std::chrono::microseconds(frame.startTime())),
                         .size = image.size(),
                         .color = image.pixelColor(image.width() / 2, image.height() / 4)});
        }
    });
    player.setSource(QUrl::fromLocalFile(path));
    player.play();
    constexpr auto longest = 20s;
    (void)QTest::qWaitFor([&player] { return player.mediaStatus() == QMediaPlayer::EndOfMedia; }, longest);
    return seen;
}

} // namespace

// Makes videos of demos, and looks at what is in them. The graphics card draws them, but there is no window.
class DemoExportTest : public QObject
{
    Q_OBJECT

public:
    static void initMain()
    {
        // Without a screen, Qt would not use the graphics card unless it is told to.
        qputenv("QT_QUICK_BACKEND", "rhi");
    }

private Q_SLOTS:
    void initTestCase()
    {
        m_theme = ao::ui::loadTheme(u":/themes/default"_s);
        QVERIFY(m_theme.has_value());
    }
    void init();
    void cleanup();

    void aVideoHasEverythingAtItsTime();
    void aVideoHasTheRateAskedForAndNoSoundUnlessWanted();
    void aVideoIsFasterThanTheDemo();
    void aVideoCanBeCancelled();
    void aVideoThatCannotBeWrittenSaysSo();
    void aBrokenDemoSaysSo();
    void aComputerThatCannotMakeVideosSaysSo();
    void noOtherFileIsReplacedUnasked();
    void theSizeOfAVideoIsAlwaysPossible();

private:
    void openDemo(const QStringList &records);
    [[nodiscard]] QString assets() const { return u"ASS#http://127.0.0.1:%1/base/#%"_s.arg(m_web->port()); }

    ao::ui::LoadedTheme m_theme;
    std::unique_ptr<QTemporaryDir> m_folder;
    std::unique_ptr<Settings> m_settings;
    std::unique_ptr<PasswordStore> m_passwords;
    std::unique_ptr<WebStub> m_web;
    std::unique_ptr<Media> m_media;
    std::unique_ptr<Pictures> m_pictures;
    std::unique_ptr<DemoExport> m_video;
};

void DemoExportTest::init()
{
    m_folder = std::make_unique<QTemporaryDir>();
    m_settings = std::make_unique<Settings>(m_folder->filePath(u"settings.json"_s));
    m_settings->proxyMode.set(ao::network::ProxyMode::Direct);
    m_passwords = std::make_unique<PasswordStore>(std::make_unique<PasswordStub>());
    m_web = std::make_unique<WebStub>();
    QVERIFY(m_web->isListening());
    m_web->answerWith({{.status = "404 Not Found", .body = {}}});
    m_web->serve(u"/base/background/court/defenseempty.png"_s, picture(Qt::blue));
    m_web->serve(u"/base/characters/phoenix/(a)normal.png"_s, picture(Qt::green));
    m_media = std::make_unique<Media>(*m_settings, *m_passwords, ao::media::MediaOptions(), QString());
    m_pictures = std::make_unique<Pictures>(m_media->manager());
}

void DemoExportTest::cleanup()
{
    m_video.reset();
    m_pictures.reset();
    m_media.reset();
    m_web.reset();
}

void DemoExportTest::openDemo(const QStringList &records)
{
    const QString path = m_folder->filePath(u"visit.demo"_s);
    QFile file(path);
    QVERIFY(file.open(QIODevice::WriteOnly));
    file.write(records.join(u'\n').toUtf8());
    m_video = std::make_unique<DemoExport>(path, *m_settings, *m_media, *m_pictures, QString());
}

void DemoExportTest::aVideoHasEverythingAtItsTime()
{
    if (!canMakeVideos()) {
        QSKIP("This computer has no H.264.");
    }
    constexpr int rate = 48000;
    constexpr std::size_t length = 4;
    constexpr double pitch = 440;
    constexpr double loud = 0.8;
    ao::audio::Frames tone(length * rate);
    double angle = 0;
    for (ao::audio::Frame &frame : tone) {
        frame.left = frame.right = static_cast<float>(loud * std::sin(angle));
        angle += 2 * std::numbers::pi * pitch / rate;
    }
    m_web->serve(u"/base/sounds/music/beep.wav"_s, wavFile(tone, rate));
    m_web->serve(u"/base/background/other/defenseempty.png"_s, picture(Qt::red));
    // Nobody hears it, but it is in the file.
    m_settings->masterVolume.set(0);
    openDemo({u"SC#Phoenix#%"_s, assets(), u"BN#court#def#%"_s, u"wait#2000#%"_s, u"BN#other#def#%"_s,
              u"MC#beep.wav#0#%"_s, u"wait#2000#%"_s, u"CT#Maya#The end#0#%"_s});
    const QString path = m_folder->filePath(u"court.mp4"_s);
    QFile old(path);
    QVERIFY(old.open(QIODevice::WriteOnly));
    old.close();
    m_video->start(path, {.size = videoSize}, *m_theme);
    QCOMPARE(m_video->problem(), QString());
    QCOMPARE(m_video->state(), DemoExport::State::Running);
    constexpr auto longest = 40s;
    QTRY_VERIFY_WITH_TIMEOUT(m_video->state() != DemoExport::State::Running, longest);
    QCOMPARE(m_video->problem(), QString());
    QCOMPARE(m_video->state(), DemoExport::State::Done);
    QVERIFY(!QFile::exists(m_folder->filePath(u"court.part.mp4"_s)));

    QFile file(path);
    QVERIFY(file.open(QIODevice::ReadOnly));
    const QByteArray bytes = file.readAll();
    const QList<quint32> samples = samplesIn(bytes);
    QCOMPARE(samples.size(), 2);
    constexpr quint32 fewest = 118;
    constexpr quint32 most = 126;
    QVERIFY2(std::ranges::any_of(samples, [](quint32 count) { return count >= fewest && count <= most; }),
             qPrintable(QString::number(samples.constFirst())));

    const QList<SeenPicture> seen = watch(path);
    constexpr qsizetype enough = 20;
    QVERIFY(seen.size() > enough);
    for (const SeenPicture &picture : seen) {
        QCOMPARE(picture.size, videoSize);
        constexpr int strong = 100;
        const bool isFirst = picture.color.blue() > picture.color.red() + strong;
        const bool isOther = picture.color.red() > picture.color.blue() + strong;
        if (picture.time < 1950ms) {
            QVERIFY2(isFirst, qPrintable(QString::number(picture.time.count())));
        } else if (picture.time > 2050ms) {
            QVERIFY2(isOther, qPrintable(QString::number(picture.time.count())));
        }
    }

    const auto sound = ao::audio::decodeSound(bytes);
    QVERIFY(sound.has_value() && *sound != nullptr);
    const auto first = std::ranges::find_if(**sound, [](const ao::audio::Frame &frame) { return frame.left > 0.1F; });
    QVERIFY(first != (*sound)->end());
    const milliseconds began((first - (*sound)->begin()) * 1000 / rate);
    // As loud as it was, although the player hears everything at half the volume.
    constexpr float nearlyAll = 0.7F;
    QVERIFY(std::ranges::max(**sound, {}, &ao::audio::Frame::left).left > nearlyAll);
    QVERIFY2(began > 1950ms && began < 2080ms, qPrintable(QString::number(began.count())));
}

void DemoExportTest::aVideoHasTheRateAskedForAndNoSoundUnlessWanted()
{
    if (!canMakeVideos()) {
        QSKIP("This computer has no H.264.");
    }
    openDemo({u"SC#Phoenix#%"_s, assets(), u"BN#court#def#%"_s, u"MC#beep.wav#0#%"_s, u"wait#2000#%"_s,
              u"CT#Maya#The end#0#%"_s});
    const QString path = m_folder->filePath(u"silent.mp4"_s);
    const QSignalSpy shown(m_video.get(), &DemoExport::pictureMade);
    m_video->start(path, {.size = videoSize, .picturesPerSecond = 60, .hasSound = false}, *m_theme);
    constexpr auto longest = 30s;
    QTRY_COMPARE_WITH_TIMEOUT(m_video->state(), DemoExport::State::Done, longest);
    QFile file(path);
    QVERIFY(file.open(QIODevice::ReadOnly));
    const QList<quint32> samples = samplesIn(file.readAll());
    // The player sees what is made.
    QVERIFY(!shown.isEmpty());
    QCOMPARE(shown.constFirst().constFirst().value<QImage>().size(), videoSize);
    // Only the pictures.
    QCOMPARE(samples.size(), 1);
    constexpr quint32 fewest = 118;
    constexpr quint32 most = 126;
    QVERIFY2(samples.constFirst() >= fewest && samples.constFirst() <= most,
             qPrintable(QString::number(samples.constFirst())));
}

void DemoExportTest::aVideoIsFasterThanTheDemo()
{
    if (!canMakeVideos()) {
        QSKIP("This computer has no H.264.");
    }
    openDemo({u"SC#Phoenix#%"_s, assets(), u"BN#court#def#%"_s, says(u"One"_s), u"wait#60000#%"_s, says(u"Two"_s)});
    m_video->start(m_folder->filePath(u"long.mp4"_s), {.size = videoSize, .picturesPerSecond = fewPictures}, *m_theme);
    constexpr auto demoLength = 60s;
    QTRY_COMPARE_WITH_TIMEOUT(m_video->state(), DemoExport::State::Done, demoLength);
}

void DemoExportTest::aVideoCanBeCancelled()
{
    if (!canMakeVideos()) {
        QSKIP("This computer has no H.264.");
    }
    openDemo({u"SC#Phoenix#%"_s, assets(), u"BN#court#def#%"_s, u"wait#120000#%"_s, says(u"One"_s)});
    m_video->start(m_folder->filePath(u"never.mp4"_s), {.size = videoSize, .picturesPerSecond = fewPictures}, *m_theme);
    QTRY_VERIFY(m_video->percent() > 0);
    QTRY_VERIFY(QFile::exists(m_folder->filePath(u"never.part.mp4"_s)));
    m_video->cancel();
    QCOMPARE(m_video->state(), DemoExport::State::Idle);
    QTRY_VERIFY(QDir(m_folder->path()).entryList({u"never*"_s}).isEmpty());
}

void DemoExportTest::aVideoThatCannotBeWrittenSaysSo()
{
    if (!canMakeVideos()) {
        QSKIP("This computer has no H.264.");
    }
    openDemo({u"SC#Phoenix#%"_s, u"CT#Maya#Hello#0#%"_s});
    m_video->start(m_folder->filePath(u"nowhere/court.mp4"_s), {.size = videoSize}, *m_theme);
    QTRY_COMPARE(m_video->state(), DemoExport::State::Failed);
    QVERIFY(!m_video->problem().isEmpty());
}

void DemoExportTest::aBrokenDemoSaysSo()
{
    if (!canMakeVideos()) {
        QSKIP("This computer has no H.264.");
    }
    openDemo({u"Dear diary"_s});
    m_video->start(m_folder->filePath(u"court.mp4"_s), {.size = videoSize}, *m_theme);
    QTRY_COMPARE(m_video->state(), DemoExport::State::Failed);
    QVERIFY(!m_video->problem().isEmpty());
    QTRY_VERIFY(QDir(m_folder->path()).entryList({u"*.mp4"_s}).isEmpty());
}

void DemoExportTest::aComputerThatCannotMakeVideosSaysSo()
{
    if (canMakeVideos()) {
        QSKIP("This computer has H.264.");
    }
    openDemo({u"SC#Phoenix#%"_s, u"CT#Maya#Hello#0#%"_s});
    m_video->start(m_folder->filePath(u"court.mp4"_s), {.size = videoSize}, *m_theme);
    QCOMPARE(m_video->state(), DemoExport::State::Failed);
    QVERIFY(m_video->problem().contains(u"H.264"_s));
    QVERIFY(QDir(m_folder->path()).entryList({u"court*"_s}).isEmpty());
}

void DemoExportTest::noOtherFileIsReplacedUnasked()
{
    openDemo({u"SC#Phoenix#%"_s, u"CT#Maya#Hello#0#%"_s});
    QCOMPARE(m_video->usualFile(), m_folder->filePath(u"visit.mp4"_s));
    QFile file(m_video->usualFile());
    QVERIFY(file.open(QIODevice::WriteOnly));
    QCOMPARE(m_video->usualFile(), m_folder->filePath(u"visit (2).mp4"_s));
}

void DemoExportTest::theSizeOfAVideoIsAlwaysPossible()
{
    QCOMPARE(DemoExport::possibleSize({1281, 721}), QSize(1280, 720));
    QCOMPARE(DemoExport::possibleSize({0, -5}), QSize(64, 64));
    QCOMPARE(DemoExport::possibleSize({100000, 1080}), QSize(4096, 1080));
}

QTEST_MAIN(DemoExportTest)

#include "tst_demoexport.moc"
