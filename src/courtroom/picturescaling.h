// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include <QString>

namespace ao::courtroom {

// How a character or a background asks to be made larger or smaller.
enum class PictureScaling {
    Automatic,
    Smooth,
    Pixels,
};

// Reads the scaling from its name in an INI file.
[[nodiscard]] inline PictureScaling pictureScaling(const QString &name)
{
    if (name == u"smooth") {
        return PictureScaling::Smooth;
    }
    return name == u"pixel" || name == u"fast" ? PictureScaling::Pixels : PictureScaling::Automatic;
}

} // namespace ao::courtroom
