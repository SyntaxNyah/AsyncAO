#pragma once

#include "app/courtroom.h"
#include "app/handlers.h"
#include "stage/sprites.h"
#include "ui/screen.h"
#include "viewport/viewport.h"

#include <QObject>
#include <QTimer>

#include <array>
#include <optional>
#include <utility>

namespace ao::app {

// Shows the character with the emote that the mouse is on, before the player chooses it. Held, it stays and shows each
// of the emote's pictures.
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
    enum class Kind { Preanimation, Idle, Talking, AfterText };
    // By the names that themes have for them.
    static const std::array<std::pair<QLatin1StringView, Kind>, 4> kinds;
    [[nodiscard]] static std::optional<Kind> kindNamed(const QString &name);

    void hold(qsizetype emote);
    void play(Kind kind);
    [[nodiscard]] stage::SpritePointer picture(Kind kind) const;
    // Whether the emote has that picture; not known at once for the last one.
    [[nodiscard]] bool has(Kind kind) const;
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
    Kind m_kind = Kind::Idle;
    bool m_isHeld = false;
    images::Time m_start{0};
    stage::SpritePointer m_sprite;
    // Of the held one; most emotes have none.
    stage::SpritePointer m_afterText;
};

} // namespace ao::app
