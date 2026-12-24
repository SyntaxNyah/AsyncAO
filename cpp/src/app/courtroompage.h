#pragma once

#include "app/areapanel.h"
#include "app/chattext.h"
#include "app/courtroom.h"
#include "app/handlers.h"
#include "app/logpanel.h"
#include "app/musicpanel.h"
#include "app/pairpanel.h"
#include "app/pictures.h"
#include "app/shoutpanel.h"
#include "app/soundpanel.h"
#include "ui/screen.h"

#include <QObject>
#include <QSet>
#include <QString>

#include <memory>

namespace ao::app {

// The screen of a courtroom: the stage with its chatbox, the emotes and the line to write in.
class CourtroomPage : public QObject
{
    Q_OBJECT

public:
    // It belongs to the screen.
    CourtroomPage(ui::Screen &screen, std::shared_ptr<Courtroom> courtroom, Pictures &pictures);
    Q_DISABLE_COPY_MOVE(CourtroomPage)
    ~CourtroomPage() override;

    // What the screen shows right now.
    [[nodiscard]] ui::Model model() const;

private:
    void handleInput();
    void show();
    void showText();

    ui::Screen &m_screen;
    Handlers m_handlers{m_screen, this};
    std::shared_ptr<Courtroom> m_courtroom;
    LogPanel m_log;
    AreaPanel m_areas;
    MusicPanel m_music;
    ShoutPanel m_shouts;
    PairPanel m_pairing;
    SoundPanel m_sound;
    // Which of the theme's panels is open, by the theme's own name for it.
    QString m_panel = QStringLiteral("log");
    // Those beside the panels, which can be open at the same time. Also by the names of the theme.
    QSet<QString> m_docked;
    ChatText m_text;
};

} // namespace ao::app
