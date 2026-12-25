#include "app/judgepanel.h"

#include "app/courtsides.h"
#include "ui/condition.h"

namespace ao::app {

using namespace Qt::StringLiterals;
using ui::flag;

JudgePanel::JudgePanel(ui::Screen &screen, Courtroom &courtroom, QObject *page)
    : QObject(page), m_screen(screen), m_courtroom(courtroom),
      m_view(screen, courtroom.announcements(), courtroom.stage(), this)
{
    for (const auto &[name, animation] : namedAnnouncements) {
        m_handlers.onAction(u"judge.%1"_s.arg(name), [this, animation](const QString &) {
            m_courtroom.announce(animation);
            m_screen.focus(u"say"_s);
        });
    }
    for (const auto &[name, side] : courtSides) {
        m_handlers.onAction(u"judge.%1"_s.arg(name), [this, side](const QString &change) {
            m_courtroom.changeHealth(side, change.toInt());
            m_screen.focus(u"say"_s);
        });
    }
}

JudgePanel::~JudgePanel() = default;

void JudgePanel::addTo(ui::Model &model) const
{
    model.texts.insert(u"judge"_s, flag(m_courtroom.isJudge()));
    m_view.addTo(model, m_courtroom.courtState());
}

} // namespace ao::app

#include "moc_judgepanel.cpp"
