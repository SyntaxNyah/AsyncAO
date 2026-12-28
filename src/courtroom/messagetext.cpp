// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "courtroom/messagetext.h"

#include <QStringView>
#include <QTextBoundaryFinder>

#include <algorithm>
#include <array>
#include <cmath>
#include <optional>
#include <utility>

namespace ao::courtroom {

namespace {

using std::chrono::milliseconds;
using Time = std::chrono::duration<double, std::milli>;

// Characters that color what stands between them. AO2 themes can change them, but everyone writes these.
struct ColorMark
{
    QChar start;
    QChar end;
    ao2::TextColor color = ao2::TextColor::white;
    bool isShown = false;
};
constexpr std::array colorMarks{
    ColorMark{.start = u'`', .end = u'`', .color = ao2::TextColor::green, .isShown = false},
    ColorMark{.start = u'~', .end = u'~', .color = ao2::TextColor::red, .isShown = false},
    ColorMark{.start = u'|', .end = u'|', .color = ao2::TextColor::orange, .isShown = false},
    ColorMark{.start = u'(', .end = u')', .color = ao2::TextColor::blue, .isShown = true},
    ColorMark{.start = u'\u00ba', .end = u'\u00ba', .color = ao2::TextColor::yellow, .isShown = false},
    ColorMark{.start = u'\u2116', .end = u'\u2116', .color = ao2::TextColor::pink, .isShown = false},
    ColorMark{.start = u'\u221a', .end = u'\u221a', .color = ao2::TextColor::cyan, .isShown = false},
    ColorMark{.start = u'[', .end = u']', .color = ao2::TextColor::grey, .isShown = true},
};

// What AsyncAO writes after \c for colors that AO2 does not have.
struct NamedColor
{
    QChar name;
    QRgb color;
};
constexpr std::array namedColors{
    NamedColor{.name = u'p', .color = 0xff965af5}, NamedColor{.name = u'm', .color = 0xffff46e6},
    NamedColor{.name = u't', .color = 0xff28c8be}, NamedColor{.name = u'l', .color = 0xffaaf046},
    NamedColor{.name = u'g', .color = 0xffffc828}, NamedColor{.name = u'o', .color = 0xffff785a},
    NamedColor{.name = u'k', .color = 0xff6ec8ff}, NamedColor{.name = u'v', .color = 0xffcdaaff},
};

// How many letter times one letter takes at each speed; { goes to a slower one and } to a faster one.
constexpr std::array<double, 7> speeds{0, 0.25, 0.65, 1, 1.25, 1.75, 2.25};
constexpr std::size_t usualSpeed = 3;

// Goes through the message once.
class Reader
{
public:
    Reader(QString message, ao2::TextColor color, const TextSpeed &speed, QList<look::EffectRange> effects)
        : m_message(std::move(message)), m_speed(speed), m_effects(std::move(effects)), m_colors{color}
    {
    }

    MessageText read();

private:
    [[nodiscard]] QStringView rest() const { return QStringView(m_message).sliced(m_place); }
    void readAlignment();
    // One character as people see it, which can be several in the string.
    [[nodiscard]] QString takeCharacter();
    void readEscaped(const QString &character);
    void readPause();
    // Whether it was one; otherwise it is just a letter.
    [[nodiscard]] bool readColor();
    [[nodiscard]] bool readColorMark(const QString &character);

    void readNext();
    // Since the last call.
    void addWritten(const LetterColor &color);

    void addLetter(const QString &character);
    void addLineBreak();
    void append(const QString &character);
    // What the letter that was read last does.
    [[nodiscard]] look::LetterEffect letterEffect() const;
    void addEffect(TextEffect effect);
    void blip(const QString &character, Time delay);

