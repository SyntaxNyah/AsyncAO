// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "ui/layoutparts.h"

#include <QTextLayout>

#include <optional>
#include <vector>

namespace ao::ui {

// Text and inline elements that stand beside each other in a box and share its lines. All their text is broken into
// lines together. After that every element has its own part of each line, and draws it like any other text.
class InlineText
{
public:
    // The children from the first one on. Those that are not in the flow are left where they are.
    InlineText(Box &container, std::size_t first, std::size_t count);
    ~InlineText() = default;
    Q_DISABLE_COPY_MOVE(InlineText)

    [[nodiscard]] std::size_t first() const { return m_first; }
    [[nodiscard]] std::size_t count() const { return m_count; }
    // Stands for all of them in the layout of the container.
    [[nodiscard]] Box &paragraph() { return m_paragraph; }
    [[nodiscard]] double baseline() const { return m_baseline; }

    [[nodiscard]] NaturalWidths measure();
    // Returns the height.
    [[nodiscard]] double layOut(double width);
    // Whether there is a space between this text and the one before it, which neither of them has.
    [[nodiscard]] bool hasSpaceBefore(const Box &text) const;
    // Brings the boxes to where the paragraph is now.
    void updateBoxPositions();

private:
    enum class Kind {
        Text,
        Element,
        // A box that is as wide as it wants to be and stands in the line like a letter.
        Other,
    };
    // A part of the whole text. An element comes before what is inside it.
    struct Piece
    {
        Kind kind = Kind::Text;
        Box *box = nullptr;
        qsizetype start = 0;
        qsizetype end = 0;
        // How far it stands above the baseline of the paragraph.
        double raised = 0;
        // In the paragraph.
        QRectF area{}; // NOLINT(readability-redundant-member-init)
    };
    // A part of a piece on one line.
    struct Fragment
    {
        QString text;
        double left = 0;
        double baseline = 0;
        double width = 0;
    };
    struct LineHeight
    {
        double above = 0;
        double below = 0;
    };

    void collect(double width);
    void collectChild(Box &child, double width, double raised);
    void collectText(Box &box, double raised);
    void collectElement(Box &box, double width, double raised);
    void collectOther(Box &box, double width, double raised);
    void addWaitingSpace();
    // A letter of this width that is never drawn.
    void addGap(QChar letter, double width, const ComputedStyle &style);

    // The end of the text that is shown, where the style only allows some lines.
    [[nodiscard]] qsizetype shownEnd(double width, double indent);
    [[nodiscard]] bool staysWith(double width) const;
    [[nodiscard]] LineHeight heightOf(qsizetype start, qsizetype end) const;
    static void placeText(Piece &piece, const std::vector<Fragment> &fragments, bool endsInDots);
    static void placeElement(Piece &piece, double width, const std::vector<Fragment> &fragments);
    void placeInParents();

    Box *m_container = nullptr;
    std::size_t m_first = 0;
    std::size_t m_count = 0;
    Box m_paragraph;
    double m_baseline = 0;
    std::optional<double> m_placedHeight;

    QTextLayout m_layout;
    QString m_text;
    QList<QTextLayout::FormatRange> m_formats;
    std::vector<Piece> m_pieces;
    bool m_hasWaitingSpace = false;
};

// Finds the children of a box that share lines with others, and gives those that do so no longer their own text back.
void findInlineText(Box &container);
// Whose lines the text shares; nothing when it has its own.
[[nodiscard]] const InlineText *inlineTextOf(const Box &text);

} // namespace ao::ui
