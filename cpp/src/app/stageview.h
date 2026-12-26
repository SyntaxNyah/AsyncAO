#pragma once

#include "app/chattext.h"
#include "stage/stage.h"
#include "timing/timesource.h"
#include "ui/screen.h"
#include "viewport/viewport.h"

#include <QObject>

namespace ao::app {

// What a stage draws on, none of them null. A stage can only be on one screen.
struct StageItems
{
    viewport::Viewport *viewport = nullptr;
    viewport::Viewport *overChatbox = nullptr;
    viewport::Viewport *sticker = nullptr;
    // Whoever comments from the corner.
    viewport::Viewport *comment = nullptr;
};

// A stage and the text of its chatbox, in the places that the theme has for them.
class StageView : public QObject
{
    Q_OBJECT

public:
    // Everything it is given outlives it.
    StageView(ui::Screen &screen, const stage::Stage &stage, const StageItems &items, QObject *parent,
              timing::TimeSource &time = timing::TimeSource::ofComputer());
    Q_DISABLE_COPY_MOVE(StageView)
    ~StageView() override;

private:
    void showText();
    void showComment();

    ui::Screen &m_screen;
    const stage::Stage &m_stage;
    ChatText m_text;
    ChatText m_comment;
};

} // namespace ao::app
