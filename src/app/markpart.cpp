// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/markpart.h"

#include "app/chattext.h"
#include "ui/flag.h"

#include <QKeyEvent>

#include <algorithm>
#include <array>
#include <utility>

namespace ao::app {

using namespace Qt::StringLiterals;
using courtroom::TextMark;
using ui::flag;

namespace {

// By their names in the theme.
constexpr std::array marks{std::pair{"bold"_L1, TextMark::Bold},     std::pair{"italic"_L1, TextMark::Italic},
                           std::pair{"slower"_L1, TextMark::Slower}, std::pair{"faster"_L1, TextMark::Faster},
                           std::pair{"shake"_L1, TextMark::Shake},   std::pair{"flash"_L1, TextMark::Flash},
                           std::pair{"pause"_L1, TextMark::Pause},   std::pair{"line"_L1, TextMark::LineBreak}};

QString stepsIn(int steps)
{
    return steps > 0 ? QString::number(steps) : QString();
}

} // namespace

MarkPart::MarkPart(ui::Screen &screen, Courtroom &courtroom, QObject *page) : CourtroomPart(screen, courtroom, page)
{
    for (const auto &[name, mark] : marks) {
        m_handlers.onAction(u"marks.%1"_s.arg(name), [this, mark](const QString &) {
            closeLists();
            m_courtroom.mark(mark);
            goOnWriting();
        });
    }
    m_handlers.onAction(u"marks.color"_s, [this](const QString &name) {
        if (const auto color = textColorNamed(name); color && !m_courtroom.selectedText().isEmpty()) {
            closeLists();
            m_courtroom.pickColor(*color);
            goOnWriting();
        }
    });
    m_handlers.onAction(u"marks.letters"_s, [this](const QString &effect) {
        closeLists();
        m_courtroom.setSelectedEffect(look::letterEffectNamed(effect));
        goOnWriting();
    });
    m_handlers.onAction(u"marks.here"_s, [this](const QString &) {
        closeLists();
        m_isClosed = false;
        if (m_courtroom.selectedText().isEmpty() && !m_courtroom.room().isMuted()) {
            m_here.open();
        }
        Q_EMIT changed();
    });
    connect(&m_colors, &OpenState::changed, this, [this] {
        if (m_colors.isOpen()) {
            m_letters.close();
        }
        Q_EMIT changed();
    });
    connect(&m_letters, &OpenState::changed, this, [this] {
        if (m_letters.isOpen()) {
            m_colors.close();
        }
        Q_EMIT changed();
    });
    connect(&m_more, &OpenState::changed, this, &MarkPart::changed);
    connect(&m_here, &OpenState::changed, this, &MarkPart::changed);

    connect(&m_screen, &ui::Screen::textSelected, this, [this](const QString &name, qsizetype start, qsizetype length) {
        if (name != u"say") {
            return;
        }
        if (start != m_courtroom.draft().start) {
            m_here.close();
        }
        if (m_courtroom.selectText(start, length)) {
            m_isClosed = false;
            closeLists();
            Q_EMIT changed();
        }
    });
    // The field loses its selection when it gets another text.
    connect(&m_courtroom, &Courtroom::draftChanged, this,
            [this](qsizetype start, qsizetype length) { m_screen.selectText(u"say"_s, start, length); });
    // The player is doing something else.
    connect(&m_screen, &ui::Screen::actionRequested, this, [this](const ui::Request &request) {
        if (!request.name().startsWith(u"marks.") && !request.name().startsWith(u"look.")) {
            close();
        }
    });
    connect(&m_screen, &ui::Screen::keyPressed, this, [this](QKeyEvent *event) {
        if (event->key() != Qt::Key_Escape || event->isAccepted()) {
            return;
        }
        if (m_colors.isOpen() || m_letters.isOpen() || m_more.isOpen() || m_here.isOpen()) {
            closeLists();
            event->accept();
        } else if (isShown()) {
            close();
            event->accept();
        }
    });
}

bool MarkPart::isShown() const
{
    return !m_isClosed && !m_courtroom.selectedText().isEmpty() && !m_courtroom.room().isMuted();
}

void MarkPart::closeLists()
{
    m_colors.close();
    m_letters.close();
    m_more.close();
    m_here.close();
}

void MarkPart::close()
{
    closeLists();
    if (isShown()) {
        m_isClosed = true;
        Q_EMIT changed();
    }
}

void MarkPart::addTo(ui::Model &model) const
{
    m_colors.addTo(model);
    m_letters.addTo(model);
    m_more.addTo(model);
    m_here.addTo(model);
    const courtroom::SelectedMarks selected
        = isShown() ? courtroom::selectedMarks(m_courtroom.draft()) : courtroom::SelectedMarks();
    const QString color = nameOf(selected.color);
    const QString letters = look::nameOf(m_courtroom.selectedEffect());
    model.texts.insert({{u"marks.shown"_s, flag(isShown())},
                        {u"marks.bold"_s, flag(selected.isBold)},
                        {u"marks.italic"_s, flag(selected.isItalic)},
                        {u"marks.slower"_s, stepsIn(selected.slowness)},
                        {u"marks.faster"_s, stepsIn(-selected.slowness)},
                        {u"marks.shake"_s, flag(selected.shakes)},
                        {u"marks.flash"_s, flag(selected.flashes)},
                        {u"marks.pause"_s, flag(selected.pauses)},
                        {u"marks.color"_s, color},
                        {u"marks.color.%1"_s.arg(color), flag(true)},
                        {u"marks.letters"_s, letters},
                        {u"marks.letters.%1"_s.arg(letters.isEmpty() ? u"none"_s : letters), flag(true)}});
}

} // namespace ao::app

#include "moc_markpart.cpp"
