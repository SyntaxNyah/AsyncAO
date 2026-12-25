#pragma once

#include "app/chattext.h"
#include "app/clockpanel.h"
#include "app/courtview.h"
#include "app/demoplayer.h"
#include "app/handlers.h"
#include "app/pictures.h"
#include "config/settings.h"
#include "ui/screen.h"

#include <QObject>

#include <memory>

namespace ao::app {

// The screen on which a demo plays: the stage, what was said, and the controls of a player.
class DemoPage : public QObject
{
    Q_OBJECT

public:
    // It belongs to the screen.
    DemoPage(ui::Screen &screen, std::shared_ptr<DemoPlayer> player, config::Settings &settings, Pictures &pictures);
    Q_DISABLE_COPY_MOVE(DemoPage)
    ~DemoPage() override;

    // What the screen shows right now.
    [[nodiscard]] ui::Model model() const;

private:
    void handleInput();
    void show();
    void showText();
    void showPosition();
    void showLine();
    void listLines();

    ui::Screen &m_screen;
    std::shared_ptr<DemoPlayer> m_player;
    config::Settings &m_settings;
    Handlers m_handlers{m_screen, this};
    CourtView m_court;
    ClockPanel m_clocks;
    ChatText m_text;
    // The page builds its model often, but these only change with the line that plays.
    QList<ui::Model::Entry> m_lines;
    std::optional<qsizetype> m_marked;
    // While the player writes it.
    QString m_assets;
};

} // namespace ao::app
