#pragma once

#include "enum_table.h"
#include "fanta_text.h"
#include "status.h"

#include <QList>
#include <QStringList>

#include <optional>
#include <array>

namespace ao2::detail {

// Builds the slots of one FantaCode packet; a packet starts with its header, an object with nothing.
class TextWriter : public Status
{
public:
    explicit TextWriter(QLatin1StringView header);
    // The writer for the parts of an object or list that share one slot.
    explicit TextWriter(QChar separator);

    // The packet with its closing "#%".
    [[nodiscard]] QString frame() const;
    [[nodiscard]] const QString &text() const { return m_text; }

    void string(const QString &value);
    // An unset value writes nothing, or an empty slot when a later optional slot is set.
    void string(const std::optional<QString> &value, bool laterSet = false);
    void constant(QLatin1StringView value);
    void integer(int value);
    void boolean(bool value);
    void boolean(const std::optional<bool> &value);

    template<class E>
    void wireEnum(E value);

    template<class T, std::size_t N>
    void flags(const T &value, const std::array<FlagBit<T>, N> &bits);

    template<class T>
    void object(const T &value, const ObjectWire &wire, QLatin1StringView name);

    // The enumerator's number, followed by the separator and the text when the text is set and not empty
    // and the enumerator is not `baseDefault`.
    template<class E>
    void enumWithText(E base, const std::optional<QString> &text, QChar separator, E baseDefault);

    // The base number, followed by '^' and the suffix when both differ from their defaults.
    void numberWithSuffix(int base, int suffix, int baseDefault, int suffixDefault);

    void rest(const QStringList &values);
    void rest(const QList<int> &values);
    template<class E>
    void restEnums(const QList<E> &values);
    template<class T>
    void restObjects(const QList<T> &values, const ObjectWire &wire, QLatin1StringView name);

    // All items in one slot, joined by the separator.
    void joined(const QStringList &values, QChar separator, QLatin1StringView name);

private:
    void beginSlot();
    void appendText(QStringView text);

    QString m_text;
    QChar m_separator;
    bool m_first;
};

template<class E>
void TextWriter::wireEnum(E value)
{
    integer(enumWire(value));
}

template<class E>
void TextWriter::enumWithText(E base, const std::optional<QString> &text, QChar separator, E baseDefault)
{
    integer(enumWire(base));
    if (base == baseDefault || !text || text->isEmpty())
        return;
    m_text += separator;
    appendEscaped(m_text, *text);
}

template<class T, std::size_t N>
void TextWriter::flags(const T &value, const std::array<FlagBit<T>, N> &bits)
{
    int packed = 0;
    for (const FlagBit<T> &flag : bits) {
        if (value.*flag.member)
            packed |= flag.bit;
    }
    integer(packed);
}

template<class T>
void TextWriter::object(const T &value, const ObjectWire &wire, QLatin1StringView name)
{
    TextWriter parts(wire.separator);
    writeText(parts, value);
    absorb(parts, name);
    beginSlot();
    m_text += parts.text();
}

template<class E>
void TextWriter::restEnums(const QList<E> &values)
{
    for (const E value : values)
        wireEnum(value);
}

template<class T>
void TextWriter::restObjects(const QList<T> &values, const ObjectWire &wire, QLatin1StringView name)
{
    for (const T &value : values)
        object(value, wire, name);
}

} // namespace ao2::detail
