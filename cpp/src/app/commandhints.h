#pragma once

#include "app/panel.h"

#include <QKeyEvent>
#include <QList>
#include <QString>

namespace ao::app {

// Help while the player writes a slash command into the OOC chat: what can follow, and how the command is used. There
// is none on servers that do not list their commands.
class CommandHints : public Panel
{
    Q_OBJECT

public:
    CommandHints(ui::Screen &screen, Courtroom &courtroom, QObject *parent);

    // After every change of the line.
    void follow();
    void addTo(ui::Model &model) const override;

private:
    void useKey(QKeyEvent *event);
    void mark(qsizetype hint);
    void take(qsizetype hint);
    void close();

    // Those that can be taken, and the explanations.
    QList<courtroom::CommandHint> m_hints;
    QList<courtroom::CommandHint> m_usages;
    QString m_line;
    qsizetype m_marked = 0;
    // The player has closed them for this line.
    bool m_isClosed = false;
};

} // namespace ao::app
