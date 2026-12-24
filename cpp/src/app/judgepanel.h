#pragma once

#include "app/courtroom.h"
#include "app/handlers.h"
#include "ui/screen.h"
#include "viewport/viewport.h"

#include <QObject>

namespace ao::app {

// The health of both sides, what a judge can do, and the announcements that everyone sees.
class JudgePanel : public QObject
{
    Q_OBJECT

public:
    JudgePanel(ui::Screen &screen, Courtroom &courtroom, QObject *page);
    Q_DISABLE_COPY_MOVE(JudgePanel)
    ~JudgePanel() override;

    // Adds what this part of the page shows.
    void addTo(ui::Model &model) const;

private:
    void showPictures();

    ui::Screen &m_screen;
    Courtroom &m_courtroom;
    Handlers m_handlers{m_screen, this};
    // The background's own ones, over the stage.
    viewport::Viewport m_announcement{nullptr, viewport::Viewport::Ground::Clear};
    viewport::Viewport m_testimony{nullptr, viewport::Viewport::Ground::Clear};
    int m_shownNumber = 0;
    stage::SpritePointer m_shownTestimony;
};

} // namespace ao::app
