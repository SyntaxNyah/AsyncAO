// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include <QString>
#include <QStringList>
#include <QStringView>

#include <ao2/codec.h>
#include <expected>
#include <limits>
#include <map>
#include <optional>
#include <variant>
#include <vector>

namespace ao::protocol {

// A connection can have several players. What is meant for only one of them carries that player's number.
struct ReceivedPacket
{
    std::optional<int> player;
    ao2::PacketToClient packet;
};

// The fields of a text form, counted from 0 for the one after the header; from first up to end, which is not in it.
struct FieldRange
{
    qsizetype first = 0;
    qsizetype end = std::numeric_limits<qsizetype>::max();
};

// What a server of old needs different from the text form aolib writes. These servers count the fields of a packet.
// JSON is written as it is.
struct LegacyFields
{
    std::vector<FieldRange> omitted;
    // The text of a field by its place; the text is not escaped again.
    std::map<qsizetype, QString> replaced;
};

// AUTH from a client, which aolib 2.7 does not know. The login method in FL tells what belongs in it.
struct LoginPacket
{
    QStringList credentials;
};

struct OutgoingPacket
{
    // The first player of a connection has no number here.
    std::optional<int> player;
    std::variant<ao2::PacketToServer, LoginPacket> packet;
    LegacyFields legacy;
};

struct ProtocolError
{
    QString header;
    QString reason;
};

// Turns the frames a server sends into packets, and the client's packets into frames in the form the server uses.
class ServerProtocol
{
public:
    [[nodiscard]] std::expected<ReceivedPacket, ProtocolError> receive(QStringView frame);
    [[nodiscard]] std::expected<QString, ProtocolError> encode(const OutgoingPacket &packet) const;
    [[nodiscard]] bool usesJson() const { return m_usesJson; }

private:
    bool m_usesJson = false;
};

} // namespace ao::protocol
