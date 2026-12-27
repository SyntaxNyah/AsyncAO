#pragma once

#include "enum_table.h"
#include "status.h"

#include <QJsonObject>
#include <QJsonValue>
#include <QList>

#include <optional>
#include <type_traits>

namespace ao2::detail {

// Writes JSON objects with their keys in the order the calls come, which QJsonObject cannot do.
class JsonWriter : public Status
{
public:
    // A packet starts with its "$header"; a nested object with nothing.
    explicit JsonWriter(QLatin1StringView header);
    JsonWriter() = default;

    // The packet, closed after its extras.
    [[nodiscard]] QString frame(const QJsonObject &extras);
    // The fields so far, for a nested object.
    [[nodiscard]] QString object() const { return m_text + u'}'; }

    template<class T>
    void field(QLatin1StringView key, const T &value);
    template<class T>
    void field(QLatin1StringView key, const std::optional<T> &value);
    void constant(QLatin1StringView key, QLatin1StringView value);

    // A value on its own, for lists and for the hand-written codecs.
    void put(const QString &value);
    void put(int value);
    void put(bool value);
    void put(const QJsonValue &value);
    template<class E>
        requires std::is_enum_v<E>
    void put(const E &value);
    template<class T>
    void put(const QList<T> &values);
    template<class T>
        requires(!std::is_enum_v<T>)
    void put(const T &value);

    void beginKey(QLatin1StringView key);

private:
    QString m_text = QString(u'{');
    QList<QLatin1StringView> m_keys;
    bool m_first = true;
};

template<class T>
void JsonWriter::field(QLatin1StringView key, const T &value)
{
    beginKey(key);
    put(value);
}

template<class T>
void JsonWriter::field(QLatin1StringView key, const std::optional<T> &value)
{
    if (!value) {
        m_keys.append(key);
        return;
    }
    beginKey(key);
    put(*value);
}

template<class E>
    requires std::is_enum_v<E>
void JsonWriter::put(const E &value)
{
    put(QString(enumName(value)));
}

template<class T>
void JsonWriter::put(const QList<T> &values)
{
    m_text += u'[';
    bool first = true;
    for (const T &value : values) {
        if (!first)
            m_text += u',';
        first = false;
        put(value);
    }
    m_text += u']';
}

template<class T>
    requires(!std::is_enum_v<T>)
void JsonWriter::put(const T &value)
{
    JsonWriter nested;
    writeJson(nested, value);
    absorb(nested, QLatin1StringView("nested object"));
    m_text += nested.object();
}

} // namespace ao2::detail
