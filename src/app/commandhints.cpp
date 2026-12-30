// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/commandhints.h"

#include "app/knownvalues.h"
#include "ui/flag.h"

#include <algorithm>

namespace ao::app {

using namespace Qt::StringLiterals;

namespace {

// Writing on finds the others.
constexpr qsizetype mostHints = 100;
constexpr qsizetype mostUsages = 3;

} // namespace

CommandHints::CommandHints(ui::Screen &screen, Courtroom &courtroom, QObject *parent)
    : QObject(parent), m_screen(screen), m_courtroom(courtroom)
{
    m_handlers.onNumber(u"ooc.hint.take"_s, {{u"ooc.hints"_s}}, [this](int hint) { insertHint(hint); });
    connect(&m_screen, &ui::Screen::keyPressed, this, &CommandHints::useKey);
    connect(&m_courtroom.room(), &Room::commandsChanged, this, &CommandHints::updateHints);
    connect(&m_courtroom.room(), &Room::playersChanged, this, &CommandHints::updateHints);
    connect(&m_courtroom.settings(), &config::Settings::valueChanged, this, [this](const QString &key) {
        if (key == m_courtroom.settings().commandHints.key()) {
            updateHints();
        }
    });
    updateHints();
}

CommandHints::~CommandHints() = default;

void CommandHints::updateHints()
{
    const Room &room = m_courtroom.room();
    const QString &line = m_courtroom.oocText();
    const bool hadAny = !m_hints.isEmpty() || !m_usages.isEmpty();
    if (line != m_line) {
        m_marked = 0;
        m_isClosed = false;
    }
    m_line = line;
    m_hints.clear();
    m_usages.clear();
    if (m_courtroom.settings().commandHints() && !m_isClosed) {
        const auto known = [&room](const QString &list) { return knownValues(room, list); };
        const QList<courtroom::CommandHint> hints = room.commands().hints(line, known);
        for (const courtroom::CommandHint &hint : hints) {
            QList<courtroom::CommandHint> &target = hint.line.isEmpty() ? m_usages : m_hints;
            if (target.size() < (hint.line.isEmpty() ? mostUsages : mostHints)) {
                target.append(hint);
            }
        }
    }
    m_marked = std::clamp<qsizetype>(m_marked, 0, std::max<qsizetype>(m_hints.size() - 1, 0));
    if (hadAny || !m_hints.isEmpty() || !m_usages.isEmpty()) {
        Q_EMIT changed();
    }
}

void CommandHints::useKey(QKeyEvent *event)
{
    if (m_screen.focusedId() != u"ooc-text" || (m_hints.isEmpty() && m_usages.isEmpty())) {
        return;
    }
    switch (event->key()) {
    case Qt::Key_Escape:
        close();
        break;
    case Qt::Key_Up:
        mark(m_marked - 1);
        break;
    case Qt::Key_Down:
        mark(m_marked + 1);
        break;
    case Qt::Key_Tab:
        if (m_hints.isEmpty()) {
            return;
        }
        insertHint(m_marked);
        break;
    default:
        return;
    }
    event->accept();
}

void CommandHints::mark(qsizetype hint)
{
    if (hint >= 0 && hint < m_hints.size()) {
        m_marked = hint;
        Q_EMIT changed();
        m_screen.reveal(u"ooc-hint-%1"_s.arg(hint));
    }
}

void CommandHints::insertHint(qsizetype hint)
{
    if (hint < 0 || hint >= m_hints.size()) {
        return;
    }
    m_courtroom.writeOoc(m_hints.at(hint).line);
    m_screen.focus(u"ooc-text"_s);
    updateHints();
}

void CommandHints::close()
{
    m_isClosed = true;
    updateHints();
}

void CommandHints::addTo(ui::Model &model) const
{
    QList<ui::Model::Entry> hints;
    for (qsizetype i = 0; i < m_hints.size(); ++i) {
        const courtroom::CommandHint &hint = m_hints.at(i);
        hints.append({{u"id"_s, QString::number(i)},
                      {u"text"_s, hint.text},
                      {u"detail"_s, hint.detail},
                      {u"on"_s, ui::flag(i == m_marked)}});
    }
    model.lists.insert(u"ooc.hints"_s, hints);
    QList<ui::Model::Entry> usages;
    for (const courtroom::CommandHint &usage : m_usages) {
        usages.append({{u"text"_s, usage.text}, {u"detail"_s, usage.detail}});
    }
    model.lists.insert(u"ooc.usages"_s, usages);
    model.texts.insert(u"ooc.hints.any"_s, ui::flag(!m_hints.isEmpty()));
    model.texts.insert(u"ooc.usages.any"_s, ui::flag(!m_usages.isEmpty()));
}

} // namespace ao::app

#include "moc_commandhints.cpp"
