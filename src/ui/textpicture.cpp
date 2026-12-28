// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "ui/textpicture.h"

#include <QFontMetricsF>
#include <QGlyphRun>
#include <QPainter>
#include <QPainterPath>
#include <QRawFont>
#include <QTextLine>

#include <algorithm>
#include <cmath>
#include <ranges>
#include <utility>
#include <vector>

namespace ao::ui {

namespace {

// How a wave rises and falls, in multiples of its thickness.
constexpr double waveHeight = 1.5;
constexpr double halfWave = 3;
constexpr double dashLength = 3;
constexpr double dashGap = 2;
constexpr double shortestDash = 0.01;

double thicknessOf(const ComputedStyle &style, const QFontMetricsF &metrics)
{
    const Length &thickness = style.decoration.thickness;
    return std::max(1.0, thickness.isAuto ? metrics.lineWidth() : thickness.resolveOrZero(style.font.pixelSize()));
}

// How far anything but the shadows reaches around the letters.
double reachOf(const ComputedStyle &style)
{
    double reach = style.stroke.width / 2;
    if (style.decoration.hasLines() && !style.decoration.isPlain()) {
        const QFontMetricsF metrics(style.font);
        const double offset = style.decoration.offset.resolveOrZero(style.font.pixelSize());
        reach = std::max(reach, std::abs(offset) + (thicknessOf(style, metrics) * (waveHeight + 1) * 2));
    }
    return reach;
}

template<typename Use> void forEachLine(const Box &box, Use use)
{
    for (const auto &child : box.children) {
        for (int i = 0; child->text && i < child->text->lineCount(); ++i) {
            use(child->text->lineAt(i), child->rect.topLeft());
        }
    }
}

// One for each line, because filling a path takes longer than all of its parts.
std::vector<QPainterPath> lettersOf(const Box &box)
{
    std::vector<QPainterPath> lines;
    forEachLine(box, [&lines](const QTextLine &line, QPointF place) {
        QPainterPath path;
        const QList<QGlyphRun> runs = line.glyphRuns();
        for (const QGlyphRun &run : runs) {
            const QRawFont font = run.rawFont();
            const QList<quint32> glyphs = run.glyphIndexes();
            const QList<QPointF> positions = run.positions();
            for (qsizetype i = 0; i < glyphs.size(); ++i) {
                path.addPath(font.pathForGlyph(glyphs.at(i)).translated(positions.at(i) + place));
            }
        }
        lines.push_back(std::move(path));
    });
    return lines;
}

// Three times the average of the neighbours is close to what a browser's blur does.
void blurLine(std::vector<float> &line, int radius)
{
    if (radius <= 0) {
        return;
    }
    constexpr int passes = 3;
    const auto size = static_cast<int>(line.size());
    const int width = (2 * radius) + 1;
    std::vector<float> blurred(line.size());
    for (int pass = 0; pass < passes; ++pass) {
        const auto at = [&line](int i) {
            return i >= 0 && std::cmp_less(i, line.size()) ? line[static_cast<std::size_t>(i)] : 0.0F;
        };
        float sum = 0;
        for (int i = -radius; i <= radius; ++i) {
            sum += at(i);
        }
        for (int i = 0; i < size; ++i) {
            blurred[static_cast<std::size_t>(i)] = sum / static_cast<float>(width);
            sum += at(i + radius + 1) - at(i - radius);
        }
        std::swap(line, blurred);
    }
}

uchar toByte(float value)
{
    constexpr float highest = 255;
    return static_cast<uchar>(std::lround(std::clamp(value, 0.0F, highest)));
}

// The picture has one byte for every pixel.
void blur(QImage &picture, double deviation)
{
    // The averages of three boxes of this size spread as much as a bell curve of this deviation.
    const int radius = qRound((std::sqrt((4 * deviation * deviation) + 1) - 1) / 2);
    std::vector<float> line(static_cast<std::size_t>(picture.width()));
    for (int y = 0; y < picture.height(); ++y) {
        const auto row = std::views::counted(picture.scanLine(y), picture.width());
        std::ranges::copy(row, line.begin());
        blurLine(line, radius);
        std::ranges::transform(line, row.begin(), toByte);
    }
    line.resize(static_cast<std::size_t>(picture.height()));
    const auto bytes = std::views::counted(picture.bits(), picture.sizeInBytes());
    const auto stride = static_cast<std::size_t>(picture.bytesPerLine());
    const auto width = static_cast<std::size_t>(picture.width());
    for (std::size_t x = 0; x < width; ++x) {
        for (std::size_t y = 0; y < line.size(); ++y) {
            line[y] = bytes[(y * stride) + x];
        }
        blurLine(line, radius);
        for (std::size_t y = 0; y < line.size(); ++y) {
            bytes[(y * stride) + x] = toByte(line[y]);
        }
    }
}

// An empty picture for this area, on whole pixels of the screen.
TextPicture canvasFor(const QRectF &area, double pixelRatio)
{
    const QRect pixels = QRectF(area.topLeft() * pixelRatio, area.size() * pixelRatio).toAlignedRect();
    TextPicture picture{.image = QImage(pixels.size(), QImage::Format_ARGB32_Premultiplied),
                        .area = QRectF(QPointF(pixels.topLeft()) / pixelRatio, QSizeF(pixels.size()) / pixelRatio)};
    picture.image.fill(Qt::transparent);
    return picture;
}

// Paints in the element's coordinates.
void prepare(QPainter &painter, const TextPicture &picture, double pixelRatio)
{
    painter.setRenderHint(QPainter::Antialiasing);
    painter.scale(pixelRatio, pixelRatio);
    painter.translate(-picture.area.topLeft());
}

void paintShadow(TextPicture &picture, const Box &box, const Shadow &shadow, double pixelRatio)
{
    QImage mask(picture.image.size(), QImage::Format_Alpha8);
    mask.fill(0);
    QPainter onMask(&mask);
    prepare(onMask, picture, pixelRatio);
    onMask.setPen(Qt::black);
    forEachLine(box, [&onMask, &shadow](const QTextLine &line, QPointF place) {
        const QList<QGlyphRun> runs = line.glyphRuns();
        for (const QGlyphRun &run : runs) {
            onMask.drawGlyphRun(place + shadow.offset, run);
        }
    });
    onMask.end();
    blur(mask, shadow.blur * pixelRatio / 2);

    QImage colored(mask.size(), QImage::Format_ARGB32_Premultiplied);
    colored.fill(shadow.color);
    QPainter onColor(&colored);
    onColor.setCompositionMode(QPainter::CompositionMode_DestinationIn);
    onColor.drawImage(QPoint(), mask);
    onColor.end();
    QPainter(&picture.image).drawImage(QPoint(), colored);
}

void paintLine(QPainter &painter, const LineDecoration &decoration, QPointF start, double width, double thickness)
{
    using Style = LineDecoration::Style;
    QPen pen = painter.pen();
    pen.setWidthF(thickness);
    pen.setCapStyle(Qt::FlatCap);
    pen.setStyle(Qt::SolidLine);
    if (decoration.style == Style::Dashed) {
        pen.setDashPattern({dashLength, dashGap});
    } else if (decoration.style == Style::Dotted) {
        // A dash with hardly any length is as round as its ends; Qt leaves out one without any.
        pen.setCapStyle(Qt::RoundCap);
        pen.setDashPattern({shortestDash, 2 - shortestDash});
        start.rx() += thickness / 2;
        width -= thickness;
    }
    painter.setPen(pen);
    const QPointF end = start + QPointF(width, 0);
    if (decoration.style != Style::Wavy) {
        painter.drawLine(start, end);
        if (decoration.style == Style::Double) {
            const QPointF below(0, thickness * 2);
            painter.drawLine(start + below, end + below);
        }
        return;
    }
    painter.save();
    const double height = thickness * waveHeight;
    painter.setClipRect(QRectF(start, QSizeF(width, 0)).adjusted(0, -2 * height, 0, 2 * height));
    QPainterPath wave(start);
    double direction = -1;
    const double step = thickness * halfWave;
    const int steps = qCeil(width / step);
    for (int i = 0; i < steps; ++i) {
        const QPointF from = start + QPointF(i * step, 0);
        wave.quadTo(from + QPointF(step / 2, direction * height), from + QPointF(step, 0));
        direction = -direction;
    }
    painter.drawPath(wave);
    painter.restore();
}

enum class Lines {
    AroundText,
    ThroughText,
};

void paintLines(QPainter &painter, const Box &box, Lines which)
{
    const ComputedStyle &style = box.style;
    const LineDecoration &decoration = style.decoration;
    const QFontMetricsF metrics(style.font);
    const double thickness = thicknessOf(style, metrics);
    painter.setPen(QPen(decoration.color.value_or(style.color)));
    painter.setBrush(Qt::NoBrush);
    forEachLine(box, [&](const QTextLine &line, QPointF place) {
        const QRectF text = line.naturalTextRect().translated(place);
        const double baseline = place.y() + line.y() + line.ascent();
        const auto paintAt
            = [&](double y) { paintLine(painter, decoration, {text.left(), y}, text.width(), thickness); };
        if (which == Lines::ThroughText) {
            paintAt(baseline - metrics.strikeOutPos());
            return;
        }
        if (decoration.isUnderlined) {
            const Length &offset = decoration.offset;
            paintAt(baseline + (thickness / 2)
                    + (offset.isAuto ? metrics.underlinePos() : offset.resolveOrZero(style.font.pixelSize())));
        }
        if (decoration.isOverlined) {
            paintAt(baseline - metrics.ascent());
        }
    });
}

} // namespace

bool hasBlurredTextShadow(const ComputedStyle &style)
{
    return std::ranges::any_of(style.textShadows, [](const Shadow &shadow) { return shadow.blur > 0; });
}

QRectF textAreaOf(const Box &box)
{
    QRectF letters;
    for (const auto &child : box.children) {
        if (child->text) {
            letters |= child->rect;
        }
    }
    if (letters.isEmpty()) {
        return letters;
    }
    const double reach = reachOf(box.style);
    QRectF area = letters.adjusted(-reach, -reach, reach, reach);
    for (const Shadow &shadow : box.style.textShadows) {
        area |= letters.translated(shadow.offset).adjusted(-shadow.blur, -shadow.blur, shadow.blur, shadow.blur);
    }
    return area;
}

TextPicture paintUnderText(const Box &box, double pixelRatio)
{
    const LineDecoration &decoration = box.style.decoration;
    const bool hasLines = !decoration.isPlain() && (decoration.isUnderlined || decoration.isOverlined);
    const bool hasShadows = hasBlurredTextShadow(box.style);
    const QRectF area = textAreaOf(box);
    if ((!hasLines && !hasShadows) || area.isEmpty()) {
        return {};
    }
    TextPicture picture = canvasFor(area, pixelRatio);
    if (hasShadows) {
        for (const Shadow &shadow : box.style.textShadows | std::views::reverse) {
            paintShadow(picture, box, shadow, pixelRatio);
        }
    }
    if (hasLines) {
        QPainter painter(&picture.image);
        prepare(painter, picture, pixelRatio);
        paintLines(painter, box, Lines::AroundText);
    }
    return picture;
}

TextPicture paintOverText(const Box &box, double pixelRatio)
{
    const ComputedStyle &style = box.style;
    const bool hasLine = !style.decoration.isPlain() && style.decoration.isStruckOut;
    const bool hasStroke = style.stroke.width > 0;
    const QRectF area = textAreaOf(box);
    if ((!hasLine && !hasStroke) || area.isEmpty()) {
        return {};
    }
    TextPicture picture = canvasFor(area, pixelRatio);
    QPainter painter(&picture.image);
    prepare(painter, picture, pixelRatio);
    if (hasStroke) {
        const QColor color = style.stroke.color.value_or(style.color);
        const QPen pen(color, style.stroke.width, Qt::SolidLine, Qt::FlatCap, Qt::MiterJoin);
        for (const QPainterPath &line : lettersOf(box)) {
            painter.strokePath(line, pen);
        }
    }
    if (hasLine) {
        paintLines(painter, box, Lines::ThroughText);
    }
    return picture;
}

} // namespace ao::ui
