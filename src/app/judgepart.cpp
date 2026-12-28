// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/judgepart.h"

#include "app/courtsides.h"
#include "ui/flag.h"

namespace ao::app {

using namespace Qt::StringLiterals;
using ui::flag;

JudgePart::JudgePart(ui::Screen &screen, Courtroom &courtroom, QObject *page)
    : CourtroomPart(screen, courtroom, page), m_view(screen, courtroom.announcements(), courtroom.stage(), this)
{
    for (const auto &[name, animation] : namedAnnouncements) {
        m_handlers.onAction(u"judge.%1"_s.arg(name), [this, animation](const QString &) {
            m_courtroom.announce(animation);
            goOnWriting();
        });
    }
    for (const auto &[name, side] : courtSides) {
        m_handlers.onNumber(u"judge.%1"_s.arg(name), [this, side](int change) {
            m_courtroom.changeHealth(side, change);
            goOnWriting();
        });
    }
}

void JudgePart::addTo(ui::Model &model) const
{
    model.texts.insert(u"judge"_s, flag(m_courtroom.isJudge()));
    m_view.addTo(model, m_courtroom.courtState());
}

} // namespace ao::app

#include "moc_judgepart.cpp"
