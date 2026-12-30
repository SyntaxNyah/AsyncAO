// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "audio/soundfile.h"
#include "wavfile.h"

#include <QFile>
#include <QTest>
#include <QThreadPool>
#include <QtConcurrentRun>

#include <cmath>
#include <numbers>

using namespace ao::audio;
using namespace Qt::StringLiterals;

class TestSoundFile : public QObject
{
    Q_OBJECT

private Q_SLOTS:
    void readsEveryFormat_data()
    {
        QTest::addColumn<QString>("name");
        QTest::addColumn<double>("height");
        QTest::newRow("mp3") << u"tone.mp3"_s << 0.465;
        QTest::newRow("flac") << u"tone.flac"_s << 0.488;
        // What wrote these made them as loud as they can be.
        QTest::newRow("ogg") << u"tone.ogg"_s << 1.;
        QTest::newRow("opus") << u"tone.opus"_s << 1.;
    }

    void readsEveryFormat()
    {
        QFETCH(const QString, name);
        QFETCH(const double, height);
        QFile file(QStringLiteral(SOUND_FILES) + name);
        QVERIFY(file.open(QIODevice::ReadOnly));
        const auto sound = decodeSound(file.readAll());
        QVERIFY2(sound.has_value(), qPrintable(sound.error_or(QString())));
        const Frames &frames = **sound;
        // No silence before or after it, which formats with blocks add.
        QCOMPARE(frames.size(), std::size_t{mixRate} * 2);
        constexpr double tone = 441;
        constexpr std::size_t edge = 2000;
        double worst = 0;
        for (std::size_t i = edge; i + edge < frames.size(); ++i) {
            const double wanted = height * std::sin(2 * std::numbers::pi * tone * static_cast<double>(i) / mixRate);
            worst = std::max({worst, std::abs(frames[i].left - wanted), std::abs(frames[i].right - wanted / 2)});
        }
        QVERIFY2(worst < 0.06, qPrintable(QString::number(worst)));
    }

    void refusesWhatIsNoSound()
    {
        QVERIFY(!decodeSound({}).has_value());
        QVERIFY(!decodeSound("This is no sound, and never was one.").has_value());
        QVERIFY(!decodeSound(wavFile({}, mixRate)).has_value());
    }

    void runsOnAThreadPool()
    {
        const QByteArray file = wavFile(Frames(100, {.left = 0.5F, .right = 0.25F}), mixRate);
        QList<QFuture<bool>> results;
        constexpr int sounds = 20;
        for (int i = 0; i < sounds; ++i) {
            results.append(QtConcurrent::run([file] {
                const auto sound = decodeSound(file);
                return sound && **sound == Frames(100, {.left = 0.5F, .right = 0.25F});
            }));
        }
        for (const QFuture<bool> &result : std::as_const(results)) {
            QVERIFY(result.result());
        }
    }
};

QTEST_GUILESS_MAIN(TestSoundFile)
#include "tst_soundfile.moc"
