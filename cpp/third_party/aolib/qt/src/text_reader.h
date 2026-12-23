#pragma once

#include "enum_table.h"
#include "fanta_text.h"
#include "status.h"

#include <QList>
#include <QStringList>

#include <limits>
#include <optional>
#include <array>

namespace ao2::detail {

// Reads the slots of one FantaCode packet in order; a slot past the end leaves the field as it is.
class TextReader : public Status
{
public:
    // The slots of `text`, which are separated by `separator`; the last of `maxParts` keeps the rest.
    TextReader(QStringView text, QChar separator, qsizetype maxParts = std::numeric_limits<qsizetype>::max())
        : m_text(text)
        , m_separator(separator)
        , m_partsLeft(maxParts)
    {
    }

    // A reader with no slot at all, which is not the same as one empty slot.
    static TextReader withoutSlots(QChar separator)
    {
        TextReader reader(QStringView(), separator);
        reader.m_more = false;
        return reader;
    }

    // The next slot, or nothing past the end.
    std::optional<QStringView> take();
    void skip() { take(); }

    void string(QString &out);
    void string(std::optional<QString> &out);
    void integer(int &out, QLatin1StringView name);
    // A blank slot keeps the field's default.
    void integerOrDefault(int &out, QLatin1StringView name);
    void boolean(bool &out, QLatin1StringView name);
    void boolean(std::optional<bool> &out, QLatin1StringView name);
    // Any text that is no number reads as `unknown`, a blank slot too.
    void integerOr(int &out, int unknown);
    // Only "1" is true.
    void booleanOrFalse(bool &out);
    void booleanOrFalse(std::optional<bool> &out);

    // Whether the packet has at least `count` slots.
    [[nodiscard]] bool hasSlots(qsizetype count) const;

    template<class E>
    void wireEnum(E &out, QLatin1StringView name);
    // A number that names no enumerator reads as `unknown`; text that is no number still fails.
    template<class E>
    void wireEnum(E &out, QLatin1StringView name, E unknown);

    // One slot holding an enumerator's number and, after the separator, a text.
    template<class E>
    void enumWithText(E &base, std::optional<QString> &text, QChar separator, QLatin1StringView name);
    template<class E>
    void enumWithText(E &base, std::optional<QString> &text, QChar separator, QLatin1StringView name, E unknown);

    template<class T, std::size_t N>
    void flags(T &out, const std::array<FlagBit<T>, N> &bits, QLatin1StringView name);

    // With `lenient`, a part that is no number reads as 0.
    template<class T>
    void object(T &out, const ObjectWire &wire, QLatin1StringView name, bool lenient = false);

    // One slot holding a number and, after a '^', a second number.
    void numberWithSuffix(int &base, int &suffix, int suffixDefault, QLatin1StringView baseName,
                          QLatin1StringView suffixName);

    // The same where a part that is no number reads as the given value.
    void numberWithSuffixOr(int &base, int &suffix, int suffixDefault, int baseUnknown, int suffixUnknown);

    // The remaining slots, one item each.
    void rest(QStringList &out);
    void rest(QList<int> &out, QLatin1StringView name);
    template<class E>
    void restEnums(QList<E> &out, QLatin1StringView name);
    template<class T>
    void restObjects(QList<T> &out, const ObjectWire &wire, QLatin1StringView name);

    // One slot holding all items, joined by the separator.
    void joined(QStringList &out, QChar separator);

private:
    template<class E>
    void readEnumWithText(E &base, std::optional<QString> &text, QChar separator, QLatin1StringView name,
                          std::optional<E> unknown);
    template<class Item, class Parse>
    void restWith(QList<Item> &out, Parse parse);

