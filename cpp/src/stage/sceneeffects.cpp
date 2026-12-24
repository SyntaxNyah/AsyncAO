#include "stage/sceneeffects.h"

#include "stage/scaling.h"

#include <algorithm>

namespace ao::stage {

void SceneEffects::clear()
{
    m_shown.reset();
    m_isFlashing = false;
}

void SceneEffects::shake(Time now)
{
    m_shakes.fill(viewport::randomShake(now), static_cast<qsizetype>(Shaken::Partner) + 1);
    for (viewport::Shake &shake : m_shakes) {
        shake = viewport::randomShake(now);
    }
}

void SceneEffects::flash()
{
    m_shown.reset();
    ++m_flashes;
    m_isFlashing = true;
}

void SceneEffects::show(const PreparedEffect &effect, const courtroom::ChatMessage &message,
                        courtroom::PictureScaling usualScaling, Time now)
{
    m_shown.reset();
    if (effect.picture == nullptr) {
        return;
    }
    const courtroom::EffectLook &look = effect.look;
    viewport::Layer layer{.picture = {},
                          .start = now,
                          .fit = look.isStretched ? viewport::Fit::Stretch : viewport::Fit::Height,
                          .scaling = scalingOf(look.scaling, usualScaling),
                          .isMirrored = look.isMirroredWithSpeaker && message.isFlipped};
    if (look.isMovedWithSpeaker) {
        constexpr double percent = 100;
        layer.offset = {message.offset.x / percent, message.offset.y / percent};
    }
    m_shown = {.effect = effect, .layer = layer};
}

bool SceneEffects::isShaking(Time now) const
{
    return !m_shakes.isEmpty() && now < m_shakes.constFirst().start + viewport::lengthOf(m_shakes.constFirst());
}

std::optional<viewport::Shake> SceneEffects::shakeOf(Shaken thing, Time now) const
{
    return isShaking(now) ? std::optional(m_shakes.at(static_cast<qsizetype>(thing))) : std::nullopt;
}

std::optional<SceneEffects::Time> SceneEffects::endOfEffect() const
{
    if (!m_shown || !m_shown->effect.look.goesAway || m_shown->effect.look.loops) {
        return std::nullopt;
    }
    const Sprite &sprite = *m_shown->effect.picture;
    if (!sprite.isDone || sprite.picture.isEmpty()) {
        return std::nullopt;
    }
    const auto longest = m_shown->effect.look.longestFrame;
    const Time length = longest.count() > 0 ? sprite.picture.withFramesUpTo(longest).length() : sprite.picture.length();
    return m_shown->layer.start + length;
}

QList<viewport::Layer> SceneEffects::layers(courtroom::EffectLook::Place place, Time now) const
{
    if (!m_shown || m_shown->effect.look.place != place || m_shown->effect.picture->picture.isEmpty()) {
        return {};
    }
    if (const auto end = endOfEffect(); end && now >= *end) {
        return {};
    }
    const courtroom::EffectLook &look = m_shown->effect.look;
    viewport::Layer layer = m_shown->layer;
    // It can still be growing.
    layer.picture = m_shown->effect.picture->picture.playing(look.loops ? 0 : 1);
    if (look.longestFrame.count() > 0) {
        layer.picture = layer.picture.withFramesUpTo(look.longestFrame);
    }
    return {layer};
}

std::optional<SceneEffects::Time> SceneEffects::nextEnd(Time now) const
{
    std::optional<Time> next;
    if (isShaking(now)) {
        next = m_shakes.constFirst().start + viewport::lengthOf(m_shakes.constFirst());
    }
    if (const auto end = endOfEffect(); end && *end > now) {
        next = std::min(next.value_or(*end), *end);
    }
    return next;
}

} // namespace ao::stage
