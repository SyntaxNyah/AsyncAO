// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "app/courtroompart.h"
#include "app/pathinput.h"
#include "stage/sprites.h"
#include "viewport/viewport.h"

#include <QString>

namespace ao::app {

// How the player's character and text look to everyone, with a picture of it.
class StylePart : public CourtroomPart
{
    Q_OBJECT

public:
    StylePart(ui::Screen &screen, Courtroom &courtroom, QObject *page);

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
