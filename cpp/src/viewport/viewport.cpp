#include "viewport/viewport.h"

#include "viewport/scenerenderer.h"

#include <QAccessibilityHints>
#include <QGuiApplication>
#include <QStyleHints>

#include <algorithm>
#include <optional>

namespace ao::viewport {

Viewport::Viewport(QQuickItem *parent, Ground ground, timing::TimeSource &time)
    : QQuickRhiItem(parent), m_ground(ground), m_time(time), m_runsSince(time.now())
{
    setAlphaBlending(ground == Ground::Clear);
    // Qt's own render target forgets the picture before every draw.
    setAutoRenderTarget(false);
    connect(&m_nextFrame, &timing::Alarm::rang, this, &Viewport::showNow);
}

void Viewport::setLayers(const QList<Layer> &layers)
{
    m_layers = layers;
    if (QGuiApplication::styleHints()->accessibility()->motionPreference() == Qt::MotionPreference::ReducedMotion) {
        for (Layer &layer : m_layers) {
            layer.look = look::atRest(layer.look);
        }
    }
    showNow();
}

void Viewport::setNextLayers(const QList<Layer> &layers)
{
    m_nextLayers = layers;
    update();
}

images::Time Viewport::now() const
{
    return m_runsSince ? m_timeBefore + std::chrono::duration_cast<images::Time>(m_time.now() - *m_runsSince)
                       : m_timeBefore;
}

void Viewport::setPaused(bool isPaused)
{
    if (isPaused != m_runsSince.has_value()) {
        return;
    }
    if (isPaused) {
        m_timeBefore = now();
        m_runsSince.reset();
        m_nextFrame.stop();
    } else {
        m_runsSince = m_time.now();
        polish();
    }
}

QQuickRhiItemRenderer *Viewport::createRenderer()
{
    return new SceneRenderer(m_ground == Ground::Clear ? Qt::transparent : Qt::black);
}

void Viewport::showNow()
{
    polish();
    update();
}

// Right before a frame is drawn, so all layers show the same moment, and the clock rests while the window is hidden.
void Viewport::updatePolish()
{
    m_shownTime = now();
    m_nextFrame.stop();
    if (!isVisible()) {
        return;
    }
    std::optional<images::Time> next;
    for (const Layer &layer : std::as_const(m_layers)) {
        if (layer.picture.isEmpty()) {
            continue;
        }
        if (const auto movement = nextMovementAfter(layer, m_shownTime)) {
            next = std::min(next.value_or(*movement), *movement);
        }
        if (const auto change = layer.picture.nextChangeAfter(m_shownTime - layer.start)) {
            next = std::min(next.value_or(*change + layer.start), *change + layer.start);
        }
    }
    if (next && m_runsSince) {
        m_nextFrame.start(std::chrono::ceil<std::chrono::milliseconds>(*next - m_shownTime));
    }
}

void Viewport::itemChange(ItemChange change, const ItemChangeData &data)
{
    if (change == ItemVisibleHasChanged && isVisible()) {
        showNow();
    }
    QQuickRhiItem::itemChange(change, data);
}

} // namespace ao::viewport

#include "moc_viewport.cpp"
