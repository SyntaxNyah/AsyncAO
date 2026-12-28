// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "protocol/serverprotocol.h"

#include <QStringList>

#include <algorithm>

namespace ao::protocol {

using namespace Qt::StringLiterals;

namespace {

constexpr QChar fieldSeparator = u'#';
// The header comes first, and the last part is the closing "%".
constexpr qsizetype headerParts = 1;
constexpr qsizetype closingParts = 1;

bool isOmitted(qsizetype field, const std::vector<FieldRange> &omitted)
{
    return std::ranges::any_of(omitted,
                               [field](const FieldRange &range) { return field >= range.first && field < range.end; });
}

QString withLegacyFields(const QString &frame, const LegacyFields &legacy)
{
    if (legacy.omitted.empty() && legacy.replaced.empty()) {
        return frame;
    }
    const QStringList parts = frame.split(fieldSeparator);
    const qsizetype fieldCount = parts.size() - headerParts - closingParts;
    QStringList result{parts.first()};
    for (qsizetype field = 0; field < fieldCount; ++field) {
        if (isOmitted(field, legacy.omitted)) {
            continue;
        }
        const auto replacement = legacy.replaced.find(field);
        result.append(replacement != legacy.replaced.end() ? replacement->second : parts.at(headerParts + field));
    }
    result.append(parts.last());
    return result.join(fieldSeparator);
}

bool announcesJson(const ao2::PacketToClient &packet)
{
    const auto *greeting = std::get_if<ao2::decryptor>(&packet);
    return greeting != nullptr && greeting->value.compare(u"json"_s, Qt::CaseInsensitive) == 0;
}

} // namespace

std::expected<ReceivedPacket, ProtocolError> ServerProtocol::receive(QStringView frame)
{
    const ao2::MarkedFrame marked = ao2::splitPlayerMark(frame);
    auto packet = ao2::readPacketToClient(marked.frame);
    if (!packet) {
        return std::unexpected(ProtocolError{.header = packet.error().header, .reason = packet.error().reason});
    }
    // A server that sends JSON, or announces it in its decryptor greeting, gets JSON back.
    if (marked.frame.startsWith(u'{') || announcesJson(*packet)) {
        m_usesJson = true;
    }
    return ReceivedPacket{.player = marked.player, .packet = std::move(*packet)};
}

std::expected<QString, ProtocolError> ServerProtocol::encode(const OutgoingPacket &packet) const
{
    // Servers know MEX and pair groups only as text. In JSON, those with an older aolib refuse MC for its new field
    // "no_repeat"; in text it is only one more bit.
    const bool isAlwaysText = std::holds_alternative<ao2::MEXToServer>(packet.packet)
        || std::holds_alternative<ao2::PGToServer>(packet.packet) || std::holds_alternative<ao2::PGP>(packet.packet)
        || std::holds_alternative<ao2::MCToServer>(packet.packet);
    const bool isJson = m_usesJson && !isAlwaysText;
    const auto format = isJson ? ao2::WireFormat::Json : ao2::WireFormat::Text;
    auto frame = ao2::writePacket(packet.packet, format);
    if (!frame) {
        return std::unexpected(ProtocolError{.header = frame.error().header, .reason = frame.error().reason});
    }
    if (!isJson) {
        *frame = withLegacyFields(*frame, packet.legacy);
    }
    if (!packet.player) {
        return *frame;
    }
    const auto marked = ao2::addPlayerMark(*packet.player, *frame);
    if (!marked) {
        return std::unexpected(ProtocolError{.header = {}, .reason = u"a player has no negative number"_s});
    }
    return *marked;
}

} // namespace ao::protocol
