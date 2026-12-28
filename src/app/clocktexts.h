// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "app/chattext.h"
#include "courtroom/serverstate.h"
#include "ui/screen.h"

#include <QObject>

#include <array>

namespace ao::app {

// The clocks that the server shows. While one runs, only its own letters are drawn again.
class ClockTexts : public QObject
{
    Q_OBJECT

public:
    ClockTexts(ui::Screen &screen, QObject *page, timing::TimeSource &time = timing::TimeSource::ofComputer());
    Q_DISABLE_COPY_MOVE(ClockTexts)
    ~ClockTexts() override;

    void setClocks(const courtroom::ServerClocks &clocks);
    // Adds what this part of the page shows.
    void addTo(ui::Model &model) const;
    // What it shows right now.
    [[nodiscard]] QString text(std::size_t clock) const { return m_texts.at(clock).text(); }

Q_SIGNALS:
    void changed();

private:
    void showTimes();

    courtroom::ServerClocks m_clocks;
    std::array<ChatText, courtroom::clockCount> m_texts;
    timing::TimeSource &m_time;
    timing::Alarm m_nextTime{m_time, this};
};

} // namespace ao::app
