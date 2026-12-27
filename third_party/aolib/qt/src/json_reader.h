#pragma once

#include "enum_table.h"
#include "status.h"

#include <QJsonArray>
#include <QJsonObject>
#include <QJsonValue>
#include <QList>
#include <QStringList>

#include <optional>

namespace ao2::detail {

enum class Need { Optional, Required };

// Reads the fields of one JSON object. A field that is absent keeps its value, unless it is required.
class JsonReader : public Status
{
public:
    explicit JsonReader(QJsonObject object)
        : m_object(std::move(object))
    {
    }

    void string(QLatin1StringView key, QString &out, Need need);
    void string(QLatin1StringView key, std::optional<QString> &out);
    void integer(QLatin1StringView key, int &out, Need need);
    void boolean(QLatin1StringView key, bool &out, Need need);
    void boolean(QLatin1StringView key, std::optional<bool> &out);
    // A field the packet fills by itself; whatever the frame holds is left out of the extras.
    void ignore(QLatin1StringView key);

    template<class E>
    void enumeration(QLatin1StringView key, E &out, Need need);

    template<class T>
    void object(QLatin1StringView key, T &out, Need need);

    template<class T>
    void list(QLatin1StringView key, QList<T> &out, Need need);

    // The keys no field named go to extras, except the header.
    void takeExtras(QJsonObject &extras) const;
    // The object may hold no key that no field named.
    void rejectUnknownKeys();

    // The raw value, for the hand-written codecs.
    std::optional<QJsonValue> find(QLatin1StringView key, Need need);

private:
    template<class T>
    void value(const QJsonValue &json, QLatin1StringView key, T &out);
    void value(const QJsonValue &json, QLatin1StringView key, QString &out);
    void value(const QJsonValue &json, QLatin1StringView key, int &out);

    QJsonObject m_object;
    QList<QLatin1StringView> m_known;
    qsizetype m_present = 0;
};

// Whole numbers that fit an int; Qt keeps every JSON number as a double.
bool toInt(const QJsonValue &json, int &out);

template<class E>
void JsonReader::enumeration(QLatin1StringView key, E &out, Need need)
{
    const std::optional<QJsonValue> json = find(key, need);
    if (!json)
        return;
    if (!json->isString())
        return failField(key, QLatin1StringView("must be a string"));
    if (!enumFromName(json->toString(), out))
        failField(key, unknownName(json->toString()));
}

template<class T>
void JsonReader::object(QLatin1StringView key, T &out, Need need)
{
    const std::optional<QJsonValue> json = find(key, need);
    if (!json)
        return;
    if (!json->isObject())
        return failField(key, QLatin1StringView("must be an object"));
    JsonReader fields(json->toObject());
    readJson(fields, out);
    fields.rejectUnknownKeys();
    absorb(fields, key);
}

template<class T>
void JsonReader::value(const QJsonValue &json, QLatin1StringView key, T &out)
{
    if (!json.isObject())
        return failField(key, QLatin1StringView("must be an object"));
    JsonReader fields(json.toObject());
    readJson(fields, out);
    fields.rejectUnknownKeys();
    absorb(fields, key);
}

template<class T>
void JsonReader::list(QLatin1StringView key, QList<T> &out, Need need)
{
    const std::optional<QJsonValue> json = find(key, need);
    if (!json)
        return;
    if (!json->isArray())
        return failField(key, QLatin1StringView("must be an array"));
    const QJsonArray array = json->toArray();
    out.clear();
    out.reserve(array.size());
    for (const QJsonValue item : array) {
        T element{};
        if constexpr (std::is_enum_v<T>) {
            if (!item.isString() || !enumFromName(item.toString(), element))
                return failField(key, QLatin1StringView("not a known value"));
        } else {
            value(item, key, element);
        }
        if (failed())
            return;
        out.append(std::move(element));
    }
}

} // namespace ao2::detail
