// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "timing/timesource.h"
#include "viewport/viewport.h"

namespace ao::stage {

// What a stage draws on. It can only be on one screen.
struct Viewports
{
    explicit Viewports(timing::TimeSource &time = timing::TimeSource::ofComputer())
        : scene(nullptr, viewport::Viewport::Ground::Black, time),
          overChatbox(nullptr, viewport::Viewport::Ground::Clear, time),
          sticker(nullptr, viewport::Viewport::Ground::Clear, time),
          comment(nullptr, viewport::Viewport::Ground::Clear, time)
    {
    }

    viewport::Viewport scene;
    // Effects that lie before the chatbox.
    viewport::Viewport overChatbox;
    // The picture of whoever speaks, over the chatbox.
    viewport::Viewport sticker;
    // The member who comments from the corner.
    viewport::Viewport comment;
};

} // namespace ao::stage
