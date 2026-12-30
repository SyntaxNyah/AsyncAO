// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/stagevalues.h"

#include "app/chatboxvalues.h"
#include "ui/flag.h"

namespace ao::app {

using namespace Qt::StringLiterals;
using ui::flag;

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
