// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "viewport/shownlook.h"

#include <algorithm>
#include <array>
#include <cmath>
#include <numbers>

// The numbers are those of AsyncAO 2, so that everyone sees the same.
namespace ao::viewport {

using std::chrono::milliseconds;

namespace {

constexpr double wholeTurn = 360;

// How often the period went by.
quint32 countOf(images::Time time, milliseconds period)
{
    return static_cast<quint32>(std::max(time / images::Time(period), 0.0));
}

// How long ago it last began.
images::Time sinceStart(images::Time time, milliseconds period)
{
    return images::Time(std::fmod(std::max(time.count(), 0.0), images::Time(period).count()));
}

// From 0 to 1, again and again.
double shareOf(images::Time time, milliseconds period)
{
    return sinceStart(time, period) / images::Time(period);
}

double angleOf(images::Time time, milliseconds period)
{
    return 2 * std::numbers::pi * shareOf(time, period);
}

double secondsOf(images::Time time)
{
    return std::chrono::duration<double>(time).count();
}

// "lowbias32" by Chris Wellons.
constexpr quint32 scrambled(quint32 number)
{
    constexpr quint32 first = 0x7feb352d;
    constexpr quint32 second = 0x846ca68b;
    constexpr int half = 16;
    constexpr int lessThanHalf = 15;
    number ^= number >> half;
    number *= first;
    number ^= number >> lessThanHalf;
    number *= second;
    return number ^ (number >> half);
}

quint32 scrambled(images::Time time, milliseconds step)
{
    return scrambled(countOf(time, step));
}

QVector4D vectorOf(const QColor &color, double opacity = 1)
{
    return {color.redF(), color.greenF(), color.blueF(), static_cast<float>(opacity)};
}

QVector4D rainbowAt(images::Time time)
{
    constexpr milliseconds period{2633};
    constexpr double paleness = 60.0 / 255;
    const QColor color = QColor::fromHsvF(static_cast<float>(shareOf(time, period)), 1, 1);
    const auto lifted = [](float part) { return static_cast<float>(paleness + (part * (1 - paleness))); };
    return {lifted(color.redF()), lifted(color.greenF()), lifted(color.blueF()), 1};
}

// How far a movement goes at most.
double reachOf(QSizeF stage)
{
    constexpr double shares = 7;
    return stage.width() / shares;
}

constexpr milliseconds movementTime{3500};

QPointF wobble(images::Time time, QSizeF stage)
{
    constexpr milliseconds across{1700};
    constexpr milliseconds down{2550};
    constexpr double shares = 40;
    constexpr double flatness = 0.6;
    const double reach = stage.width() / shares;
    return {reach * std::sin(angleOf(time, across)), reach * flatness * std::sin(angleOf(time, down))};
}

QPointF movement(look::Motion motion, images::Time time, QSizeF stage)
{
    constexpr double flatness = 0.55;
    const double reach = reachOf(stage);
    const double angle = angleOf(time, movementTime);
    switch (motion) {
    case look::Motion::None:
        break;
    case look::Motion::Orbit:
        return {reach * std::cos(angle), reach * flatness * std::sin(angle)};
    case look::Motion::Bounce: {
        constexpr double height = 0.8;
        return {0, -reach * height * std::abs(std::sin(angle))};
    }
    case look::Motion::Sway:
        return {reach * std::sin(angle), 0};
    case look::Motion::Drift:
        return {reach * std::sin(angle), reach / 2 * std::sin(2 * angle)};
    case look::Motion::Shake: {
        constexpr int faster = 6;
        constexpr double size = 0.25;
        constexpr double unevenness = 1.7;
        const double fast = angleOf(time, movementTime / faster);
        return {reach * size * std::sin(fast), reach * size * std::sin(fast * unevenness)};
    }
    case look::Motion::Spiral: {
        constexpr double closest = 0.4;
        const double distance = reach * (closest + ((1 - closest) * std::abs(std::sin(angle / 2))));
        return {distance * std::cos(angle), distance * flatness * std::sin(angle)};
    }
    case look::Motion::Pendulum: {
        constexpr double height = 0.25;
        return {reach * std::sin(angle), -reach * height * std::abs(std::cos(angle))};
    }
    }
    return {};
}

QPointF alongPath(const QList<QPoint> &path, images::Time time, QSizeF stage)
{
    constexpr double halfGrid = 8;
    const double place = shareOf(time, movementTime) * static_cast<double>(path.size());
    const auto from = static_cast<qsizetype>(place);
    const QPointF start = path.at(from);
    const QPointF end = path.at((from + 1) % path.size());
    return (start + ((end - start) * (place - static_cast<double>(from)))) * reachOf(stage) / halfGrid;
}

// How far the colors of a glitch lie apart, and how far it jumps.
struct GlitchMoment
{
    double apart = 0;
    double jump = 0;
};

GlitchMoment glitchAt(look::Glitch glitch, images::Time time, QSizeF stage)
{
    constexpr double shares = 220;
    constexpr double least = 2;
    constexpr double pace = 7;
    double apart = std::max(stage.height() / shares, least);
    apart += apart * std::abs(std::sin(secondsOf(time) * pace));
    const auto jump = [time](milliseconds period, milliseconds length, double distance) {
        if (sinceStart(time, period) >= length) {
            return 0.0;
        }
        return countOf(time, period) % 2 == 0 ? -distance : distance;
    };
    constexpr milliseconds usualPeriod{1300};
    constexpr milliseconds usualLength{90};
    constexpr double usualJump = 3;
    switch (glitch) {
    case look::Glitch::None:
        return {};
    case look::Glitch::Heavy: {
        constexpr milliseconds period{700};
        constexpr milliseconds length{150};
        constexpr double distance = 4;
        apart *= 2;
        return {.apart = apart, .jump = jump(period, length, distance * apart)};
    }
    case look::Glitch::Echo:
        return {.apart = 2 * apart, .jump = jump(usualPeriod, usualLength, usualJump * apart)};
    case look::Glitch::Classic:
    case look::Glitch::Torn:
    case look::Glitch::Static:
        break;
    }
    return {.apart = apart, .jump = jump(usualPeriod, usualLength, usualJump * apart)};
}

constexpr milliseconds staticStep{50};

double flicker(images::Time time)
{
    constexpr quint32 dropsOneIn = 24;
    constexpr double dropped = 0.35;
    constexpr quint32 least = 70;
    constexpr quint32 most = 100;
    constexpr int usedBits = 8;
    const quint32 chance = scrambled(time, staticStep);
    return chance % dropsOneIn == 0 ? dropped : (least + ((chance >> usedBits) % (most - least))) / double{most};
}

// The bands of a torn picture, of which two in three are moved.
void addTorn(QList<Copy> &copies, const Copy &whole, double apart, images::Time time)
{
    constexpr milliseconds step{45};
    constexpr quint32 bands = 8;
    constexpr quint32 salt = 0x9e3779b9;
    constexpr quint32 staysOneIn = 3;
    constexpr double farthest = 3;
    constexpr quint32 steps = 1000;
    const quint32 now = scrambled(time, step);
    for (quint32 i = 0; i < bands; ++i) {
        Copy band = whole;
        band.top = static_cast<double>(i) / bands;
        band.bottom = static_cast<double>(i + 1) / bands;
        if (const quint32 chance = scrambled(now + (i * salt)); chance % staysOneIn != 0) {
            const double share = (2 * static_cast<double>(chance / staysOneIn % (steps + 1)) / steps) - 1;
            band.moved.rx() += farthest * apart * share;
        }
        copies.append(band);
    }
}

void addGhosts(QList<Copy> &copies, const look::Look &look, double apart, images::Time time)
{
    constexpr double opacity = 150.0 / 255;
    const look::GlitchColors colors
        = look.glitchColors.value_or(look::GlitchColors{.left = QColor(Qt::red), .right = QColor(Qt::blue)});
    QPointF left(-apart, 0);
    QPointF right(apart, 0);
    if (look.glitch == look::Glitch::Static) {
        quint32 chance = scrambled(time, staticStep);
        const auto next = [&chance] {
            constexpr quint32 values = 16;
            const double share = static_cast<double>(chance % values) / (values - 1);
            chance /= values;
            return share;
        };
        const double reach = 2 * apart;
        left = {left.x() - (reach * next()), reach * (next() - (1.0 / 2))};
        right = {right.x() + (reach * next()), reach * (next() - (1.0 / 2))};
    }
    const auto add = [&](double distance, double strength) {
        copies.append({.moved = left * distance, .color = vectorOf(colors.left, strength)});
        copies.append({.moved = right * distance, .color = vectorOf(colors.right, strength)});
    };
    if (look.glitch == look::Glitch::Echo) {
        constexpr double farther = 3;
        add(farther, opacity / farther);
    }
    add(1, opacity);
}

void addShapes(QList<Copy> &copies, const look::Look &look, QSizeF stage)
{
    constexpr double shares = 170;
    constexpr double least = 2;
    const double width = std::max(stage.height() / shares, least);
    if (look.hasShadow) {
        constexpr double distance = 3;
        constexpr double opacity = 110.0 / 255;
        copies.append({.moved = QPointF(width, width) * distance,
                       .kind = Copy::Kind::Shape,
                       .color = vectorOf(Qt::black, opacity)});
    }
    if (look.outline) {
        constexpr double opacity = 235.0 / 255;
        constexpr std::array directions{QPointF(-1, 0),  QPointF(1, 0),  QPointF(0, -1), QPointF(0, 1),
                                        QPointF(-1, -1), QPointF(-1, 1), QPointF(1, -1), QPointF(1, 1)};
        for (const QPointF &direction : directions) {
            copies.append(
                {.moved = direction * width, .kind = Copy::Kind::Shape, .color = vectorOf(*look.outline, opacity)});
        }
    }
}

} // namespace

ShownLook lookAt(const look::Look &look, images::Time time, QSizeF stage)
{
    constexpr double percent = 100;
    ShownLook shown{
        .angle = static_cast<double>(look.rotation), .filter = look.filter, .paint = std::nullopt, .copies = {}};
    if (look.spins) {
        constexpr milliseconds turnTime{4000};
        shown.angle = std::fmod(shown.angle + (shareOf(time, turnTime) * wholeTurn), wholeTurn);
    }

    Copy whole{.moved = {}, .kind = look.glows ? Copy::Kind::Glowing : Copy::Kind::Usual};
    if (look.isRainbow) {
        whole.color = rainbowAt(time);
    } else if (look.tint && look.filter == look::Filter::Grayscale) {
        shown.filter = look::Filter::None;
        shown.paint = Paint{.upper = *look.tint,
                            .lower = look.split ? look.split->color : *look.tint,
                            .split = look.split ? look.split->from / percent : 1};
    } else if (look.tint) {
        whole.color = vectorOf(*look.tint);
    }
    whole.color *= static_cast<float>(look.brightness / percent);
    double opacity = look.opacity / percent;
    if (look.glitch == look::Glitch::Static) {
        opacity *= flicker(time);
    }
    whole.color.setW(static_cast<float>(opacity));

    addShapes(shown.copies, look, stage);
    const double apart = glitchAt(look.glitch, time, stage).apart;
    constexpr milliseconds tornPeriod{900};
    constexpr milliseconds tornLength{140};
    if (look.glitch == look::Glitch::Torn && shown.angle == 0 && sinceStart(time, tornPeriod) < tornLength) {
        addTorn(shown.copies, whole, apart, time);
    } else {
        shown.copies.append(whole);
    }
    if (look.glitch != look::Glitch::None) {
        addGhosts(shown.copies, look, apart, time);
    }
    return shown;
}

QRectF areaWithLook(const look::Look &look, const QRectF &area, images::Time time, QSizeF stage)
{
    constexpr double percent = 100;
    QRectF moved(QPointF(), area.size() * (look.scale / percent));
    moved.moveCenter(area.center());
    if (look.wobbles) {
        moved.translate(wobble(time, stage));
    }
    moved.translate(look.path.isEmpty() ? movement(look.motion, time, stage) : alongPath(look.path, time, stage));
    moved.translate(glitchAt(look.glitch, time, stage).jump, 0);
    return moved;
}

} // namespace ao::viewport
