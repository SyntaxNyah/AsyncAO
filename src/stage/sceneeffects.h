// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "courtroom/chatmessage.h"
#include "courtroom/effectfile.h"
#include "courtroom/picturescaling.h"
#include "stage/sprites.h"
#include "viewport/layer.h"

#include <QList>

#include <optional>

namespace ao::stage {

// An effect or a flash of a message with what its file says about it.
struct PreparedEffect
{
    // Null when the message does not use it.
    SpritePointer picture;
    courtroom::EffectLook look;
};

// What a message does to the whole scene: it shakes, it flashes, and one effect at a time lies over it or in it. Times
// are on the viewport's clock.
class SceneEffects
{
public:
    using Time = images::Time;

    // Removes the effects of the last message.
    void clear();
    void shake(Time now);
    // Takes the place of the one before. Without a picture there is just none.
    void show(const PreparedEffect &effect, bool isFlipped, QPointF speakerPlace,
              courtroom::PictureScaling usualScaling, Time now);
    // One that only the theme shows, because nobody has a picture for it.
    void flash();

    [[nodiscard]] bool isShaking(Time now) const;
    // Counts them; 0 for none in this message.
    [[nodiscard]] int flashes() const { return m_isFlashing ? m_flashes : 0; }

    // Each in its own way; nothing while it does not shake.
    enum class Shaken { Background, Speaker, Partner };
    [[nodiscard]] std::optional<viewport::Shake> shakeOf(Shaken thing, Time now) const;
    [[nodiscard]] QList<viewport::Layer> layers(courtroom::EffectLook::Layer place, Time now) const;
    // When something ends; nothing when that does not matter.
    [[nodiscard]] std::optional<Time> nextEnd(Time now) const;

private:
    struct Shown
    {
        PreparedEffect effect;
        viewport::Layer layer;
    };

    // When its last frame is over; nothing for one that stays, or is still being decoded.
    [[nodiscard]] std::optional<Time> endOfEffect() const;

    // The index is a SceneEffects::Shaken.
    QList<viewport::Shake> m_shakes;
    std::optional<Shown> m_shown;
    int m_flashes = 0;
    bool m_isFlashing = false;
};

} // namespace ao::stage
