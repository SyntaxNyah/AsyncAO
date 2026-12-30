// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "ui/background.h"
#include "ui/borderimage.h"
#include "ui/fonts.h"
#include "ui/values.h"

#include <QColor>
#include <QFont>
#include <QHash>
#include <QList>
#include <QSizeF>
#include <QString>

#include <algorithm>
#include <chrono>
#include <optional>

namespace ao::ui {

// Property names and values as written; shorthands are already split into their parts.
using Declarations = QHash<QString, QString>;

enum class Display {
    None,
    Block,
    // Shares its lines with the text around it.
    Inline,
    Flex,
    Grid,
};

enum class Direction {
    Row,
    RowReverse,
    Column,
    ColumnReverse,
};

enum class Align {
    Auto,
    Stretch,
    Start,
    Center,
    End,
    SpaceBetween,
    SpaceAround,
    SpaceEvenly,
    Baseline,
};

enum class Overflow {
    Visible,
    Hidden,
    Scroll,
};

// Whether the elements inside can ask for its size in @container rules.
enum class ContainerType {
    Normal,
    // Only the width can be asked about.
    InlineSize,
    Size,
};

// Where something in a line stands in comparison with the text around it.
struct VerticalAlign
{
    enum class Kind {
        Baseline,
        Sub,
        Super,
        Top,
        Middle,
        Bottom,
        Length,
    };
    Kind kind = Kind::Baseline;
    Length length{};

    bool operator==(const VerticalAlign &) const = default;
};

// How a picture fills its element.
enum class Fit {
    Fill,
    Contain,
    Cover,
    // In its own size.
    None,
    // Like Contain, but never larger than its own size.
    ScaleDown,
};

enum class Position {
    Static,
    Relative,
    Absolute,
    // Like Absolute, but it stays where it is while the page scrolls.
    Fixed,
    Sticky,
};

// The width of a grid column or the height of a row.
struct Track
{
    enum class Kind {
        Length,
        Fraction,
        Content,
    };

    Kind kind = Kind::Content;
    // Set for a length, and the lower limit for the others.
    Length length;
    double fraction = 0;
    bool operator==(const Track &) const = default;
};

struct TrackList
{
    QList<Track> tracks;
    // The tracks repeat as often as they fit.
    bool fills = false;
    // Tracks that stay empty are left out when repeating.
    bool dropsEmpty = false;
    // The names in brackets, each with the line it stands for, counted from 1.
    QList<std::pair<QString, int>> lineNames{}; // NOLINT(readability-redundant-member-init)
    bool operator==(const TrackList &) const = default;
};

// CSS lets every client choose where grids end. Without an end, one number in a theme could ask for all memory.
constexpr int lastGridLine = 1000;

// Where a grid item goes. Lines count from 1, or from the end back from -1, and 0 lets the grid choose.
struct GridLines
{
    int start = 0;
    int end = 0;
    int span = 1;
    // Lines given by name, which are looked up when the grid is laid out.
    QString startName{}; // NOLINT(readability-redundant-member-init)
    QString endName{}; // NOLINT(readability-redundant-member-init)
    bool operator==(const GridLines &) const = default;

    [[nodiscard]] int trackCount() const { return end > 0 ? std::max(1, end - std::max(1, start)) : span; }
};

// One name of grid-template-areas, with the lines around it.
struct GridArea
{
    QString name;
    int top = 1;
    int bottom = 2;
    int left = 1;
    int right = 2;
    bool operator==(const GridArea &) const = default;
};

struct GridAreas
{
    QList<GridArea> named;
    int rows = 0;
    int columns = 0;
    bool operator==(const GridAreas &) const = default;
};

struct Transition
{
    QString property;
    std::chrono::milliseconds duration{0};
    std::chrono::milliseconds delay{0};
    Timing timing;
};

struct Animation
{
    QString name;
    std::chrono::milliseconds duration{0};
    std::chrono::milliseconds delay{0};
    Timing timing;
    double iterations = 1;
    bool startsReversed = false;
    bool alternates = false;
    bool fillsBefore = false;
    bool fillsAfter = false;
    bool isPaused = false;
};

// What becomes of the spaces and line breaks of a text.
enum class Spaces {
    Collapse,
    Preserve,
    // Line breaks stay, and spaces run together.
    PreserveLines,
};

// Where a line may be broken inside a word.
enum class WordBreak {
    Normal,
    BreakAll,
    KeepAll,
};

// How a side of a border or an outline is drawn. The shader knows these numbers.
enum class LineStyle {
    Solid,
    Dashed,
    Dotted,
    Double,
    // No line, and no room for one.
    None,
};

// The lines under, over and through a text.
struct LineDecoration
{
    enum class Style {
        Solid,
        Double,
        Dotted,
        Dashed,
        Wavy,
    };

