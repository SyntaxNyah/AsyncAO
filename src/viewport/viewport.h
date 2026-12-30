// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "timing/timesource.h"
#include "viewport/layer.h"

#include <QList>
#include <QQuickRhiItem>

#include <optional>

namespace ao::viewport {

// The courtroom scene: any number of pictures over each other, still or moving, usually on black. The finished scene is
// kept in one texture, of which only the areas that change are drawn again. Nothing is drawn while nothing changes.
// Text and chatboxes are items of their own in front of it, so that a new letter leaves the scene alone.
class Viewport : public QQuickRhiItem
{
    Q_OBJECT

public:
    // What is behind all layers. A clear one shows the items behind it.
    enum class Ground { Black, Clear };

    explicit Viewport(QQuickItem *parent = nullptr, Ground ground = Ground::Black,
                      timing::TimeSource &time = timing::TimeSource::ofComputer());

    // What its clock follows.
    [[nodiscard]] timing::TimeSource &time() const { return m_time; }

    // The whole scene, those in front last. Setting it again with small changes costs no more than the changes.
    void setLayers(const QList<Layer> &layers);
    [[nodiscard]] const QList<Layer> &layers() const { return m_layers; }
    // What is likely to be set after that. Its pictures are copied to the graphics card in advance.
    void setNextLayers(const QList<Layer> &layers);
    [[nodiscard]] const QList<Layer> &nextLayers() const { return m_nextLayers; }

    // The clock that layers start by.
    [[nodiscard]] images::Time now() const;
    // Stops that clock, and with it every picture that moves.
    void setPaused(bool isPaused);
    // The moment that the frame being drawn shows.
    [[nodiscard]] images::Time shownTime() const { return m_shownTime; }

protected:
    QQuickRhiItemRenderer *createRenderer() override;
    void updatePolish() override;
    void itemChange(ItemChange change, const ItemChangeData &data) override;

private:
    void showNow();

    Ground m_ground;
    QList<Layer> m_layers;
    QList<Layer> m_nextLayers;
    timing::TimeSource &m_time;
    // Since when the clock runs; nothing while it is paused.
    std::optional<timing::Clock::time_point> m_runsSince;
    images::Time m_timeBefore{0};
    images::Time m_shownTime{0};
    // Runs out when the next frame of any layer is due.
    timing::Alarm m_nextFrame{m_time, this};
};

} // namespace ao::viewport