    QString m_message;
    TextSpeed m_speed;
    QList<look::EffectRange> m_effects;
    MessageText m_result;
    qsizetype m_place = 0;
    // How much of the message has its color among the written ones.
    qsizetype m_writtenEnd = 0;
    // When the next letter appears.
    Time m_time{0};
    std::size_t m_step = usualSpeed;
    // The innermost color last. The first one is that of the message.
    QList<LetterColor> m_colors;
    bool m_isBold = false;
    bool m_isItalic = false;
    int m_lettersSinceStart = 0;
};

void Reader::readAlignment()
{
    constexpr qsizetype markSize = 2;
    constexpr std::array marks{std::pair{u"~~", Qt::AlignHCenter}, std::pair{u"~>", Qt::AlignRight},
                               std::pair{u"<>", Qt::AlignJustify}};
    for (const auto &[mark, alignment] : marks) {
        if (m_message.startsWith(QStringView(mark))) {
            m_result.alignment = alignment;
            m_place = markSize;
            return;
        }
    }
}

QString Reader::takeCharacter()
{
    // Combined characters are short, and looking at the whole rest each time would take long for long texts.
    constexpr qsizetype longest = 64;
    const QStringView part = rest().first(std::min(rest().size(), longest));
    QTextBoundaryFinder finder(QTextBoundaryFinder::Grapheme, part);
    const qsizetype next = finder.toNextBoundary();
    const qsizetype size = next > 0 ? next : part.size();
    m_place += size;
    return part.first(size).toString();
}

MessageText Reader::read()
{
    readAlignment();
    addWritten(m_colors.constLast());
    while (!rest().isEmpty()) {
        const LetterColor before = m_colors.constLast();
        const qsizetype depth = m_colors.size();
        readNext();
        // The character that ends a color still has it.
        addWritten(m_colors.size() < depth ? before : m_colors.constLast());
    }
    m_result.length = std::chrono::round<milliseconds>(m_time);
    return std::move(m_result);
}

void Reader::readNext()
{
    const QString character = takeCharacter();
    if (character == u'\\') {
        if (!rest().isEmpty()) {
            readEscaped(takeCharacter());
        }
    } else if (character == u'{') {
        m_step = std::min(m_step + 1, speeds.size() - 1);
    } else if (character == u'}') {
        m_step = m_step > 0 ? m_step - 1 : 0;
    } else if (!readColorMark(character)) {
        addLetter(character);
    }
}

void Reader::addWritten(const LetterColor &color)
{
    const qsizetype length = m_place - std::exchange(m_writtenEnd, m_place);
    if (length == 0) {
        return;
    }
    if (m_result.writtenColors.isEmpty() || m_result.writtenColors.constLast().color != color) {
        m_result.writtenColors.append({.length = 0, .color = color});
    }
    m_result.writtenColors.last().length += length;
}

void Reader::readEscaped(const QString &character)
{
    if (character == u'n') {
        addLineBreak();
    } else if (character == u's') {
        addEffect(TextEffect::Shake);
    } else if (character == u'f') {
        addEffect(TextEffect::Flash);
    } else if (character == u'p') {
        readPause();
    } else if (character == u'b') {
        m_isBold = !m_isBold;
    } else if (character == u'i') {
        m_isItalic = !m_isItalic;
    } else if (character != u'c' || !readColor()) {
        addLetter(character);
    }
}

void Reader::readPause()
{
    constexpr milliseconds usual{1000};
    constexpr int longest = 10000;
    constexpr int ten = 10;
    if (rest().isEmpty() || !rest().front().isDigit()) {
        m_time += usual;
        return;
    }
    int pause = 0;
    while (!rest().isEmpty() && rest().front().isDigit()) {
        pause = std::min((pause * ten) + rest().front().digitValue(), longest);
        ++m_place;
    }
    m_time += milliseconds(pause);
}

bool Reader::readColor()
{
    if (rest().isEmpty()) {
        return false;
    }
    std::optional<LetterColor> color;
    qsizetype size = 1;
    const QChar name = rest().front();
    if (name >= u'0' && name <= u'8') {
        color = static_cast<ao2::TextColor>(name.digitValue());
    } else if (name == u'r') {
        color = ao2::TextColor::rainbow;
    } else if (name == u'#') {
        constexpr qsizetype exactSize = 7;
        size = exactSize;
        if (rest().size() >= size) {
            if (const auto exact = QColor::fromString(rest().first(size)); exact.isValid()) {
                color = exact;
            }
        }
    } else if (const auto *found = std::ranges::find(namedColors, name, &NamedColor::name);
               found != namedColors.end()) {
        color = QColor(found->color);
    }
    if (!color) {
        return false;
    }
    m_place += size;
    m_colors.front() = *color;
    return true;
}

bool Reader::readColorMark(const QString &character)
{
    for (const ColorMark &mark : colorMarks) {
        const bool isInside = m_colors.size() > 1 && m_colors.constLast() == LetterColor(mark.color);
        if (character == mark.end && isInside) {
            if (mark.isShown) {
                addLetter(character);
            }
            m_colors.removeLast();
            return true;
        }
        if (character == mark.start) {
            m_colors.append(mark.color);
            if (mark.isShown) {
                addLetter(character);
            }
            return true;
        }
    }
    return false;
}

look::LetterEffect Reader::letterEffect() const
{
    const qsizetype last = m_place - 1;
    const auto range = std::ranges::find_if(m_effects, [last](const look::EffectRange &range) {
        return last >= range.start && last < range.start + range.length;
    });
    return range != m_effects.end() ? range->effect : look::LetterEffect::None;
}

void Reader::append(const QString &character)
{
    m_result.text += character;
    const LetterStyle style{
        .color = m_colors.constLast(), .isBold = m_isBold, .isItalic = m_isItalic, .effect = letterEffect()};
    if (m_result.styles.isEmpty() || m_result.styles.constLast().style != style) {
        m_result.styles.append({.length = 0, .style = style});
    }
    m_result.styles.last().length += character.size();
    // AO2's themes say this for each color; in all of them that is the one for thoughts.
    const bool isSpoken = style.color != LetterColor(ao2::TextColor::blue);
    m_result.letters.append(
        {.time = std::chrono::round<milliseconds>(m_time), .end = m_result.text.size(), .isSpoken = isSpoken});
}

void Reader::addLineBreak()
{
    append(QStringLiteral("\n"));
}

void Reader::addEffect(TextEffect effect)
{
    m_result.effects.append({.time = std::chrono::round<milliseconds>(m_time), .effect = effect});
}

void Reader::addLetter(const QString &character)
{
    constexpr QStringView punctuation = u".,?!:;";
    constexpr int pauseAfterPunctuation = 3;
    constexpr double longestPause = 1.5;

    append(character);
    const Time usual = m_speed.letterTime;
    const Time delay = usual * speeds.at(m_step);
    // Letters without a delay appear together with the next one, whose blip is enough. The last has none after it.
    if (delay > Time(0) || rest().isEmpty()) {
        blip(character, delay);
    }
    if (m_step > 1 && punctuation.contains(character)) {
        m_time += std::min(delay * pauseAfterPunctuation, usual * speeds.back() * longestPause);
    } else {
        m_time += delay;
    }
}

void Reader::blip(const QString &character, Time delay)
{
    // Fast letters would blip too often.
    constexpr Time fast{25};
    int letters = m_speed.lettersPerBlip;
    if (delay > Time(0) && delay <= fast) {
        letters = std::max(letters, static_cast<int>(std::lround(Time(m_speed.letterTime) / delay)));
    }
    const bool isDue = letters > 0 ? m_lettersSinceStart % letters == 0 : m_lettersSinceStart == 0;
    if (!isDue) {
        ++m_lettersSinceStart;
        return;
    }
    // One that falls on a space waits for the next letter.
    if (character != u' ' || m_speed.hasBlipsOnSpaces) {
        m_result.blips.append(std::chrono::round<milliseconds>(m_time));
        ++m_lettersSinceStart;
    }
}

} // namespace

MessageText readMessageText(const QString &message, ao2::TextColor color, const TextSpeed &speed,
                            const QList<look::EffectRange> &effects)
{
    return Reader(message, color, speed, effects).read();
}

std::optional<std::pair<QChar, QChar>> colorMarksOf(ao2::TextColor color)
{
    const auto *mark = std::ranges::find(colorMarks, color, &ColorMark::color);
    return mark != colorMarks.end() ? std::optional(std::pair(mark->start, mark->end)) : std::nullopt;
}

} // namespace ao::courtroom
