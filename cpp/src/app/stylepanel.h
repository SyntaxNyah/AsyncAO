#pragma once

#include "app/panel.h"
#include "app/pathinput.h"
#include "stage/sprites.h"
#include "viewport/viewport.h"

#include <QString>

namespace ao::app {

// How the player's character and text look to everyone, with a picture of it.
class StylePanel : public Panel
{
    Q_OBJECT

public:
    StylePanel(ui::Screen &screen, Courtroom &courtroom, QObject *page);

    void addTo(ui::Model &model) const override;

private:
    void handleInput();
    void setPath(const QList<QPoint> &path);
    void setOption(const QString &name, const QString &value);
    void showPreview();

    viewport::Viewport m_preview;
    PathInput m_path;
    stage::SpritePointer m_sprite;
};

} // namespace ao::app
