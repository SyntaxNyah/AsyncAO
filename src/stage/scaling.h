// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "courtroom/picturescaling.h"
#include "viewport/layer.h"

namespace ao::stage {

// What the stage makes of the word in an INI file, and of what the player wants where there is none.
[[nodiscard]] inline viewport::Scaling scalingOf(courtroom::PictureScaling scaling, courtroom::PictureScaling usual)
{
    switch (scaling == courtroom::PictureScaling::Automatic ? usual : scaling) {
    case courtroom::PictureScaling::Smooth:
        return viewport::Scaling::Smooth;
    case courtroom::PictureScaling::Pixels:
        return viewport::Scaling::Pixels;
    case courtroom::PictureScaling::Automatic:
        break;
    }
    return viewport::Scaling::Automatic;
}

[[nodiscard]] constexpr viewport::Fit fitOf(bool isStretched)
{
    return isStretched ? viewport::Fit::Stretch : viewport::Fit::Height;
}

} // namespace ao::stage
