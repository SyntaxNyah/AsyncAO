#pragma once

#include "app/commandhints.h"
#include "app/panel.h"

namespace ao::app {

// The out-of-character chat.
class OocPanel : public Panel
{
    Q_OBJECT

public:
    OocPanel(ui::Screen &screen, Courtroom &courtroom, QObject *page);

    void addTo(ui::Model &model) const override;

private:
    void list();

    CommandHints m_hints;
    // The lines and the pieces of their texts.
    ui::Model::Lists m_lists;
};

} // namespace ao::app
