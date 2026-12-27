#include "json_reader.h"

#include <cmath>
#include <limits>

namespace ao2::detail {

namespace {

constexpr QLatin1StringView headerKey("$header");
constexpr QLatin1StringView legacyHeaderKey("header");

} // namespace

bool toInt(const QJsonValue &json, int &out)
{
    if (!json.isDouble())
        return false;
    const double number = json.toDouble();
    if (std::trunc(number) != number || number < std::numeric_limits<int>::min()
        || number > std::numeric_limits<int>::max())
        return false;
    out = static_cast<int>(number);
    return true;
}

std::optional<QJsonValue> JsonReader::find(QLatin1StringView key, Need need)
{
    m_known.append(key);
    const QJsonValue json = m_object.value(key);
    if (json.isUndefined()) {
        if (need == Need::Required)
            failField(key, QLatin1StringView("missing"));
        return std::nullopt;
    }
    ++m_present;
    return json;
}

void JsonReader::ignore(QLatin1StringView key)
{
    find(key, Need::Optional);
}

void JsonReader::string(QLatin1StringView key, QString &out, Need need)
{
    const std::optional<QJsonValue> json = find(key, need);
    if (!json)
        return;
    if (json->isString())
        out = json->toString();
    else
        failField(key, QLatin1StringView("must be a string"));
}

void JsonReader::string(QLatin1StringView key, std::optional<QString> &out)
{
    QString text;
    string(key, text, Need::Optional);
    if (m_object.contains(key))
        out = std::move(text);
}

void JsonReader::boolean(QLatin1StringView key, std::optional<bool> &out)
{
    bool value = false;
    boolean(key, value, Need::Optional);
    if (m_object.contains(key))
        out = value;
}

void JsonReader::integer(QLatin1StringView key, int &out, Need need)
{
    const std::optional<QJsonValue> json = find(key, need);
    if (json && !toInt(*json, out))
        failField(key, QLatin1StringView("must be a whole number that fits an int"));
}

void JsonReader::boolean(QLatin1StringView key, bool &out, Need need)
{
    const std::optional<QJsonValue> json = find(key, need);
    if (!json)
        return;
    if (json->isBool())
        out = json->toBool();
    else
        failField(key, QLatin1StringView("must be true or false"));
}

void JsonReader::value(const QJsonValue &json, QLatin1StringView key, QString &out)
{
    if (json.isString())
        out = json.toString();
    else
        failField(key, QLatin1StringView("items must be strings"));
}

void JsonReader::value(const QJsonValue &json, QLatin1StringView key, int &out)
{
    if (!toInt(json, out))
        failField(key, QLatin1StringView("items must be whole numbers that fit an int"));
}

void JsonReader::takeExtras(QJsonObject &extras) const
{
    for (auto it = m_object.begin(); it != m_object.end(); ++it) {
        const QString key = it.key();
        if (key == headerKey || key == legacyHeaderKey)
            continue;
        if (std::ranges::find(m_known, key) == m_known.end())
            extras.insert(key, it.value());
    }
}

void JsonReader::rejectUnknownKeys()
{
    if (m_object.size() != m_present)
        fail(QLatin1StringView("has a key the spec does not define"));
}

} // namespace ao2::detail
