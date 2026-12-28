// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "courtroom/chatboxlook.h"

#include "courtroom/inifile.h"

#include <QStringList>

#include <algorithm>
#include <array>
#include <utility>

namespace ao::courtroom {

using namespace Qt::StringLiterals;

namespace {

// Those of AO2's own theme, whose stage is this large.
constexpr QSizeF usualStage(256, 192);
constexpr QRectF usualBox(0, 114, 256, 78);
constexpr QRectF usualName(1, 0, 46, 15);
constexpr QRectF usualText(10, 13, 242, 57);
constexpr double usualExtraNameWidth = 24;
constexpr QColor usualNameColor(255, 255, 255);
constexpr QColor usualTextColor(247, 247, 247);

// On screens with 96 dots per inch, for which AO2's themes are made.
constexpr double pixelsPerPoint = 96.0 / 72.0;

std::optional<QList<double>> numbersOf(const QString &text, qsizetype count)
{
    const QStringList parts = text.split(u',');
    if (parts.size() < count) {
        return std::nullopt;
    }
    QList<double> numbers;
    for (qsizetype i = 0; i < count; ++i) {
        numbers.append(parts.at(i).trimmed().toInt());
    }
    return numbers;
}

QRectF rectOf(const IniFile &file, const QString &name, const QRectF &usual)
{
    enum Part : std::uint8_t { Left, Top, Width, Height, Count };
    const auto numbers = numbersOf(file.value({}, name), Count);
    if (!numbers || numbers->at(Width) <= 0 || numbers->at(Height) <= 0) {
        return usual;
    }
    return {numbers->at(Left), numbers->at(Top), numbers->at(Width), numbers->at(Height)};
}

std::optional<QColor> colorOf(const IniFile &file, const QString &name)
{
    enum Part : std::uint8_t { Red, Green, Blue, Count };
    const auto numbers = numbersOf(file.value({}, name), Count);
    if (!numbers) {
        return std::nullopt;
    }
    const auto part = [&numbers](Part part) {
        constexpr double maximum = 255;
        return static_cast<int>(std::clamp(numbers->at(part), 0.0, maximum));
    };
    return QColor(part(Red), part(Green), part(Blue));
}

// AO2-Client's set_font (courtroom.cpp).
ChatboxLetters lettersOf(const IniFile &fonts, const QString &name, const QColor &usualColor)
{
    const double points = fonts.value({}, name).toDouble();
    ChatboxLetters letters{.size = points > 0 ? std::optional(points * pixelsPerPoint) : std::nullopt,
                           .color = colorOf(fonts, name + u"_color"_s).value_or(usualColor),
                           .isBold = fonts.value({}, name + u"_bold"_s) == u"1",
                           .font = fonts.value({}, name + u"_font"_s)};
    if (fonts.value({}, name + u"_outlined"_s) == u"1") {
        letters.outline = colorOf(fonts, name + u"_outline_color"_s).value_or(Qt::black);
    }
    return letters;
}

} // namespace

// AO2-Client's initialize_chatbox (courtroom.cpp).
ChatboxLook readChatboxLook(const ChatboxFiles &files)
{
    const IniFile design(files.design);
    const IniFile fonts(files.fonts);
    const IniFile colors(files.colors);

    ChatboxLook look{.stage = rectOf(design, u"viewport"_s, {{}, usualStage}).size(),
                     .box = rectOf(design, u"ao2_chatbox"_s, usualBox),
                     .name = rectOf(design, u"showname"_s, usualName),
                     .text = rectOf(design, u"message"_s, usualText),
                     .isTextPlaced = !design.value({}, u"message"_s).isEmpty(),
                     .extraNameWidth = usualExtraNameWidth,
                     .nameLetters = lettersOf(fonts, u"showname"_s, usualNameColor),
                     .textLetters = lettersOf(fonts, u"message"_s, usualTextColor)};
    if (const QString extra = design.value({}, u"showname_extra_width"_s); !extra.isEmpty()) {
        look.extraNameWidth = std::max(extra.toInt(), 0);
    }
    const QString alignment = design.value({}, u"showname_align"_s).toLower();
    if (alignment == u"right") {
        look.nameAlignment = Qt::AlignRight;
    } else if (alignment == u"center" || alignment == u"justify") {
        look.nameAlignment = Qt::AlignHCenter;
    }
    // The first one is that of all letters without a color.
    look.textLetters.color = colorOf(colors, u"c0"_s).value_or(look.textLetters.color);
    for (int number = 1; number <= static_cast<int>(ao2::TextColor::grey); ++number) {
        if (const auto color = colorOf(colors, u"c%1"_s.arg(number))) {
            look.colors.insert(static_cast<ao2::TextColor>(number), *color);
        }
    }
    return look;
}

} // namespace ao::courtroom
