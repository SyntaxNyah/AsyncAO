// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "audio/resampler.h"

#include <QTest>

#include <cmath>
#include <numbers>

using namespace ao::audio;

namespace {

Frames tone(int rate, double hertz, std::size_t count)
{
    Frames frames(count);
    for (std::size_t i = 0; i < count; ++i) {
        const auto value = static_cast<float>(std::sin(2 * std::numbers::pi * hertz * static_cast<double>(i) / rate));
        frames[i] = {.left = value, .right = -value};
    }
    return frames;
}

} // namespace

class TestResampler : public QObject
{
    Q_OBJECT

private Q_SLOTS:
    void keepsATone_data()
    {
        QTest::addColumn<int>("rate");
        QTest::addColumn<double>("hertz");
        for (const int rate : {8000, 11025, 22050, 32000, 44100, 48000, 96000, 192000}) {
            QTest::newRow(qPrintable(QStringLiteral("%1, 441 Hz").arg(rate))) << rate << 441.;
        }
        QTest::newRow("44100, 15 kHz") << 44100 << 15000.;
    }

    // In odd parts, it comes out as one tone, exactly as long and exactly where it was.
    void keepsATone()
    {
        QFETCH(const int, rate);
        QFETCH(const double, hertz);
        constexpr double mostError = 0.002;
        constexpr std::size_t edge = 400;
        const Frames input = tone(rate, hertz, static_cast<std::size_t>(rate));
        Resampler resampler(rate);
        Frames output;
        std::size_t done = 0;
        for (std::size_t part = 1; done < input.size(); part = part * 2 + 1) {
            const std::size_t count = std::min(part % 5000, input.size() - done);
            const Frames some = resampler.convert(std::span(input).subspan(done, count));
            output.insert(output.end(), some.begin(), some.end());
            done += count;
        }
        const Frames rest = resampler.finish();
        output.insert(output.end(), rest.begin(), rest.end());
        QCOMPARE(output.size(), std::size_t{mixRate});
        const Frames wanted = tone(mixRate, hertz, output.size());
        double worst = 0;
        for (std::size_t i = edge; i + edge < output.size(); ++i) {
            worst = std::max(worst, std::abs(static_cast<double>(output[i].left - wanted[i].left)));
            QCOMPARE(output[i].right, -output[i].left);
        }
        QVERIFY2(worst < mostError, qPrintable(QString::number(worst)));
    }

    void suppressesWhatIsTooHigh()
    {
        Resampler resampler(96000);
        const Frames output = resampler.convert(tone(96000, 30000, 96000));
        constexpr std::size_t edge = 400;
        float loudest = 0;
        for (std::size_t i = edge; i < output.size(); ++i) {
            loudest = std::max(loudest, std::abs(output[i].left));
        }
        QVERIFY2(loudest < 0.001F, qPrintable(QString::number(loudest)));
    }
};

QTEST_GUILESS_MAIN(TestResampler)
#include "tst_resampler.moc"
