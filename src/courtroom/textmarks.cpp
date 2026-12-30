// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "courtroom/textmarks.h"

#include "courtroom/messagetext.h"

#include <algorithm>
#include <optional>
#include <ranges>
#include <utility>

namespace ao::courtroom {

using namespace Qt::StringLiterals;
using ao2::TextColor;

namespace {

constexpr QLatin1StringView pauseCode{"\\p"};

QString codeOf(TextMark mark)
{
    switch (mark) {
    case TextMark::Bold:
        return u"\\b"_s;
    case TextMark::Italic:
        return u"\\i"_s;
    case TextMark::Slower:
        return u"{"_s;
    case TextMark::Faster:
        return u"}"_s;
    case TextMark::Shake:
        return u"\\s"_s;
    case TextMark::Flash:
        return u"\\f"_s;
    case TextMark::Pause:
        return u"\\p500"_s;
    case TextMark::LineBreak:
        return u"\\n"_s;
    }
    return {};
}

// The message in its letters and codes.
class MarkedText
{
public:
    explicit MarkedText(const Draft &draft);

    [[nodiscard]] bool hasSelection() const { return m_from < m_to; }
    [[nodiscard]] SelectedMarks marks() const;
    void toggle(const QString &code);
    void changeSpeed(TextMark direction);
    // At the start of the selection, where the same one again goes away.
    void toggleMoment(const QString &code);
    void insertAtCursor(const QString &code);
    void setColor(TextColor color);
    [[nodiscard]] Draft draft() const;

private:
    struct Piece
    {
        QString text;
        bool isCode = false;
        // Its word effect in m_effects, or -1.
        qsizetype effect = -1;
    };
    struct State
    {
        bool isBold = false;
        bool isItalic = false;
        int step = 0;
        // The innermost last, without that of the message.
        QList<TextColor> colors;
    };

    [[nodiscard]] State stateAt(qsizetype index) const;
    [[nodiscard]] QList<State> selectedStates() const;
    // The codes that stand directly before and after the selection.
    [[nodiscard]] qsizetype startOfCodes() const;
    [[nodiscard]] qsizetype endOfCodes() const;
    void insert(qsizetype index, const QString &code);
    void removeAt(qsizetype index);
    // Of the codes from one index to the other.
    template<class Predicate> void removeCodes(qsizetype first, qsizetype last, const Predicate &isGone);
    // Undoes the opposite code if one stands there, instead of writing another one.
    void balance(qsizetype first, qsizetype last, qsizetype index, const QString &code, const QString &opposite);

