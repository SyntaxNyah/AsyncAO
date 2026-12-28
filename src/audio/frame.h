// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include <memory>
#include <vector>

namespace ao::audio {

// What everything is mixed at, as in AO2-Client (BASS_Init in aoapplication.cpp).
inline constexpr int mixRate = 48000;

struct Frame
{
    float left = 0;
    float right = 0;
    bool operator==(const Frame &) const = default;
};
using Frames = std::vector<Frame>;

// A short sound, decoded and at the mixer's rate.
using SoundPointer = std::shared_ptr<const Frames>;

} // namespace ao::audio
