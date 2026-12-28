// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "courtroom/messagetext.h"
#include "stage/preparedmessage.h"

#include <QList>
#include <QString>

#include <optional>

namespace ao::stage {

// The messages that an additive one goes on from.
struct PastText
{
    QString text{}; // NOLINT(readability-redundant-member-init)
    QList<courtroom::StyledPart> styles{}; // NOLINT(readability-redundant-member-init)
};

// What a chatbox shows.
struct ShownText
{
    bool isVisible = false;
    QString showname;
    // Nothing for the theme's own.
    std::optional<PreparedChatbox> chatbox{}; // NOLINT(readability-redundant-member-init)
    PastText before;
    courtroom::MessageText text;
    // How much of the text has appeared.
    qsizetype shown = 0;
    // The arrow that says so.
    bool isFinished = false;
};

} // namespace ao::stage
