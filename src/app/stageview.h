// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "app/chattext.h"
#include "stage/stage.h"
#include "stage/viewports.h"
#include "timing/timesource.h"
#include "ui/screen.h"

#include <QObject>

namespace ao::app {

// A stage and the text of its chatbox, in the places that the theme has for them.
class StageView : public QObject
{
    Q_OBJECT

public:
    // Everything it is given outlives it. Without viewports there is only the text.
    StageView(ui::Screen &screen, const stage::Stage &stage, stage::Viewports *viewports, QObject *parent,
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
