#pragma once

#include <QLatin1StringView>
#include <QStringView>

#include <span>

namespace ao2::detail {

// One value of a spec enum: its name in JSON and its integer in FantaCode (0 when it has none).
template<class E>
struct EnumEntry
{
    E value;
    QLatin1StringView name;
    int wire;
};

// Specialised by the generated tables.
template<class E>
constexpr std::span<const EnumEntry<E>> enumEntries() = delete;

template<class E>
bool enumFromName(QStringView name, E &out)
{
    for (const EnumEntry<E> &entry : enumEntries<E>()) {
        if (name == entry.name) {
            out = entry.value;
            return true;
        }
    }
    return false;
}

template<class E>
bool enumFromWire(int wire, E &out)
{
    for (const EnumEntry<E> &entry : enumEntries<E>()) {
        if (wire == entry.wire) {
            out = entry.value;
            return true;
        }
    }
    return false;
}

template<class E>
QLatin1StringView enumName(E value)
{
    for (const EnumEntry<E> &entry : enumEntries<E>()) {
        if (value == entry.value)
            return entry.name;
    }
    return {};
}

template<class E>
int enumWire(E value)
{
    for (const EnumEntry<E> &entry : enumEntries<E>()) {
        if (value == entry.value)
            return entry.wire;
    }
    return 0;
}

// One flag of a bit-packed object (the MC effects): the member and its bit.
template<class T>
struct FlagBit
{
    bool T::*member;
    int bit;
};

// How an object sits in one FantaCode slot: its separator, its field count, and the legacy leniencies.
struct ObjectWire
{
    QChar separator;
    qsizetype fields;
    bool acceptEscapedAmpersand;
    bool blankIsDefault;
};

} // namespace ao2::detail
