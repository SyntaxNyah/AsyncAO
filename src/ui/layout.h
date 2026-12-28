// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "ui/style.h"
#include "ui/stylesheet.h"

#include <QRectF>
#include <QString>
#include <QTextLayout>

#include <memory>
#include <optional>
#include <vector>

namespace ao::ui {

class InlineText;

// What an element looks like on screen, or one paragraph of text inside it.
struct Box
{
    Box();
    ~Box();
    Q_DISABLE_COPY_MOVE(Box)

    // The element this box was made for; a paragraph has the piece of text it shows.
    const Element *element = nullptr;
    // "before" or "after" when a style rule made this box.
    QString generatedBox;
    ComputedStyle style;
    // Set for a paragraph only. The layout can hold a shortened text.
    std::unique_ptr<QTextLayout> text;
    QString fullText;
    // The part of the full text that the player has marked.
    struct Selected
    {
        qsizetype start = 0;
        qsizetype end = 0;
        bool operator==(const Selected &) const = default;
    };
    Selected selected;

    Box *parent = nullptr;
    std::vector<std::unique_ptr<Box>> children;

    // What a control needs for itself, without its padding and border.
    QSizeF controlSize;

    // Where the places and percentages of an absolute box count from.
    enum class Anchor {
        // Inside the border of the nearest box around it that has a position.
        Positioned,
        // For the parts of controls: always in the box that they belong to.
        PaddingBox,
        BorderBox,
        ContentBox,
    };
    // The list of a <select> is as wide as the whole element, with its border; the placeholder of a field stays in its
    // text.
    Anchor anchor = Anchor::Positioned;
    // The most height the box can have whatever its style says; the list of a <select> never grows out of the window.
    std::optional<double> heightLimit;

    // Relative to the parent box, borders included.
    QRectF rect;
    // How tall it would be to show everything that stands one after the other in it.
    double contentHeight = 0;
    // What it covers with everything inside, in its own coordinates. What is cut off inside does not count.
    QRectF covered;
    // How large it would be to show everything.
    QSizeF contentSize;
    // Whether it only shows what lies in it, because it scrolls or something reaches out of it.
    bool cutsOff = false;
    // What was worked out before, to use again until a style or a text changes.
    struct Remembered
    {
        std::optional<double> preferredWidth;
        std::optional<double> smallestWidth;
        std::optional<double> placedWidth;
        std::optional<double> placedHeight;
        // The height it takes at the placed width when it can choose.
        std::optional<double> naturalHeight;
    };
    Remembered remembered;

    // For a box with text and inline elements beside each other: which of its children share their lines. Found again
    // when the layout forgets the box.
    std::vector<std::unique_ptr<InlineText>> inlineTexts;
    bool knowsInlineText = false;
    // Set for the box that stands for such children.
    InlineText *inlineText = nullptr;
    // Set for texts and inline elements that share their lines with others.
    bool sharesLines = false;
    // The parts of an inline element on several lines, in its own coordinates; empty for one line.
    QList<QRectF> fragments;

    Box &append(std::unique_ptr<Box> child);
    Box &insert(std::size_t index, std::unique_ptr<Box> child);
};

// The height of one line of text, and where in it the letters stand.
// How lines break and where they stand.
[[nodiscard]] QTextOption textOption(const ComputedStyle &style);
[[nodiscard]] double lineHeightOf(const ComputedStyle &style);
[[nodiscard]] double baselineOf(const ComputedStyle &style);

// The nearest place where a pixel of the screen begins. With a scale of 150 %, only every other one of ours does.
[[nodiscard]] double onPixels(double value, double pixelRatio);
[[nodiscard]] QPointF onPixels(QPointF point, double pixelRatio);
// Where the box is drawn, relative to its parent: all its edges on whole pixels, going by where they are on the page.
[[nodiscard]] QRectF drawnRectOf(const Box &box, double pixelRatio);

// The box without its border and padding, in its own coordinates.
[[nodiscard]] QRectF contentAreaOf(const Box &box);

// Whether it is the outer box itself or anywhere inside it.
[[nodiscard]] bool isInside(const Box &box, const Box &outer);

// Changes when the lines of a box's own text break differently or move.
[[nodiscard]] std::size_t textStampOf(const Box &box);

// The layout of a text can have breaks that were not written. These turn the place of a letter in it into the place in
// the full text, and back.
[[nodiscard]] qsizetype writtenLetter(const Box &text, qsizetype shown);
[[nodiscard]] qsizetype shownLetter(const Box &text, qsizetype written);

// Without its borders and its padding.
[[nodiscard]] QSizeF innerSizeOf(const Box &box);
// To be called when the style of a box changed in a way that can move or resize something.
void forgetLayout(Box &box);

// Places everything inside the box, which gets exactly this size.
void layoutBox(Box &box, QSizeF size);
// After the insides of a box changed whose own size does not depend on them.
void layoutInside(Box &box);

} // namespace ao::ui