    bool isUnderlined = false;
    bool isOverlined = false;
    bool isStruckOut = false;
    // Without one, they have the colour of the text.
    std::optional<QColor> color;
    Style style = Style::Solid;
    // Automatic sizes are those of the font.
    Length thickness;
    Length offset;
    bool operator==(const LineDecoration &) const = default;

    [[nodiscard]] bool hasLines() const { return isUnderlined || isOverlined || isStruckOut; }
    // Whether the font can draw them, which costs nothing.
    [[nodiscard]] bool isPlain() const { return !color && style == Style::Solid && thickness.isAuto && offset.isAuto; }
};

// A line along the edges of the letters.
struct TextStroke
{
    double width = 0;
    // Without one, it has the colour of the text.
    std::optional<QColor> color;
    bool operator==(const TextStroke &) const = default;
};

constexpr double halfPercent = 50;

struct ComputedStyle
{
    // Whether "inherit" took a value that is not inherited, so that only the parent can say what it is.
    bool takesFromParent = false;
    // Whether a value was given in vw, vh, vmin or vmax, or with light-dark(): something that can change for all.
    bool dependsOnViewport = false;

    QHash<QString, QString> variables;

    Display display = Display::Block;
    // Beside the text around it: "inline", and "inline-block" and the like.
    bool standsInLine = false;
    VerticalAlign verticalAlign;
    ContainerType containerType = ContainerType::Normal;
    QStringList containerNames;
    Direction direction = Direction::Row;
    bool wraps = false;
    Align justifyContent = Align::Start;
    Align alignItems = Align::Stretch;
    Align alignSelf = Align::Auto;
    // Where the lines of a flex box that wraps, or the tracks of a grid, lie across.
    Align alignContent = Align::Stretch;
    Align justifyItems = Align::Stretch;
    Align justifySelf = Align::Auto;
    bool wrapsReverse = false;
    bool gridFlowsByColumn = false;
    // Items fill holes that earlier ones left.
    bool gridFillsHoles = false;
    // The sizes of tracks that the templates do not name.
    TrackList autoColumns;
    TrackList autoRows;
    GridAreas areas;
    Length rowGap{.isAuto = false};
    Length columnGap{.isAuto = false};
    double grow = 0;
    double shrink = 1;
    Length basis;
    int order = 0;
    TrackList columns;
    TrackList rows;
    GridLines column;
    GridLines row;

    Position position = Position::Static;
    Sides<Length> inset;
    int zIndex = 0;

    Length width;
    Length height;
    Length minimumWidth;
    Length minimumHeight;
    Length maximumWidth;
    Length maximumHeight;
    Sides<Length> margin{
        .top{.isAuto = false}, .right{.isAuto = false}, .bottom{.isAuto = false}, .left{.isAuto = false}};
    Sides<Length> padding = margin;
    Sides<double> borderWidth{};
    Sides<LineStyle> borderStyle{};
    // A line around the border that takes no room.
    LineStyle outlineStyle = LineStyle::None;
    double outlineWidth = 0;
    double outlineOffset = 0;
    QColor outlineColor = Qt::black;
    // Whether width, height and their limits include padding and border.
    bool sizesIncludeEdges = true;
    // Width divided by height; 0 when the two have nothing to do with each other.
    double aspectRatio = 0;
    // Without one, clickable elements show a hand.
    std::optional<Qt::CursorShape> cursor;
    bool takesPointer = true;
    // The mouse can mark the text, which can then be copied.
    bool selectsText = false;
    // Either both axes are Visible or none is, as in browsers.
    Overflow overflowX = Overflow::Visible;
    Overflow overflowY = Overflow::Visible;

    QColor background = Qt::transparent;
    BackgroundLists backgroundLayers;
    BorderImage borderImage;
    Sides<QColor> borderColor{.top = Qt::black, .right = Qt::black, .bottom = Qt::black, .left = Qt::black};
    Corners<CornerRadius> radius{};
    QList<Shadow> shadows;
    double opacity = 1;
    Filter filter;
    // Changes what is seen through the element.
    Filter backdropFilter;
    ClipShape clipPath;
    // The element shows as far as these are opaque.
    BackgroundLists mask;
    BlendMode blendMode = BlendMode::Normal;
    bool isVisible = true;

