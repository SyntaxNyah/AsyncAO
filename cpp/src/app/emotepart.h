#pragma once

#include "app/courtroompart.h"

namespace ao::app {

// The emotes of the character, and choosing one.
class EmotePart : public CourtroomPart
{
    Q_OBJECT

public:
    EmotePart(ui::Screen &screen, Courtroom &courtroom, QObject *page);

    void addTo(ui::Model &model) const override;
};

} // namespace ao::app
