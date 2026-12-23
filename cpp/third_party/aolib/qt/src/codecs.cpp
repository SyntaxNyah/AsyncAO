#include "codecs.h"

#include "generated/tables.h"

using namespace Qt::StringLiterals;

namespace ao2::detail {

namespace {

constexpr QLatin1StringView updateTypeKey("update_type");
constexpr QLatin1StringView updateDataKey("update_data");

bool holdsNumbers(const ARUP &packet)
{
    return packet.update_type == AreaUpdateType::player_count;
}

// RT: the first slot is the wire animation or the custom name, the second a variant number.
struct RtSlots
{
    RTAnimation animation = RTAnimation::witness_testimony;
    QString name;
};

constexpr QLatin1StringView testimonyOne("testimony1");
constexpr QLatin1StringView testimonyTwo("testimony2");
constexpr QLatin1StringView judgeRuling("judgeruling");
constexpr int variantDefault = 0;
constexpr int variantEnd = 1;
constexpr int variantNotGuilty = 0;
constexpr int variantGuilty = 1;

template<class Rt>
void readRt(TextReader &in, Rt &packet)
{
    const std::optional<QStringView> first = in.take();
    const std::optional<QStringView> second = in.take();

    int variant = variantDefault;
    if (second && isWireInteger(*second) && !parseWireInt(*second, variant))
        return in.failField("variant"_L1, notANumber(*second));

    const QStringView slot = first.value_or(QStringView());
    if (slot.isEmpty())
        return in.failField("animation"_L1, u"empty"_s);
    if (slot == testimonyOne) {
        packet.animation = variant == variantEnd ? RTAnimation::end_animation : RTAnimation::witness_testimony;
    } else if (slot == testimonyTwo) {
        packet.animation = RTAnimation::cross_examination;
    } else if (slot == judgeRuling) {
        if (variant == variantNotGuilty)
            packet.animation = RTAnimation::not_guilty;
        else if (variant == variantGuilty)
            packet.animation = RTAnimation::guilty;
        else
            in.failField("variant"_L1, unknownNumber(variant));
    } else {
        packet.animation = RTAnimation::custom;
        packet.name = unescapeFanta(slot);
    }
}

template<class Rt>
void writeRt(TextWriter &out, const Rt &packet)
{
    switch (packet.animation) {
    case RTAnimation::witness_testimony:
        out.constant(testimonyOne);
        out.integer(variantDefault);
        break;
    case RTAnimation::end_animation:
        out.constant(testimonyOne);
        out.integer(variantEnd);
        break;
    case RTAnimation::cross_examination:
        out.constant(testimonyTwo);
        out.integer(variantDefault);
        break;
    case RTAnimation::not_guilty:
        out.constant(judgeRuling);
        out.integer(variantNotGuilty);
        break;
    case RTAnimation::guilty:
        out.constant(judgeRuling);
        out.integer(variantGuilty);
        break;
    case RTAnimation::custom:
        out.string(packet.name);
        break;
    }
}

} // namespace

// ARUP: the update type picks whether the areas carry numbers or text.
void readText(TextReader &in, ARUP &packet)
{
    in.wireEnum(packet.update_type, updateTypeKey);
    const bool numbers = holdsNumbers(packet);
    while (const std::optional<QStringView> slot = in.take()) {
        if (in.failed())
            return;
        int number = 0;
        if (!numbers)
            packet.update_data.append(unescapeFanta(*slot));
        else if (parseWireInt(*slot, number))
            packet.update_data.append(QString::number(number));
        else
            return in.failField(updateDataKey, notANumber(*slot));
    }
}

void writeText(TextWriter &out, const ARUP &packet)
{
    out.wireEnum(packet.update_type);
    for (const QString &value : packet.update_data) {
        int number = 0;
        if (!holdsNumbers(packet))
            out.string(value);
        else if (parseWireInt(value, number))
            out.integer(number);
        else
            return out.failField(updateDataKey, notANumber(value));
    }
}

void readJson(JsonReader &in, ARUP &packet)
{
    in.enumeration(updateTypeKey, packet.update_type, Need::Required);
    const std::optional<QJsonValue> data = in.find(updateDataKey, Need::Required);
    if (!data)
        return;
    if (!data->isArray())
        return in.failField(updateDataKey, u"must be an array"_s);
    for (const QJsonValue item : data->toArray()) {
        int number = 0;
        if (item.isString())
            packet.update_data.append(item.toString());
        else if (toInt(item, number))
            packet.update_data.append(QString::number(number));
        else
            return in.failField(updateDataKey, u"items must be strings or whole numbers"_s);
    }
}

void writeJson(JsonWriter &out, const ARUP &packet)
{
    out.field(updateTypeKey, packet.update_type);
    out.beginKey(updateDataKey);
    if (!holdsNumbers(packet)) {
        out.put(packet.update_data);
        return;
    }
    QList<int> numbers;
    for (const QString &value : packet.update_data) {
        int number = 0;
        if (!parseWireInt(value, number))
            return out.failField(updateDataKey, notANumber(value));
        numbers.append(number);
    }
    out.put(numbers);
}

void readText(TextReader &in, RTToClient &packet)
{
    readRt(in, packet);
}

void writeText(TextWriter &out, const RTToClient &packet)
{
    writeRt(out, packet);
}

void readText(TextReader &in, RTToServer &packet)
{
    readRt(in, packet);
}

void writeText(TextWriter &out, const RTToServer &packet)
{
    writeRt(out, packet);
}

} // namespace ao2::detail
