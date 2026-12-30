// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "stage/figurelayer.h"

#include "stage/scaling.h"

namespace ao::stage {

viewport::Layer figureLayer(const images::Animation &picture, const courtroom::CharacterFile &file, const QString &name,
                            courtroom::PictureScaling usualScaling)
{
    return {.picture = picture,
            .fit = fitOf(file.isStretched(name)),
            .scaling = scalingOf(file.scaling(name), usualScaling)};
}

} // namespace ao::stage
