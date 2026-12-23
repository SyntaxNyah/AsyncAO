#pragma once

#include "ao2/packets.h"

#include <QString>
#include <QStringView>

#include <expected>
#include <optional>

namespace ao2 {

// The two wire forms of a packet; the text form is called FantaCode in aolib.
enum class WireFormat { Text, Json };

struct ParseError
{
    enum class Kind {
        UnknownHeader, // a well-formed frame whose header this side does not receive
        Damaged, // the frame or one of its fields does not follow the spec
    };

    Kind kind = Kind::Damaged;
    QString header; // empty when the frame has none
    QString reason;

    bool operator==(const ParseError &) const = default;
};

struct WriteError
{
    QString header;
    QString reason;

    bool operator==(const WriteError &) const = default;
};

// A frame is read in the form it starts with: '{' is JSON, anything else FantaCode.
[[nodiscard]] std::expected<PacketToClient, ParseError> readPacketToClient(QStringView frame);
[[nodiscard]] std::expected<PacketToServer, ParseError> readPacketToServer(QStringView frame);

// Fails when the packet has no form in the wire format, or a value would not survive it.
[[nodiscard]] std::expected<QString, WriteError> writePacket(const PacketToClient &packet, WireFormat format);
[[nodiscard]] std::expected<QString, WriteError> writePacket(const PacketToServer &packet, WireFormat format);

// The header of a frame without reading the rest of it.
[[nodiscard]] std::expected<QString, ParseError> readHeader(QStringView frame);

// The player mark of Akashi's several_players, "@3#" in front of a packet.
struct MarkedFrame
{
    std::optional<int> player; // empty when the frame has no valid mark
    QString frame; // without the mark

    bool operator==(const MarkedFrame &) const = default;
};

[[nodiscard]] MarkedFrame splitPlayerMark(QStringView frame);
// Empty for a negative player.
[[nodiscard]] std::optional<QString> addPlayerMark(int player, QStringView frame);

} // namespace ao2
