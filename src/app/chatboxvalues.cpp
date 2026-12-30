// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/chatboxvalues.h"

#include "app/chattext.h"
#include "ui/flag.h"

#include <QRegularExpression>

namespace ao::app {

using namespace Qt::StringLiterals;

namespace {

constexpr QStringView variablePrefix = u"--chat-";

QString percent(double part, double whole)
{
    constexpr double hundred = 100;
    return QString::number(part / whole * hundred);
}

void addArea(QHash<QString, QString> &values, const QString &name, const QRectF &place, const QSizeF &around)
{
    values.insert(name + u".left"_s, percent(place.left(), around.width()));
    values.insert(name + u".top"_s, percent(place.top(), around.height()));
    values.insert(name + u".width"_s, percent(place.width(), around.width()));
    values.insert(name + u".height"_s, percent(place.height(), around.height()));
}

void addLetters(QHash<QString, QString> &values, const QString &name, const courtroom::ChatboxLetters &letters,
                double stageHeight)
{
    // It becomes a part of the theme's style, so nothing else may be in it.
    static const QRegularExpression fontName(u"^[\\w -]+$"_s, QRegularExpression::UseUnicodePropertiesOption);
    values.insert(name + u".sized"_s, ui::flag(letters.size.has_value()));
    values.insert(name + u".size"_s, letters.size ? percent(*letters.size, stageHeight) : u"inherit"_s);
    values.insert(name + u".color"_s, letters.color.name());
    values.insert(name + u".weight"_s, letters.isBold ? u"bold"_s : u"normal"_s);
    values.insert(name + u".font"_s,
                  fontName.match(letters.font).hasMatch() ? u"'%1'"_s.arg(letters.font) : u"inherit"_s);
    values.insert(name + u".outline"_s, letters.outline ? letters.outline->name() : u"transparent"_s);
}

QString nameOf(Qt::Alignment alignment)
{
    return alignment == Qt::AlignRight ? u"right"_s : alignment == Qt::AlignHCenter ? u"center"_s : u"left"_s;
}

} // namespace

QHash<QString, QString> chatboxValues(const std::optional<stage::PreparedChatbox> &chatbox)
{
    const courtroom::ChatboxLook look = chatbox ? chatbox->look : courtroom::readChatboxLook({});
    QHash<QString, QString> values;
    addArea(values, u"box"_s, look.box, look.stage);
    addArea(values, u"box.name"_s, look.name, look.box.size());
    addArea(values, u"box.text"_s, look.text, look.box.size());
    addLetters(values, u"box.name"_s, look.nameLetters, look.stage.height());
    addLetters(values, u"box.text"_s, look.textLetters, look.stage.height());
    values.insert(u"box.text.placed"_s, ui::flag(look.isTextPlaced));
    values.insert(u"box.name.align"_s, nameOf(look.nameAlignment));
    for (int number = static_cast<int>(ao2::TextColor::green); number <= static_cast<int>(ao2::TextColor::grey);
         ++number) {
        const auto color = static_cast<ao2::TextColor>(number);
        const auto exact = look.colors.constFind(color);
        values.insert(u"box."_s + variableOf(color).sliced(variablePrefix.size()),
                      exact != look.colors.constEnd() ? exact->name() : u"inherit"_s);
    }
    values.insert(u"box"_s, chatbox ? chatbox->picture.toString() : QString());
    return values;
}

} // namespace ao::app
