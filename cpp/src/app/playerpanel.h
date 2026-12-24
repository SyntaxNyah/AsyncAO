#pragma once

#include "app/courtroom.h"
#include "app/handlers.h"
#include "ui/screen.h"

#include <QHash>
#include <QList>
#include <QObject>
#include <QString>

#include <optional>

namespace ao::app {

// Who is in the area, or for a moderator on the server, and what can be done about them.
class PlayerPanel : public QObject
{
    Q_OBJECT

public:
    PlayerPanel(ui::Screen &screen, Courtroom &courtroom, QObject *page);
    Q_DISABLE_COPY_MOVE(PlayerPanel)
    ~PlayerPanel() override;

    // Adds what this part of the page shows.
    void addTo(ui::Model &model) const;

Q_SIGNALS:
    void changed();

private:
    enum class Task {
        None,
        // About nobody in the list.
        CallModerator,
        Report,
        Kick,
        Ban,
    };

    void handleInput();
    void follow();
    void list();
    [[nodiscard]] ui::Model::Entry entryOf(const courtroom::Player &player) const;
    [[nodiscard]] QString areaName(int area) const;
    [[nodiscard]] bool isThere(int player) const;
    // Its place in the server's list, -1 for none of that name.
    [[nodiscard]] int characterNamed(const QString &name) const;
    void muteByName();
    void choose(const QString &player);
    void begin(Task task);
    void forgetTask();
    // Whether the server wants to know why a moderator is called.
    [[nodiscard]] bool takesReason() const;
    void send();
    // Nothing when what is written is no length.
    [[nodiscard]] std::optional<int> banMinutes() const;

    ui::Screen &m_screen;
    Courtroom &m_courtroom;
    Handlers m_handlers{m_screen, this};
    QString m_search;
    QList<ui::Model::Entry> m_entries;

    std::optional<int> m_chosen;
    QString m_nameToMute;
    bool m_isNameUnknown = false;
    Task m_task = Task::None;
    QString m_reason;
    QString m_length;
    QString m_unit;
    bool m_isForever = false;
    // The player was asked whether they are sure.
    bool m_isAsked = false;
};

} // namespace ao::app
