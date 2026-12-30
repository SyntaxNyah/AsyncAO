// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/stageoptions.h"

#include "courtroom/picturescaling.h"

#include <QAccessibilityHints>
#include <QGuiApplication>
#include <QStyleHints>

#include <chrono>

namespace ao::app {

stage::StageOptions stageOptions(const config::Settings &settings)
{
    const bool isStill
        = QGuiApplication::styleHints()->accessibility()->motionPreference() == Qt::MotionPreference::ReducedMotion;
    return {.shakes = settings.shakes() && !isStill,
            .effects = settings.effects(),
            .frameEffects = settings.frameEffects(),
            .slides = settings.slides() && !isStill,
            .ownChatboxes = settings.ownChatboxes(),
            .comments = settings.comments(),
            .stickers = settings.stickers(),
            .usualScaling = courtroom::pictureScaling(settings.usualScaling()),
            .textSpeed = {.letterTime = std::chrono::milliseconds(settings.letterTime()),
                          .lettersPerBlip = settings.lettersPerBlip(),
                          .hasBlipsOnSpaces = settings.hasBlipsOnSpaces()},
            .textStay = std::chrono::milliseconds(settings.textStay())};
}

std::shared_ptr<const courtroom::ChatMessage> asWanted(const std::shared_ptr<const courtroom::ChatMessage> &message,
                                                       const config::Settings &settings)
{
    auto styled = settings.showsStyles() ? message : courtroom::withoutStyles(*message);
    if (settings.showsGroupsAsCommentary() && styled->group) {
        styled = courtroom::asCommentary(*styled);
    }
    if (settings.showsShownames() || styled->showname.isEmpty()) {
        return styled;
    }
    auto unnamed = std::make_shared<courtroom::ChatMessage>(*styled);
    unnamed->showname.clear();
    return unnamed;
}

} // namespace ao::app
