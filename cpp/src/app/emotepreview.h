#pragma once

#include "app/courtroom.h"
#include "app/handlers.h"
#include "stage/sprites.h"
#include "ui/screen.h"
#include "viewport/viewport.h"

#include <QObject>
#include <QTimer>

namespace ao::app {

// Shows the character with the emote that the mouse is on, before the player chooses it.
class EmotePreview : public QObject
{
    Q_OBJECT

public:
    EmotePreview(ui::Screen &screen, Courtroom &courtroom, QObject *page);
    Q_DISABLE_COPY_MOVE(EmotePreview)
    ~EmotePreview() override;

    // Adds what this part of the page shows.
    void addTo(ui::Model &model) const;

Q_SIGNALS:
    void changed();

private:
    void look();
    void leave();
    void show();

    Courtroom &m_courtroom;
    Handlers m_handlers;
    viewport::Viewport m_viewport{nullptr, viewport::Viewport::Ground::Clear};
    // Nothing is loaded for emotes that the mouse only passes.
    QTimer m_rest;
    // Its place in the list, from 0.
    qsizetype m_wanted = 0;
    // The character that is being looked at; empty for none.
    QString m_character;
    stage::SpritePointer m_sprite;
};

} // namespace ao::app