    QStringView m_text;
    QChar m_separator;
    qsizetype m_partsLeft;
    bool m_more = true;
    bool m_lenient = false;
};

template<class E>
void TextReader::wireEnum(E &out, QLatin1StringView name)
{
    const std::optional<QStringView> slot = take();
    if (!slot)
        return;
    int wire = 0;
    if (!parseWireInt(*slot, wire))
        return failField(name, notANumber(*slot));
    if (!enumFromWire(wire, out))
        failField(name, unknownNumber(wire));
}

template<class E>
void TextReader::wireEnum(E &out, QLatin1StringView name, E unknown)
{
    const std::optional<QStringView> slot = take();
    if (!slot)
        return;
    int wire = 0;
    if (!parseWireInt(*slot, wire)) {
        if (!isWireInteger(*slot))
            return failField(name, notANumber(*slot));
        out = unknown;
    } else if (!enumFromWire(wire, out)) {
        out = unknown;
    }
}

template<class E>
void TextReader::enumWithText(E &base, std::optional<QString> &text, QChar separator, QLatin1StringView name)
{
    readEnumWithText(base, text, separator, name, std::optional<E>());
}

template<class E>
void TextReader::enumWithText(E &base, std::optional<QString> &text, QChar separator, QLatin1StringView name, E unknown)
{
    readEnumWithText(base, text, separator, name, std::optional<E>(unknown));
}

template<class E>
void TextReader::readEnumWithText(E &base, std::optional<QString> &text, QChar separator, QLatin1StringView name,
                                  std::optional<E> unknown)
{
    const std::optional<QStringView> slot = take();
    if (!slot)
        return;
    // AO2-Client unescapes the slot before it looks for the separator.
    const QString unescaped = unescapeFanta(*slot);
    const qsizetype cut = unescaped.indexOf(separator);
    const QStringView number = cut < 0 ? QStringView(unescaped) : QStringView(unescaped).first(cut);
    int wire = 0;
    const bool fits = parseWireInt(number, wire);
    if (!fits && !isWireInteger(number))
        return failField(name, notANumber(number));
    if (!fits || !enumFromWire(wire, base)) {
        if (!unknown)
            return failField(name, fits ? unknownNumber(wire) : notANumber(number));
        base = *unknown;
    }
    if (cut >= 0)
        text = unescaped.sliced(cut + 1);
}

template<class T, std::size_t N>
void TextReader::flags(T &out, const std::array<FlagBit<T>, N> &bits, QLatin1StringView name)
{
    const std::optional<QStringView> slot = take();
    if (!slot || slot->isEmpty())
        return;
    int packed = 0;
    if (!parseWireInt(*slot, packed))
        return failField(name, notANumber(*slot));
    for (const FlagBit<T> &flag : bits)
        out.*flag.member = (packed & flag.bit) != 0;
}

template<class T>
void TextReader::object(T &out, const ObjectWire &wire, QLatin1StringView name, bool lenient)
{
    std::optional<QStringView> slot = take();
    if (!slot || (wire.blankIsDefault && slot->isEmpty()))
        return;

    QString unescaped;
    if (wire.acceptEscapedAmpersand && slot->contains(u"<and>")) {
        unescaped = slot->toString().replace(QLatin1StringView("<and>"), QLatin1StringView("&"));
        slot = unescaped;
    }
    TextReader parts(*slot, wire.separator, wire.fields);
    parts.m_lenient = lenient;
    readText(parts, out);
    absorb(parts, name);
}

template<class Item, class Parse>
void TextReader::restWith(QList<Item> &out, Parse parse)
{
    while (std::optional<QStringView> slot = take()) {
        Item item{};
        if (!parse(*slot, item))
            return;
        out.append(std::move(item));
    }
}

template<class E>
void TextReader::restEnums(QList<E> &out, QLatin1StringView name)
{
    restWith(out, [&](QStringView slot, E &item) {
        int wire = 0;
        if (!parseWireInt(slot, wire)) {
            failField(name, notANumber(slot));
            return false;
        }
        if (!enumFromWire(wire, item)) {
            failField(name, unknownNumber(wire));
            return false;
        }
        return true;
    });
}

template<class T>
void TextReader::restObjects(QList<T> &out, const ObjectWire &wire, QLatin1StringView name)
{
    restWith(out, [&](QStringView slot, T &item) {
        TextReader parts(slot, wire.separator, wire.fields);
        readText(parts, item);
        absorb(parts, name);
        return !failed();
    });
}

} // namespace ao2::detail
