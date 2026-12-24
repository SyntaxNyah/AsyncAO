#pragma once

#include "app/courtroom.h"
#include "app/panels.h"
#include "app/pictures.h"
#include "ui/screen.h"
#include "ui/theme.h"

#include <QQuickWindow>
#include <QString>

#include <memory>

namespace ao::app {

// A panel of the courtroom in a window of its own, which the player can put anywhere.
class PanelWindow : public QQuickWindow
{
    Q_OBJECT

public:
    static constexpr QLatin1StringView screenName{"panel"};

    // The panel has the name that the theme gives it.
    PanelWindow(const std::shared_ptr<const ui::Theme> &theme, const QString &panel,
                std::shared_ptr<Courtroom> courtroom, Pictures &pictures);
    Q_DISABLE_COPY_MOVE(PanelWindow)
    ~PanelWindow() override;

    [[nodiscard]] ui::Screen &screen() const { return *m_screen; }

protected:
    void resizeEvent(QResizeEvent *event) override;

private:
    void showPanel();

    QString m_panel;
    std::shared_ptr<Courtroom> m_courtroom;
    // Belongs to the window, and the panels to it.
    ui::Screen *m_screen = nullptr;
    Panels *m_panels = nullptr;
};

} // namespace ao::app
