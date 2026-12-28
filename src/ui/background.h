// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "ui/values.h"

#include <QHash>
#include <QList>
#include <QString>

#include <optional>
#include <ranges>

namespace ao::ui {

// What a background layer shows: a gradient, or a picture of the theme by the full name of its file.
struct BackgroundImage
{
    std::optional<Gradient> gradient;
    QString picture;
    bool operator==(const BackgroundImage &) const = default;
};

struct BackgroundSize
{
    enum class Kind {
        Lengths,
        Cover,
        Contain,
    };

    Kind kind = Kind::Lengths;
    // Auto keeps the picture's own proportions; percentages are shares of the area that the layer is placed in.
    Length width;
    Length height;
    bool operator==(const BackgroundSize &) const = default;
};

// Where the first tile starts: pixels, plus a share of what is left over when the tile lies in the area.
struct BackgroundPosition
{
    Length x{.isAuto = false};
    Length y{.isAuto = false};
    bool operator==(const BackgroundPosition &) const = default;
};

enum class Repeat {
    Repeat,
    NoRepeat,
    // Whole tiles with gaps between them.
    Space,
    // Whole tiles, made larger or smaller to fit.
    Round,
};

struct BackgroundRepeat
{
    Repeat x = Repeat::Repeat;
    Repeat y = Repeat::Repeat;
    bool operator==(const BackgroundRepeat &) const = default;
};

enum class BackgroundBox {
    BorderBox,
    PaddingBox,
    ContentBox,
    // Only for background-clip: as far as the letters go.
    Text,
};

// Pictures that lie on each other, from the nearest to the farthest. Every other list goes round when there are more.
struct BackgroundLists
{
    QList<BackgroundImage> images;
    QList<BackgroundSize> sizes;
    QList<BackgroundPosition> positions;
    QList<BackgroundRepeat> repeats;
    QList<BackgroundBox> origins;
    QList<BackgroundBox> clips;
    bool operator==(const BackgroundLists &) const = default;
};

// Layers share their lists, which go round when there are more layers than values.
constexpr qsizetype maximumBackgroundLayers = 32;

[[nodiscard]] std::optional<QList<BackgroundImage>> readBackgroundImages(const QString &text, const Units &units);
[[nodiscard]] std::optional<QList<BackgroundSize>> readBackgroundSizes(const QString &text, const Units &units);
[[nodiscard]] std::optional<QList<BackgroundPosition>> readBackgroundPositions(const QString &text, const Units &units);
[[nodiscard]] std::optional<QList<BackgroundRepeat>> readBackgroundRepeats(const QString &text);
// For background-origin and for background-clip.
[[nodiscard]] std::optional<QList<BackgroundBox>> readBackgroundBoxes(const QString &text);

// The name in a value that is one url(...) and nothing else.
[[nodiscard]] std::optional<QString> readPictureUrl(const QString &text);
// "a/b" as "a / b" outside brackets, so that the slash is a word of its own.
[[nodiscard]] QString withSeparateSlashes(const QString &text);

// The longhands that "background: ..." stands for.
[[nodiscard]] QHash<QString, QString> backgroundDeclarations(const QString &value);

[[nodiscard]] QList<BackgroundPosition> between(const QList<BackgroundPosition> &from,
                                                const QList<BackgroundPosition> &to, double progress);
[[nodiscard]] QList<BackgroundSize> between(const QList<BackgroundSize> &from, const QList<BackgroundSize> &to,
                                            double progress);

// The names of pictures in a style sheet or a style attribute: url(name), url("name") or url('name').
struct PictureName
{
    // Where url( starts in the text, and how long the whole call is.
    qsizetype start = 0;
    qsizetype length = 0;
    QString name;
};
[[nodiscard]] QList<PictureName> pictureNamesIn(const QString &text);
// The text with every picture name replaced, which the function gets with the name.
template<typename Rename> [[nodiscard]] QString withPictureNames(QString text, Rename rename)
{
    const QList<PictureName> names = pictureNamesIn(text);
    // From the back, so that the places of the earlier ones stay right.
    for (const PictureName &name : names | std::views::reverse) {
        text.replace(name.start, name.length, QStringLiteral("url(\"%1\")").arg(rename(name)));
    }
    return text;
}

} // namespace ao::ui
