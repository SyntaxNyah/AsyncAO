// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "app/handlers.h"
#include "ui/flag.h"
#include "ui/screen.h"
#include "values/search.h"

#include <QObject>
#include <QString>

namespace ao::app {

// What the player searches for. For the one of "areas", a theme has the field "areas.search" with
// the id "areas-search", the value "areas.search.any" while something is in it, and the action "areas.search.clear".
class SearchText : public QObject
{
    Q_OBJECT

public:
    // The handlers and the screen outlive it.
    SearchText(Handlers &handlers, ui::Screen &screen, const QString &of, QObject *parent);
    Q_DISABLE_COPY_MOVE(SearchText)
    ~SearchText() override;

    // As typed.
    [[nodiscard]] const QString &text() const { return m_text; }
    void setText(const QString &text);
    void clear() { setText({}); }
    [[nodiscard]] const values::Search &search() const { return m_search; }
    // Then nothing is searched for.
    [[nodiscard]] bool isEmpty() const { return m_search.isEmpty(); }
    [[nodiscard]] bool finds(const QString &name) const { return m_search.finds(name); }

    void focus() { m_screen.focus(m_id); }
    [[nodiscard]] bool hasFocus() const { return m_screen.focusedId() == m_id; }

    void addTo(ui::Model &model) const
    {
        model.searches.insert(m_name, m_text);
        model.texts.insert(m_name + QStringLiteral(".any"), ui::flag(!m_text.isEmpty()));
    }

Q_SIGNALS:
    void changed();

private:
    ui::Screen &m_screen;
    QString m_name;
    QString m_id;
    QString m_text;
    values::Search m_search;
};

} // namespace ao::app
