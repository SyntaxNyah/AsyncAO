#pragma once

#include <QJsonValue>
#include <QString>
#include <QStringList>

#include <optional>

namespace ao::config {

// How a type is written to the settings file. Reading returns nothing when the file holds something else.
// A type of our own gets a specialisation next to the setting that uses it.
template<typename T> struct JsonValue;

template<> struct JsonValue<bool>
{
    [[nodiscard]] static QJsonValue write(bool value) { return value; }
    [[nodiscard]] static std::optional<bool> read(const QJsonValue &json);
};

template<> struct JsonValue<int>
{
    [[nodiscard]] static QJsonValue write(int value) { return value; }
    [[nodiscard]] static std::optional<int> read(const QJsonValue &json);
};

template<> struct JsonValue<double>
{
    [[nodiscard]] static QJsonValue write(double value) { return value; }
    [[nodiscard]] static std::optional<double> read(const QJsonValue &json);
};

template<> struct JsonValue<QString>
{
    [[nodiscard]] static QJsonValue write(const QString &value) { return value; }
    [[nodiscard]] static std::optional<QString> read(const QJsonValue &json);
};

template<> struct JsonValue<QStringList>
{
    [[nodiscard]] static QJsonValue write(const QStringList &value);
    [[nodiscard]] static std::optional<QStringList> read(const QJsonValue &json);
};

} // namespace ao::config
