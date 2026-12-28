// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "courtroom/characterfile.h"
#include "courtroom/picturescaling.h"
#include "images/animation.h"
#include "viewport/layer.h"

#include <QString>

namespace ao::stage {

// A picture of a character as its char.ini wants it to be shown, in the middle of the stage. The name is that of the
// emote or of the preanimation.
[[nodiscard]] viewport::Layer figureLayer(const images::Animation &picture, const courtroom::CharacterFile &file,
                                          const QString &name, courtroom::PictureScaling usualScaling);

} // namespace ao::stage
