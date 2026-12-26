#include "app/stagevalues.h"

#include "app/chatboxvalues.h"
#include "ui/condition.h"

#include <QAccessibilityHints>
#include <QGuiApplication>
#include <QStyleHints>

namespace ao::app {

using namespace Qt::StringLiterals;
using ui::flag;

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

QHash<QString, QString> textValues(const stage::ShownText &text)
{
    return {{u"chat.shown"_s, flag(text.isVisible)},
            {u"chat.name"_s, text.isVisible ? text.showname : QString()},
            {u"chat.finished"_s, flag(text.isVisible && text.isFinished)}};
}

QHash<QString, QString> stageValues(const stage::Stage &stage)
{
    const int flashes = stage.flashes();
    QHash<QString, QString> values = textValues(stage.text());
    values.insert({{u"chat.shaking"_s, flag(stage.isShaking())},
                   {u"effect"_s, flag(stage.hasEffectOverChatbox())},
                   {u"sticker"_s, flag(stage.hasSticker())},
                   {u"flash"_s, flashes > 0 ? QString::number(flashes) : QString()}});
    values.insert(commentValues(stage));
    values.insert(chatboxValues(stage.text().chatbox));
    return values;
}

QHash<QString, QString> commentValues(const stage::Stage &stage)
{
    const stage::Comments &comments = stage.comments();
    if (!comments.isVisible()) {
        return {{u"comment"_s, {}},
                {u"comment.again"_s, {}},
                {u"comment.left"_s, {}},
                {u"comment.name"_s, {}},
                {u"comment.shown"_s, {}}};
    }
    const stage::ShownText &text = comments.text();
    return {{u"comment"_s, QString::number(comments.player())},
            {u"comment.again"_s, flag(comments.isKnown())},
            {u"comment.left"_s, flag(stage.isRightTaken())},
            {u"comment.name"_s, text.showname},
            {u"comment.shown"_s, flag(text.isVisible)}};
}

QHash<QString, QString> evidenceValues(const std::optional<ShownEvidence> &evidence,
                                       const courtroom::AssetAddresses &assets)
{
    if (!evidence) {
        return {};
    }
    return {{u"shown.evidence"_s, QString::number(evidence->index)},
            {u"shown.name"_s, evidence->item.name},
            {u"shown.picture"_s, assets.evidence(evidence->item.image).toString()},
            {u"shown.left"_s, flag(evidence->isOnTheLeft)},
            {u"shown.again"_s, flag(evidence->isAgain)}};
}

} // namespace ao::app
