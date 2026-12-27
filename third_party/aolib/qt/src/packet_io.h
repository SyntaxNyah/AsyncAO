#pragma once

#include "ao2/codec.h"
#include "json_reader.h"
#include "json_writer.h"
#include "text_reader.h"
#include "text_writer.h"

namespace ao2::detail {

// Filled in by the generated tables.
template<class Packet>
inline constexpr QLatin1StringView packetHeader{};
template<class Packet>
inline constexpr bool jsonOnly = false;
// The fewest slots a FantaCode packet may have, when the spec sets one.
template<class Packet>
inline constexpr qsizetype minSlots = 0;

// The generated checks of values; a packet without any has none to run.
template<class Packet>
void constrain(Status &, const Packet &)
{
}

template<class Packet, class Variant>
std::expected<Variant, QString> readTextAs(TextReader &in)
{
    if constexpr (minSlots<Packet> > 0) {
        if (!in.hasSlots(minSlots<Packet>))
            return std::unexpected(QLatin1StringView("needs at least ") + QString::number(minSlots<Packet>) + QLatin1StringView(" fields"));
    }
    Packet packet;
    readText(in, packet);
    if (!in.failed())
        constrain(in, packet);
    if (in.failed())
        return std::unexpected(in.reason());
    return Variant(std::move(packet));
}

template<class Packet, class Variant>
std::expected<Variant, QString> readJsonAs(const QJsonObject &object)
{
    JsonReader in(object);
    Packet packet;
    readJson(in, packet);
    in.takeExtras(packet.extras);
    if (!in.failed())
        constrain(in, packet);
    if (in.failed())
        return std::unexpected(in.reason());
    return Variant(std::move(packet));
}

template<class Packet>
std::expected<QString, WriteError> writeTextOf(const Packet &packet)
{
    const QString header(packetHeader<Packet>);
    if constexpr (jsonOnly<Packet>) {
        return std::unexpected(WriteError{header, QStringLiteral("has no FantaCode form")});
    } else {
        TextWriter out(packetHeader<Packet>);
        constrain(out, packet);
        if (!out.failed())
            writeText(out, packet);
        if (out.failed())
            return std::unexpected(WriteError{header, out.reason()});
        return out.frame();
    }
}

template<class Packet>
std::expected<QString, WriteError> writeJsonOf(const Packet &packet)
{
    JsonWriter out(packetHeader<Packet>);
    constrain(out, packet);
    if (!out.failed())
        writeJson(out, packet);
    const QString frame = out.failed() ? QString() : out.frame(packet.extras);
    if (out.failed())
        return std::unexpected(WriteError{QString(packetHeader<Packet>), out.reason()});
    return frame;
}

} // namespace ao2::detail
