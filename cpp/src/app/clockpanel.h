#pragma once

#include "app/chattext.h"
#include "app/room.h"
#include "ui/screen.h"

#include <QObject>
#include <QTimer>

#include <array>

namespace ao::app {

// The clocks that the server shows. While one runs, only its own letters are drawn again.
class ClockPanel : public QObject
{
    Q_OBJECT

public:
    ClockPanel(ui::Screen &screen, const Room &room, QObject *page);
    Q_DISABLE_COPY_MOVE(ClockPanel)
    ~ClockPanel() override;

    // Adds what this part of the page shows.
    void addTo(ui::Model &model) const;
    // What it shows right now.
    [[nodiscard]] QString text(std::size_t clock) const { return m_texts.at(clock).text(); }

Q_SIGNALS:
    void changed();

private:
    void showTimes();

    const Room &m_room;
    std::array<ChatText, courtroom::clockCount> m_texts;
    QTimer m_nextTime;
};

} // namespace ao::app
