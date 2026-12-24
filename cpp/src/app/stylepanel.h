#pragma once

#include "app/courtroom.h"
#include "app/handlers.h"
#include "stage/sprites.h"
#include "ui/screen.h"
#include "viewport/viewport.h"

#include <QObject>
#include <QString>

namespace ao::app {

// How the player's character and text look to everyone, with a picture of it.
class StylePanel : public QObject
{
    Q_OBJECT

public:
    StylePanel(ui::Screen &screen, Courtroom &courtroom, QObject *page);
    Q_DISABLE_COPY_MOVE(StylePanel)
    ~StylePanel() override;

    // Adds what this part of the page shows.
    void addTo(ui::Model &model) const;

private:
    void handleInput();
    void setOption(const QString &name, const QString &value);
    void showPreview();

    ui::Screen &m_screen;
    Courtroom &m_courtroom;
    Handlers m_handlers{m_screen, this};
    viewport::Viewport m_preview;
    stage::SpritePointer m_sprite;
};

} // namespace ao::app
