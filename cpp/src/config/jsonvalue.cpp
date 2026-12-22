#include "config/jsonvalue.h"

#include <QJsonArray>

#include <algorithm>
#include <cmath>
#include <limits>

namespace ao::config {

std::optional<bool> JsonValue<bool>::read(const QJsonValue &json)
{
    return json.isBool() ? std::optional(json.toBool()) : std::nullopt;
}

std::optional<int> JsonValue<int>::read(const QJsonValue &json)
{
    const double number = json.toDouble();
    const bool isInt = json.isDouble() && std::trunc(number) == number && number >= std::numeric_limits<int>::min()
        && number <= std::numeric_limits<int>::max();
    return isInt ? std::optional(static_cast<int>(number)) : std::nullopt;
}

std::optional<double> JsonValue<double>::read(const QJsonValue &json)
{
    return json.isDouble() ? std::optional(json.toDouble()) : std::nullopt;
}

std::optional<QString> JsonValue<QString>::read(const QJsonValue &json)
{
    return json.isString() ? std::optional(json.toString()) : std::nullopt;
}

QJsonValue JsonValue<QStringList>::write(const QStringList &value)
{
    return QJsonArray::fromStringList(value);
}

std::optional<QStringList> JsonValue<QStringList>::read(const QJsonValue &json)
{
    const QJsonArray array = json.toArray();
    const bool onlyText
        = json.isArray() && std::ranges::all_of(array, [](const QJsonValue &item) { return item.isString(); });
    if (!onlyText) {
        return std::nullopt;
    }
    QStringList texts;
    for (const auto &item : array) {
        texts.append(item.toString());
    }
    return texts;
}

} // namespace ao::config
