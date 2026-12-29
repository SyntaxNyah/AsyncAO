// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "ui/placement.h"

#include <algorithm>
#include <cmath>
#include <utility>

namespace ao::ui {

namespace {

double areaOf(const QRectF &area)
{
    return area.width() * area.height();
}

double distanceBetween(const QRectF &one, const QRectF &other)
{
    const double x = std::max({0.0, one.left() - other.right(), other.left() - one.right()});
    const double y = std::max({0.0, one.top() - other.bottom(), other.top() - one.bottom()});
    return std::hypot(x, y);
}

} // namespace

QPointF placeBeside(QSizeF size, const Surroundings &around)
{
    const auto &[anchor, page, avoided, distance] = around;
    // The first of several that are equally good wins.
    QList<double> lefts{anchor.center().x() - (size.width() / 2)};
    QList<double> tops{anchor.top() - distance - size.height(), anchor.bottom() + distance,
                       anchor.center().y() - (size.height() / 2)};
    for (const QRectF &area : avoided) {
        lefts += {area.left() - distance - size.width(), area.right() + distance};
        tops += {area.top() - distance - size.height(), area.bottom() + distance};
    }

    const auto inPage = [&page, size](QPointF place) {
        return QPointF(std::max(page.left(), std::min(place.x(), page.right() - size.width())),
                       std::max(page.top(), std::min(place.y(), page.bottom() - size.height())));
    };
    const auto costOf = [&](QPointF place) {
        const QRectF area(place, size);
        double covered = areaOf(area.intersected(anchor));
        for (const QRectF &other : avoided) {
            covered += areaOf(area.intersected(other));
        }
        return std::pair(std::round(covered), std::round(distanceBetween(area, anchor)));
    };
    QPointF best = inPage({lefts.constFirst(), tops.constFirst()});
    for (const double left : std::as_const(lefts)) {
        for (const double top : std::as_const(tops)) {
            if (const QPointF place = inPage({left, top}); costOf(place) < costOf(best)) {
                best = place;
            }
        }
    }
    return best;
}

} // namespace ao::ui
