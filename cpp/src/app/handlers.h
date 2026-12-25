#pragma once

#include "ui/markup.h"
#include "ui/screen.h"

#include <QHash>
#include <QObject>
#include <QString>
#include <QStringList>

#include <functional>
#include <utility>

namespace ao::app {

// What a page does when the player uses its screen, by the names that stand in the theme: actions from on-click and
// on-submit, values from bind.
class Handlers : public QObject
{
    Q_OBJECT

public:
    using Handler = std::function<void(const QString &argument)>;
    using PartHandler = std::function<void(const QString &part, const QString &value)>;

    // It belongs to the page. An action that can take the screen away has to be queued.
    Handlers(const ui::Screen &screen, QObject *page, Qt::ConnectionType actions = Qt::DirectConnection);

    // "press(3)" calls the handler of "press" with "3".
    void onAction(const QString &name, Handler handler);
    void onValue(const QString &name, Handler handler);
    // All values with names that start like this, such as "in-folder.". The part is the rest of the name.
    void onValues(const QString &start, PartHandler handler);

    // While this is true, nothing that the player does here has an effect, whatever the theme lets them click.
    void lockWhile(std::function<bool()> isLocked) { m_isLocked = std::move(isLocked); }

    // The name can go on with something that is only known later: "do-{a.id}".
    [[nodiscard]] bool knowsAction(const QString &name) const;
    [[nodiscard]] bool knowsValue(const QString &name) const;

Q_SIGNALS:
    // Before and after a handler runs.
    void starting();
    void finished();

private:
    void runAction(const QString &action);
    void takeValue(const QString &name, const QString &value);

    std::function<bool()> m_isLocked = [] { return false; };
    QHash<QString, Handler> m_actions;
    QHash<QString, Handler> m_values;
    QHash<QString, PartHandler> m_valueStarts;
};

// The names that a search field has in the theme.
struct SearchField
{
    QString value;
    // The button that empties it.
    QString clear;
    QString id;
};
// The function gets the text whenever it changes. After it was emptied, the player can type at once.
void handleSearch(Handlers &handlers, ui::Screen &screen, const SearchField &field, const Handlers::Handler &search);

// The actions and values of a theme's screen that none of the screen's pages knows, so the player would click in vain.
[[nodiscard]] QStringList unknownNames(const ui::Element &markup, const QList<const Handlers *> &pages);

// Whether the player can click this somewhere in it.
[[nodiscard]] bool hasAction(const ui::Element &markup, const QString &name);

} // namespace ao::app
