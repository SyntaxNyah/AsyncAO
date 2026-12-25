#pragma once

#include "app/courtroom.h"
#include "app/handlers.h"
#include "ui/screen.h"

#include <QHash>
#include <QList>
#include <QObject>
#include <QString>
#include <QStringList>

namespace ao::app {

// Every slash command that the server lets the player use, with a field for each of its arguments.
class CommandPanel : public QObject
{
    Q_OBJECT

public:
    CommandPanel(ui::Screen &screen, Courtroom &courtroom, QObject *page);
    Q_DISABLE_COPY_MOVE(CommandPanel)
    ~CommandPanel() override;

    // Adds what this part of the page shows.
    void addTo(ui::Model &model) const;

Q_SIGNALS:
    void changed();

private:
    void handleInput();
    void open(const QString &name);
    void fillIn(qsizetype argument, const QString &value);
    // A value from the list of that argument; the same again takes it out.
    void pick(qsizetype argument, qsizetype value);
    void run();
    void star(const QString &name);
    void update();

    // Null while none is open.
    [[nodiscard]] const courtroom::Command *current() const { return m_courtroom.room().commands().find(m_name); }
    [[nodiscard]] const courtroom::CommandForm *currentForm() const;
    [[nodiscard]] QList<courtroom::CommandValue> valuesFor(qsizetype argument) const;
    // Whether it shows with this group and this search.
    [[nodiscard]] bool isShown(const courtroom::Command &command) const;
    [[nodiscard]] bool isFavorite(const QString &name) const;
    struct GroupLook
    {
        QString title;
        QString icon;
        // Which of the colors it has. Groups of the same section have the same one.
        qsizetype color = 0;
    };
    // In the order of the server's groups.
    [[nodiscard]] QList<GroupLook> groupLooks() const;
    void listGroups();
    void listCommands();
    [[nodiscard]] const courtroom::CommandArgument *argumentAt(qsizetype place) const;
    void addForm(ui::Model &model) const;
    [[nodiscard]] QString lineToRead(const courtroom::CommandForm &form) const;

    ui::Screen &m_screen;
    Courtroom &m_courtroom;
    Handlers m_handlers{m_screen, this};
    QString m_search;
    // Its place in the server's list; -1 for the favourites.
    qsizetype m_group = 0;
    // The one that is open, and what is filled in.
    QString m_name;
    qsizetype m_form = 0;
    QStringList m_typed;
    // The line that ran, and the last OOC line before it. What the server says after that is the answer.
    QString m_sent;
    int m_lineBefore = 0;
    ui::Model::Lists m_lists;
};

} // namespace ao::app
