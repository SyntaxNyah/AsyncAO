// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "ui/markup.h"
#include "ui/request.h"
#include "ui/screen.h"

#include <QHash>
#include <QList>
#include <QObject>
#include <QString>
#include <QStringList>

#include <functional>
#include <optional>
#include <utility>

namespace ao::app {

// What a page does when the player uses its screen, by the names that stand in the theme: actions from on-click and
// on-submit, values from bind. A handler gets what the player wrote, or a word that stands in the theme like that. The
// value of an entry only gets to one that offers the list and the key, so that a theme cannot send the text of a
// private message as the name of a position.
class Handlers : public QObject
{
    Q_OBJECT

public:
    using Handler = std::function<void(const QString &argument)>;
    using NumberHandler = std::function<void(int number)>;
    using PartHandler = std::function<void(const QString &part, const QString &value)>;
    using PreviewHandler = std::function<void(const std::optional<QString> &entry)>;
    using AllowedLists = QList<ui::AllowedList>;

    // It belongs to the page. An action that can take the screen away has to be queued.
    Handlers(const ui::Screen &screen, QObject *page, Qt::ConnectionType actions = Qt::DirectConnection);

    // "press(3)" calls the handler of "press" with "3".
    void onAction(const QString &name, Handler handler) { onAction(name, {}, std::move(handler)); }
    void onAction(const QString &name, const AllowedLists &offers, Handler handler);
    // For a message to others: only what the player wrote themselves, also for a hotkey, and no words of the theme.
    void onMessage(const QString &name, Handler handler);
    // For an action about a number: "press(3)" calls the handler with 3, and "press(all)" does nothing.
    void onNumber(const QString &name, NumberHandler handler) { onNumber(name, {}, std::move(handler)); }
    void onNumber(const QString &name, const AllowedLists &offers, NumberHandler handler);
    void onValue(const QString &name, Handler handler) { onValue(name, {}, std::move(handler)); }
    void onValue(const QString &name, const AllowedLists &offers, Handler handler);
    // All values with names that start like this, such as "in-folder.". The part is the rest of the name.
    void onValues(const QString &start, PartHandler handler) { onValues(start, {}, std::move(handler)); }
    void onValues(const QString &start, const AllowedLists &offers, PartHandler handler);
    // The mouse is on an element with a preview= of this list, or on none any more. The handler may show something, but
    // nothing that others notice: the page can also have moved under the mouse.
    void onPreview(const ui::AllowedList &offer, const PreviewHandler &handler);

    // While this is true, nothing that the player does here has an effect, whatever the theme lets them click.
    void lockWhile(std::function<bool()> isLocked) { m_isLocked = std::move(isLocked); }

    [[nodiscard]] bool knowsAction(const QString &name) const { return m_actions.contains(name); }
    // The name can go on with something that is only known later: "in-folder.{f.id}".
    [[nodiscard]] bool knowsValue(const QString &name) const;

Q_SIGNALS:
    // starting() comes before a handler runs, finished() after it.
    void starting();
    void finished();

private:
    struct Action
    {
        std::function<std::optional<QString>(const ui::Argument &)> read;
        Handler handler;
    };
    struct Value
    {
        AllowedLists offers;
        PartHandler handler;
    };

    void runAction(const ui::Request &request);
    void runValue(const QString &name, const ui::Argument &value);

    const ui::Screen &m_screen;
    std::function<bool()> m_isLocked = [] { return false; };
    QHash<QString, Action> m_actions;
    QHash<QString, Value> m_values;
    QHash<QString, Value> m_valueStarts;
};

// The actions and values of a theme's screen that none of the screen's pages knows, so the player would click in vain.
[[nodiscard]] QStringList unknownNames(const ui::Element &markup, const QList<const Handlers *> &pages);

// Whether the player can click this somewhere in it.
[[nodiscard]] bool hasAction(const ui::Element &markup, const QString &name);

} // namespace ao::app
