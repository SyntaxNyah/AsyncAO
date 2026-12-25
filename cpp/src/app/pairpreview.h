#pragma once

#include "app/courtroom.h"
#include "app/placeinput.h"
#include "stage/sprites.h"
#include "ui/screen.h"
#include "viewport/viewport.h"

#include <QObject>
#include <QString>

namespace ao::app {

// The player and their partner on the stage, before the next message shows them. The player can be pulled to another
// place there.
class PairPreview : public QObject
{
    Q_OBJECT

public:
    PairPreview(ui::Screen &screen, Courtroom &courtroom, QObject *panel);
    Q_DISABLE_COPY_MOVE(PairPreview)
    ~PairPreview() override;

private:
    void move(ao2::Offset offset);
    void show();
    // Finds out which emote the partner begins with, for one who has not been on the stage yet.
    void askForPartner(const QString &character);
    [[nodiscard]] stage::SpritePointer pictureOf(const QString &character, const QString &emote);

    Courtroom &m_courtroom;
    viewport::Viewport m_viewport;
    PlaceInput m_input;
    // Where the player was when they were taken.
    ao2::Offset m_start;
    stage::SpritePointer m_own;
    stage::SpritePointer m_partner;
    // Whose first emote was asked for, and what it is; empty until that is known.
    QString m_asked;
    QString m_firstEmote;
};

} // namespace ao::app
