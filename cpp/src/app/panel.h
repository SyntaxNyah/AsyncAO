#pragma once

#include "app/courtroom.h"
#include "app/handlers.h"
#include "ui/screen.h"

#include <QObject>

namespace ao::app {

// The base of the parts that Panels makes for a screen of the courtroom. What only helps one of them is no Panel.
class Panel : public QObject
{
    Q_OBJECT

public:
    Q_DISABLE_COPY_MOVE(Panel)
    ~Panel() override;

    virtual void addTo(ui::Model &model) const = 0;

Q_SIGNALS:
    // addTo() adds something else now.
    void changed();

protected:
    // The screen and the courtroom outlive it.
    Panel(ui::Screen &screen, Courtroom &courtroom, QObject *parent);

    // After a choice, the player can go on with their message at once.
    void goOnWriting() { m_screen.focus(QStringLiteral("say")); }

    ui::Screen &m_screen;
    Courtroom &m_courtroom;
    Handlers m_handlers{m_screen, this};
};

} // namespace ao::app
