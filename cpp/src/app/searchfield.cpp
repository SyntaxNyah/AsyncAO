#include "app/searchfield.h"

namespace ao::app {

using namespace Qt::StringLiterals;

SearchField::SearchField(Handlers &handlers, ui::Screen &screen, const QString &of, QObject *parent)
    : QObject(parent), m_screen(screen), m_name(of + u".search"_s), m_id(of + u"-search"_s)
{
    handlers.onValue(m_name, [this](const QString &text) { setText(text); });
    handlers.onAction(m_name + u".clear"_s, [this](const QString &) {
        clear();
        // The player can type at once.
        focus();
    });
}

SearchField::~SearchField() = default;

void SearchField::setText(const QString &text)
{
    if (text != m_text) {
        m_text = text;
        m_search = values::Search(text);
        Q_EMIT changed();
    }
}

} // namespace ao::app

#include "moc_searchfield.cpp"
