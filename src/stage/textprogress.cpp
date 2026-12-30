// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "stage/textprogress.h"

#include <algorithm>
#include <iterator>

namespace ao::stage {

using std::chrono::milliseconds;

namespace {

constexpr milliseconds blipLead{400};

} // namespace

qsizetype lettersAt(const courtroom::MessagePlan &plan, milliseconds time)
{
    const auto next = std::ranges::upper_bound(plan.text.letters, time - plan.textStart, {}, &courtroom::Letter::time);
    return next == plan.text.letters.begin() ? 0 : std::prev(next)->end;
}

qsizetype sendBlips(const courtroom::MessagePlan &plan, qsizetype sent, milliseconds time,
                    const std::function<void(milliseconds)> &send)
{
    while (sent < plan.text.blips.size()) {
        const milliseconds at = plan.textStart + plan.text.blips.at(sent);
        if (at > time + blipLead) {
            break;
        }
        send(at);
        ++sent;
    }
    return sent;
}

std::optional<milliseconds> nextTextStep(const courtroom::MessagePlan &plan, qsizetype sentBlips, milliseconds time)
{
    std::optional<milliseconds> next;
    const auto considerStep = [&next, time](milliseconds step) {
        if (step > time) {
            next = std::min(next.value_or(step), step);
        }
    };
    const auto letter
        = std::ranges::upper_bound(plan.text.letters, time - plan.textStart, {}, &courtroom::Letter::time);
    if (letter != plan.text.letters.end()) {
        considerStep(plan.textStart + letter->time);
    }
    if (sentBlips < plan.text.blips.size()) {
        considerStep(plan.textStart + plan.text.blips.at(sentBlips) - blipLead);
    }
    considerStep(plan.textStart);
    considerStep(plan.end);
    return next;
}

} // namespace ao::stage
