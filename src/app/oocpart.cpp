// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/oocpart.h"

#include "app/linkquestion.h"
#include "app/links.h"
#include "config/settings.h"
#include "ui/flag.h"

#include <algorithm>

namespace ao::app {

using namespace Qt::StringLiterals;

OocPart::OocPart(ui::Screen &screen, Courtroom &courtroom, QObject *page)
    : CourtroomPart(screen, courtroom, page), m_hints(screen, courtroom, this)
{
    m_handlers.onMessage(u"ooc-say"_s, [this](const QString &text) {
        if (!text.isEmpty() && m_courtroom.sayOoc(text)) {
            return;
        }
        m_screen.focus(m_courtroom.sayOoc() ? u"ooc-text"_s : u"ooc-name"_s);
        m_hints.updateHints();
    });
    m_handlers.onValue(u"ooc.text"_s, [this](const QString &text) {
        m_courtroom.writeOoc(text);
        m_hints.updateHints();
    });
    connect(&m_hints, &CommandHints::changed, this, &OocPart::changed);
    m_handlers.onValue(u"ooc.name"_s, [this](const QString &name) { m_courtroom.setOocName(name); });
    m_handlers.onAction(u"link.open"_s, {{u"ooc."_s, u"link"_s}, {u"log."_s, u"link"_s}}, [this](const QString &page) {
        if (m_screen.window() != nullptr) {
            LinkQuestion::ask(*m_screen.window(), QUrl(page));
        }
    });
    connect(&m_courtroom, &Courtroom::oocChanged, this, [this] {
        list();
        Q_EMIT changed();
    });
    connect(&m_courtroom.settings(), &config::Settings::valueChanged, this, [this](const QString &key) {
        if (key.startsWith(u"log/")) {
            list();
            Q_EMIT changed();
        }
    });
    list();
}

void OocPart::list()
{
    m_lists.clear();
    const config::Settings &settings = m_courtroom.settings();
    QList<ui::Model::Entry> lines;
    for (const OocLine &line : m_courtroom.oocLines()) {
        const QString id = QString::number(line.number);
        lines.append({{u"id"_s, id},
                      {u"name"_s, line.name},
                      {u"time"_s, settings.logTimes() ? line.time.toString(settings.logTimeFormat()) : QString()},
                      {u"server"_s, ui::flag(line.isFromServer)}});
        QList<ui::Model::Entry> pieces;
        const QList<TextPiece> found = findLinks(line.text);
        for (const TextPiece &piece : found) {
            pieces.append({{u"text"_s, piece.text}, {u"link"_s, piece.page.toString(QUrl::FullyEncoded)}});
        }
        m_lists.insert(u"ooc.%1"_s.arg(id), pieces);
    }
    if (settings.logNewestFirst()) {
        std::ranges::reverse(lines);
    }
    m_lists.insert(u"ooc"_s, lines);
}

void OocPart::addTo(ui::Model &model) const
{
    model.fields.insert(u"ooc.name"_s, m_courtroom.oocName());
    model.fields.insert(u"ooc.text"_s, m_courtroom.oocText());
    model.texts.insert(u"log.reversed"_s, ui::flag(m_courtroom.settings().logNewestFirst()));
    model.lists.insert(m_lists);
    m_hints.addTo(model);
}

} // namespace ao::app

#include "moc_oocpart.cpp"