    QList<Piece> m_pieces;
    QList<look::LetterEffect> m_effects;
    // The selection from its first letter to its last. Codes at its edges are outside.
    qsizetype m_from = 0;
    qsizetype m_to = 0;
};

const auto isMoment = [](const QString &code) {
    return [isPause = code.startsWith(pauseCode), code](const QString &text) {
        return isPause ? text.startsWith(pauseCode) : text == code;
    };
};

// Grey and blue have brackets, which are also part of the text.
bool isHiddenColor(TextColor color)
{
    const auto marks = colorMarksOf(color);
    return marks && !marks->isShown;
}

bool endsColor(const QString &text, TextColor color)
{
    const auto marks = colorMarksOf(color);
    return marks && text == marks->end;
}

std::optional<TextColor> colorStartedBy(const QString &text)
{
    for (int number = 1; number <= static_cast<int>(TextColor::grey); ++number) {
        const auto color = static_cast<TextColor>(number);
        if (const auto marks = colorMarksOf(color); marks && text == marks->start) {
            return color;
        }
    }
    return std::nullopt;
}

MarkedText::MarkedText(const Draft &draft)
{
    for (const look::EffectRange &range : draft.effects) {
        m_effects.append(range.effect);
    }
    const qsizetype selectionEnd = draft.start + draft.length;
    std::optional<qsizetype> first;
    qsizetype last = 0;
    qsizetype place = 0;
    const MessageText read = readMessageText(draft.text, TextColor::white, {});
    for (const WrittenPiece &written : read.written) {
        const qsizetype end = place + written.length;
        const auto range = std::ranges::find_if(draft.effects, [place](const look::EffectRange &effect) {
            return place >= effect.start && place < effect.start + effect.length;
        });
        if (!written.isCode && place < selectionEnd && end > draft.start) {
            first = first.value_or(m_pieces.size());
            last = m_pieces.size() + 1;
        }
        if (place < draft.start) {
            // The cursor cannot stand inside a code.
            m_from = m_pieces.size() + 1;
        }
        m_pieces.append({.text = draft.text.sliced(place, written.length),
                         .isCode = written.isCode,
                         .effect = range != draft.effects.end() ? std::distance(draft.effects.begin(), range) : -1});
        place = end;
    }
    m_to = m_from;
    if (first) {
        m_from = *first;
        m_to = last;
    }
}

MarkedText::State MarkedText::stateAt(qsizetype index) const
{
    State state;
    for (const Piece &piece : m_pieces.first(index)) {
        if (piece.isCode && piece.text == codeOf(TextMark::Bold)) {
            state.isBold = !state.isBold;
        } else if (piece.isCode && piece.text == codeOf(TextMark::Italic)) {
            state.isItalic = !state.isItalic;
        } else if (piece.isCode && piece.text == codeOf(TextMark::Slower)) {
            state.step = std::min(state.step + 1, mostSpeedSteps);
        } else if (piece.isCode && piece.text == codeOf(TextMark::Faster)) {
            state.step = std::max(state.step - 1, -mostSpeedSteps);
        } else if (!state.colors.isEmpty() && endsColor(piece.text, state.colors.constLast())) {
            state.colors.removeLast();
        } else if (const auto color = colorStartedBy(piece.text)) {
            state.colors.append(*color);
        }
    }
    return state;
}

QList<MarkedText::State> MarkedText::selectedStates() const
{
    QList<State> states;
    for (qsizetype index = m_from; index < m_to; ++index) {
        if (!m_pieces.at(index).isCode) {
            states.append(stateAt(index));
        }
    }
    return states;
}

SelectedMarks MarkedText::marks() const
{
    const QList<State> states = selectedStates();
    if (states.isEmpty()) {
        return {};
    }
    const auto colorOf
        = [](const State &state) { return state.colors.isEmpty() ? TextColor::white : state.colors.constLast(); };
    const State &first = states.constFirst();
    const auto isBefore = [this](TextMark mark) {
        const auto matches = isMoment(codeOf(mark));
        return std::ranges::any_of(m_pieces.sliced(startOfCodes(), m_from - startOfCodes()),
                                   [&matches](const Piece &piece) { return matches(piece.text); });
    };
    return {.isBold = std::ranges::all_of(states, &State::isBold),
            .isItalic = std::ranges::all_of(states, &State::isItalic),
            .slowness = first.step,
            .shakes = isBefore(TextMark::Shake),
            .flashes = isBefore(TextMark::Flash),
            .pauses = isBefore(TextMark::Pause),
            .color = std::ranges::all_of(states, [&](const State &state) { return colorOf(state) == colorOf(first); })
                ? colorOf(first)
                : TextColor::white};
}

qsizetype MarkedText::startOfCodes() const
{
    qsizetype index = m_from;
    while (index > 0 && m_pieces.at(index - 1).isCode) {
        --index;
    }
    return index;
}

qsizetype MarkedText::endOfCodes() const
{
    qsizetype index = m_to;
    while (index < m_pieces.size() && m_pieces.at(index).isCode) {
        ++index;
    }
    return index;
}

void MarkedText::insert(qsizetype index, const QString &code)
{
    m_pieces.insert(index, {.text = code, .isCode = true});
    // One at the end of the selection stays outside.
    m_from += index <= m_from ? 1 : 0;
    m_to += index < m_to ? 1 : 0;
}

void MarkedText::removeAt(qsizetype index)
{
    m_pieces.removeAt(index);
    m_from -= index < m_from ? 1 : 0;
    m_to -= index < m_to ? 1 : 0;
}

template<class Predicate> void MarkedText::removeCodes(qsizetype first, qsizetype last, const Predicate &isGone)
{
    for (qsizetype index = last - 1; index >= first; --index) {
        if (m_pieces.at(index).isCode && isGone(m_pieces.at(index).text)) {
            removeAt(index);
        }
    }
}

void MarkedText::toggle(const QString &code)
{
    const auto has = [isBold = code == codeOf(TextMark::Bold)](const State &state) {
        return isBold ? state.isBold : state.isItalic;
    };
    const bool isWanted = !std::ranges::all_of(selectedStates(), has);
    const bool isBefore = has(stateAt(startOfCodes()));
    const bool isAfter = has(stateAt(endOfCodes()));
    removeCodes(startOfCodes(), endOfCodes(), [&code](const QString &text) { return text == code; });
    if (isAfter != isWanted) {
        insert(m_to, code);
    }
    if (isBefore != isWanted) {
        insert(m_from, code);
    }
}

void MarkedText::balance(qsizetype first, qsizetype last, qsizetype index, const QString &code, const QString &opposite)
{
    for (qsizetype other = first; other < last; ++other) {
        if (m_pieces.at(other).text == opposite) {
            removeAt(other);
            return;
        }
    }
    insert(index, code);
}

void MarkedText::changeSpeed(TextMark direction)
{
    const bool isSlower = direction == TextMark::Slower;
    const bool isAtTheEnd = std::ranges::any_of(selectedStates(), [isSlower](const State &state) {
        return state.step == (isSlower ? mostSpeedSteps : -mostSpeedSteps);
    });
    if (isAtTheEnd) {
        return;
    }
    const QString code = codeOf(direction);
    const QString opposite = codeOf(isSlower ? TextMark::Faster : TextMark::Slower);
    balance(m_to, endOfCodes(), m_to, opposite, code);
    balance(startOfCodes(), m_from, m_from, code, opposite);
}

void MarkedText::toggleMoment(const QString &code)
{
    const qsizetype before = m_pieces.size();
    removeCodes(startOfCodes(), m_from, isMoment(code));
    if (m_pieces.size() == before) {
        insert(m_from, code);
        return;
    }
    // What draft() has put between a pause and a number.
    constexpr qsizetype size = 2;
    if (code.startsWith(pauseCode) && m_from - startOfCodes() >= size
        && m_pieces.at(m_from - 2).text == codeOf(TextMark::Slower)
        && m_pieces.at(m_from - 1).text == codeOf(TextMark::Faster)) {
        removeAt(m_from - 1);
        removeAt(m_from - 1);
    }
}

void MarkedText::insertAtCursor(const QString &code)
{
    insert(m_from, code);
    m_to = m_from;
}

void MarkedText::setColor(TextColor color)
{
    const auto marks = colorMarksOf(color);
    const auto isColorCode = [](const QString &text) { return colorStartedBy(text).has_value(); };
    const QList<TextColor> before = stateAt(startOfCodes()).colors;
    const QList<TextColor> after = stateAt(endOfCodes()).colors;
    // Brackets are letters too, so they stay, and what is inside them keeps its place.
    const auto bracketsIn = [](const QList<TextColor> &colors) {
        const auto last = std::ranges::find_if_not(colors.rbegin(), colors.rend(), isHiddenColor);
        return colors.first(std::distance(last, colors.rend()));
    };
    const QList<TextColor> around = bracketsIn(before);
    const bool hasBrackets = std::ranges::any_of(m_pieces.sliced(m_from, m_to - m_from), [](const Piece &piece) {
        return !piece.isCode && (piece.text == u")" || piece.text == u"]" || colorStartedBy(piece.text));
    });
    const bool isNested = around != bracketsIn(after) || hasBrackets;
    if (isNested || (marks && marks->isShown)) {
        if (marks && this->marks().color != color) {
            insert(m_to, marks->end);
            insert(m_from, marks->start);
        }
        return;
    }

    removeCodes(startOfCodes(), endOfCodes(), isColorCode);
    const QList<TextColor> wanted = marks ? around + QList{color} : around;
    const auto codesBetween = [](const QList<TextColor> &from, const QList<TextColor> &to) {
        const qsizetype same = std::distance(from.begin(), std::ranges::mismatch(from, to).in1);
        QStringList codes;
        for (qsizetype index = from.size() - 1; index >= same; --index) {
            codes.append(colorMarksOf(from.at(index))->end);
        }
        for (const TextColor started : to.sliced(same)) {
            codes.append(colorMarksOf(started)->start);
        }
        return codes;
    };
    for (const QString &code : codesBetween(wanted, after) | std::views::reverse) {
        insert(m_to, code);
    }
    for (const QString &code : codesBetween(before, wanted)) {
        insert(m_from, code);
    }
}

Draft MarkedText::draft() const
{
    Draft draft;
    struct Reach
    {
        qsizetype start = -1;
        qsizetype end = 0;
    };
    QList<Reach> reaches(m_effects.size());
    bool isAfterPause = false;
    for (qsizetype index = 0; index < m_pieces.size(); ++index) {
        const Piece &piece = m_pieces.at(index);
        if (isAfterPause && piece.text.front().isDigit()) {
            // Otherwise the number would belong to the pause. These two do nothing together.
            draft.text += codeOf(TextMark::Slower) + codeOf(TextMark::Faster);
        }
        isAfterPause = piece.isCode && piece.text.startsWith(pauseCode);
        if (index == m_from) {
            draft.start = draft.text.size();
        }
        const qsizetype start = draft.text.size();
        draft.text += piece.text;
        if (piece.effect >= 0) {
            Reach &reach = reaches[piece.effect];
            reach.start = reach.start < 0 ? start : reach.start;
            reach.end = draft.text.size();
        }
        if (index == m_to - 1 && hasSelection()) {
            draft.length = draft.text.size() - draft.start;
        }
    }
    if (m_from == m_pieces.size()) {
        draft.start = draft.text.size();
    }
    for (qsizetype index = 0; index < reaches.size(); ++index) {
        if (const Reach &reach = reaches.at(index); reach.start >= 0) {
            draft.effects.append(
                {.start = reach.start, .length = reach.end - reach.start, .effect = m_effects.at(index)});
        }
    }
    return draft;
}

} // namespace

SelectedMarks selectedMarks(const Draft &draft)
{
    return MarkedText(draft).marks();
}

Draft withMark(const Draft &draft, TextMark mark)
{
    MarkedText text(draft);
    switch (mark) {
    case TextMark::Bold:
    case TextMark::Italic:
        if (text.hasSelection()) {
            text.toggle(codeOf(mark));
        }
        break;
    case TextMark::Slower:
    case TextMark::Faster:
        if (text.hasSelection()) {
            text.changeSpeed(mark);
        }
        break;
    case TextMark::Shake:
    case TextMark::Flash:
    case TextMark::Pause:
        if (text.hasSelection()) {
            text.toggleMoment(codeOf(mark));
        } else {
            text.insertAtCursor(codeOf(mark));
        }
        break;
    case TextMark::LineBreak:
        text.insertAtCursor(codeOf(mark));
        break;
    }
    return text.draft();
}

Draft withColor(const Draft &draft, TextColor color)
{
    MarkedText text(draft);
    if (text.hasSelection()) {
        text.setColor(color);
    }
    return text.draft();
}

} // namespace ao::courtroom
