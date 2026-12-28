// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "audio/resampler.h"

#include <algorithm>
#include <cmath>
#include <numbers>
#include <numeric>

namespace ao::audio {
namespace {

// Input frames on each side of an output frame. More of them keep more of the highest tones.
constexpr double reach = 24;
// The shape of the window: higher values suppress what does not belong there better and dampen the highest tones more.
constexpr double windowShape = 8;
// How much of what the lower rate can hold is kept.
constexpr double keptBand = 0.95;

// The modified Bessel function of the first kind of order 0. std::cyl_bessel_i is missing in libc++.
constexpr double bessel(double x)
{
    constexpr int terms = 30;
    double term = 1;
    double sum = 1;
    for (int i = 1; i < terms; ++i) {
        const double part = x / 2 / i;
        term *= part * part;
        sum += term;
    }
    return sum;
}

double windowedSinc(double distance, double band, double width)
{
    const double inside = 1 - (distance / width) * (distance / width);
    if (inside <= 0) {
        return 0;
    }
    const double angle = std::numbers::pi * distance * band;
    const double sinc = angle == 0 ? 1 : std::sin(angle) / angle;
    return band * sinc * bessel(windowShape * std::sqrt(inside)) / bessel(windowShape);
}

} // namespace

Resampler::Resampler(int rate) : m_phases(mixRate / std::gcd(rate, mixRate)), m_step(rate / std::gcd(rate, mixRate))
{
    if (m_phases == m_step) {
        return;
    }
    const double ratio = std::min(1.0, static_cast<double>(m_phases) / static_cast<double>(m_step));
    const double width = std::ceil(reach / ratio);
    const auto side = static_cast<std::size_t>(width);
    m_taps = 2 * side;
    m_weights.reserve(static_cast<std::size_t>(m_phases) * m_taps);
    for (qint64 phase = 0; phase < m_phases; ++phase) {
        const double between = static_cast<double>(phase) / static_cast<double>(m_phases);
        double sum = 0;
        const std::size_t first = m_weights.size();
        for (std::size_t tap = 0; tap < m_taps; ++tap) {
            const double weight
                = windowedSinc(static_cast<double>(tap) - (width - 1) - between, ratio * keptBand, width);
            sum += weight;
            m_weights.push_back(static_cast<float>(weight));
        }
        // Every position gets the same volume.
        for (std::size_t tap = first; tap < m_weights.size(); ++tap) {
            m_weights[tap] = static_cast<float>(m_weights[tap] / sum);
        }
    }
    m_input.resize(side - 1);
}

Frames Resampler::convert(std::span<const Frame> input)
{
    if (m_taps == 0) {
        return {input.begin(), input.end()};
    }
    m_input.insert(m_input.end(), input.begin(), input.end());
    Frames output;
    append(output);
    return output;
}

Frames Resampler::finish()
{
    if (m_taps == 0) {
        return {};
    }
    // As much silence as lies under the weights after the last frame.
    m_input.resize(m_input.size() + m_taps / 2);
    Frames output;
    append(output);
    m_input.assign(m_taps / 2 - 1, {});
    m_phase = 0;
    return output;
}

void Resampler::append(Frames &output)
{
    std::size_t first = 0;
    while (first + m_taps <= m_input.size()) {
        const std::span weights = std::span(m_weights).subspan(static_cast<std::size_t>(m_phase) * m_taps, m_taps);
        const std::span input = std::span(m_input).subspan(first, m_taps);
        Frame frame;
        for (std::size_t tap = 0; tap < m_taps; ++tap) {
            frame.left += input[tap].left * weights[tap];
            frame.right += input[tap].right * weights[tap];
        }
        output.push_back(frame);
        m_phase += m_step;
        first += static_cast<std::size_t>(m_phase / m_phases);
        m_phase %= m_phases;
    }
    // When a step is longer than what is there, the rest of it waits for the next input.
    const std::size_t done = std::min(first, m_input.size());
    m_input.erase(m_input.begin(), m_input.begin() + static_cast<std::ptrdiff_t>(done));
}

} // namespace ao::audio
