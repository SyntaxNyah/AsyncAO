#pragma once

#include "app/handlers.h"
#include "ui/screen.h"
#include "values/search.h"

#include <QObject>
#include <QString>

namespace ao::app {

// A field that the player searches with. For the one of "areas", a theme has the text as "areas.search", the field with
// the id "areas-search", and the action "areas.search.clear" that empties it.
class SearchField : public QObject
{
    Q_OBJECT

public:
    // The handlers and the screen outlive it.
    SearchField(Handlers &handlers, ui::Screen &screen, const QString &of, QObject *parent);
    Q_DISABLE_COPY_MOVE(SearchField)
    ~SearchField() override;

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

    void addTo(ui::Model &model) const { model.texts.insert(m_name, m_text); }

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