    // translate, rotate and scale are properties of their own, applied in this order before the transform.
    Transform translate;
    Transform rotate;
    Transform scale;
    Transform transform;
    Transform transformOrigin;

    QFont font;
    // The theme's @font-face fonts, and the font as written when one of them has taken its place in "font".
    std::shared_ptr<const QList<FontFace>> faces;
    std::optional<QFont> writtenFont;
    QColor color = Qt::black;
    double lineHeight = 0;
    // The colour of the cursor in a text field; without one it is the colour of the text.
    std::optional<QColor> caretColor;
    Qt::Alignment textAlignment = Qt::AlignLeft;
    bool wrapsText = true;
    Spaces spaces = Spaces::Collapse;
    // Whether a word too long for its line is broken.
    bool breaksLongWords = true;
    WordBreak wordBreak = WordBreak::Normal;
    // How far the first line starts from the edge.
    Length textIndent{.isAuto = false};
    // Lines are made about as long as each other.
    bool balancesLines = false;
    LineDecoration decoration;
    TextStroke stroke;
    // The colour of the letters, if it is not the colour of the text.
    std::optional<QColor> fillColor;
    // Drawn under the letters.
    QList<Shadow> textShadows;
    // Text that does not fit on its only line ends in dots.
    bool endsInDots = false;
    // Of a text that wraps; the last one ends in dots if there were more. 0 is no limit.
    int mostLines = 0;
    Fit fit = Fit::Fill;
    // Without it, the pixels of larger pictures stay visible.
    bool smoothsPictures = true;
    // Where a picture lies that does not have the size of its box.
    std::array<Length, 2> objectPosition{Length{.isAuto = false, .percent = halfPercent},
                                         Length{.isAuto = false, .percent = halfPercent}};
    // Blend modes inside do not reach what is behind the element.
    bool isIsolated = false;
    // Text for a ::before or ::after box; without it there is no such box.
    std::optional<QString> content;

    QList<Transition> transitions;
    QList<Animation> animations;

    [[nodiscard]] bool scrolls() const { return overflowX == Overflow::Scroll || overflowY == Overflow::Scroll; }
    // Whether the background only shows in the letters, for all of its layers.
    [[nodiscard]] bool clipsToText() const { return backgroundLayers.clips.contains(BackgroundBox::Text); }
    [[nodiscard]] bool isColumn() const
    {
        return display == Display::Block || display == Display::Inline || direction == Direction::Column
            || direction == Direction::ColumnReverse;
    }
};

struct SelectionColors
{
    QColor background;
    QColor letters;
};
// The colors of ::selection, or else those of the system.
[[nodiscard]] SelectionColors selectionColorsOf(const ComputedStyle &style);

// The value with every var() in it replaced.
[[nodiscard]] QString withVariables(QString value, const QHash<QString, QString> &variables);

// "inherit", "initial", "unset" or "revert", which every property takes.
[[nodiscard]] bool isWideKeyword(QStringView value);

// Every value that cannot be read is added to the problems as "property: value".
[[nodiscard]] ComputedStyle computeStyle(const Declarations &declarations, const ComputedStyle &parent,
                                         const Units &units, QStringList &problems);

[[nodiscard]] bool isKnownProperty(const QString &name);
// Whether the value makes sense for the property. With variables in it, that only shows once it is used.
[[nodiscard]] bool isReadable(const QString &property, const QString &value);

// A property whose value can move smoothly from one style to another.
struct AnimatableProperty
{
    QString name;
    bool changesLayout = false;
    bool (*isEqual)(const ComputedStyle &a, const ComputedStyle &b) = nullptr;
    void (*mix)(const ComputedStyle &from, const ComputedStyle &to, double progress, ComputedStyle &result) = nullptr;
};

[[nodiscard]] const QList<AnimatableProperty> &animatableProperties();

// True when text takes the same space in both.
[[nodiscard]] bool haveSameLetters(const ComputedStyle &a, const ComputedStyle &b);

// True when the elements inside inherit the same from both.
[[nodiscard]] bool passOnTheSame(const ComputedStyle &a, const ComputedStyle &b);

// True when a box with the new style can keep its place and size.
[[nodiscard]] bool haveSameLayout(const ComputedStyle &a, const ComputedStyle &b);

} // namespace ao::ui
