// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include <QList>
#include <QPointF>
#include <QRectF>
#include <QSizeF>

namespace ao::ui {

struct Surroundings
{
    // What it belongs to and should be close to.
    QRectF anchor;
    // It never reaches out of this.
    QRectF page;
    // What it should not cover.
    QList<QRectF> avoided;
    // How far it stays away from all of them.
    double distance = 0;
};

// Where something of this size goes: above its anchor or below it, or else the closest place where it covers nothing
// that it should not. Without such a place it covers as little as possible.
[[nodiscard]] QPointF placeBeside(QSizeF size, const Surroundings &around);

} // namespace ao::ui
