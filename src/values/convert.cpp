// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "values/convert.h"

#include <QStringList>

#include <algorithm>
#include <cmath>
#include <limits>

namespace ao::values {

namespace {

bool isText(const QVariant &value)
{
    return value.typeId() == QMetaType::QString;
}

std::optional<double> toNumber(const QVariant &value)
{
    bool isNumber = false;
    const double number = value.toDouble(&isNumber);
    const bool isUsable = isNumber && std::isfinite(number) && value.typeId() != QMetaType::Bool;
    return isUsable ? std::optional(number) : std::nullopt;
}

std::optional<QVariant> toBool(const QVariant &value)
{
    const QString text = value.toString();
    const bool isTrue = text == u"true" || text == u"1";
    const bool isFalse = text == u"false" || text == u"0";
    return isTrue || isFalse ? std::optional<QVariant>(isTrue) : std::nullopt;
}

std::optional<QVariant> toInt(const QVariant &value)
{
    const std::optional<double> number = toNumber(value);
    const bool isInt = number && std::trunc(*number) == *number && *number >= std::numeric_limits<int>::min()
        && *number <= std::numeric_limits<int>::max();
    return isInt ? std::optional<QVariant>(static_cast<int>(*number)) : std::nullopt;
}

std::optional<QVariant> toText(const QVariant &value)
{
    const bool isPlain = isText(value) || value.typeId() == QMetaType::Bool || toNumber(value);
    return isPlain ? std::optional<QVariant>(value.toString()) : std::nullopt;
}

std::optional<QVariant> toTexts(const QVariant &value)
{
    const bool isList = value.typeId() == QMetaType::QVariantList;
    const bool onlyTexts = isList && std::ranges::all_of(value.toList(), isText);
    return onlyTexts ? std::optional<QVariant>(value.toStringList()) : std::nullopt;
}

} // namespace

std::optional<QVariant> converted(const QVariant &value, QMetaType type)
{
    // Even a double is not always usable, because it can be infinite.
    if (value.metaType() == type && type != QMetaType::fromType<double>()) {
        return value;
    }
    switch (type.id()) {
    case QMetaType::Bool:
        return toBool(value);
    case QMetaType::Int:
        return toInt(value);
    case QMetaType::Double:
        return toNumber(value);
    case QMetaType::QString:
        return toText(value);
    case QMetaType::QStringList:
        return toTexts(value);
    default:
        break;
    }
    QVariant result = value;
    const bool isName = isText(value) && !value.toString().isEmpty();
    const bool canBe = isName || !type.flags().testFlag(QMetaType::IsEnumeration);
    return canBe && result.convert(type) ? std::optional(result) : std::nullopt;
}

std::optional<int> numberIn(const QString &text)
{
    bool isNumber = false;
    const int number = text.toInt(&isNumber);
    return isNumber ? std::optional(number) : std::nullopt;
}

} // namespace ao::values
