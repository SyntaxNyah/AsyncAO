// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "audio/frame.h"

#include <QtTypes>

#include <span>
#include <vector>

namespace ao::audio {

// Brings a stream of frames to the mixer's rate. What is put in one after the other comes out as one sound, without a
// mark where the parts meet.
class Resampler
{
public:
    static constexpr int lowestRate = 4000;
    static constexpr int highestRate = 384000;

    // The rate has to be between the two above.
    explicit Resampler(int rate);

    [[nodiscard]] Frames convert(std::span<const Frame> input);
    // The rest, once everything was put in.
    [[nodiscard]] Frames finish();

private:
    void append(Frames &output);

    // Output frame n lies at input frame n * m_step / m_phases.
    qint64 m_phases;
    qint64 m_step;
    // Weights of the input frames around an output frame, for each position it can have between two of them.
    std::size_t m_taps = 0;
    std::vector<float> m_weights;
    // Input that is still needed; the first is the first one under the weights.
    Frames m_input;
    qint64 m_phase = 0;
};

} // namespace ao::audio
