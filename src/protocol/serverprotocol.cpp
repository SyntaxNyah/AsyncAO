// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "protocol/serverprotocol.h"

#include <QJsonArray>
#include <QJsonDocument>
#include <QJsonObject>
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

QString encodeLogin(const LoginPacket &packet, bool isJson)
{
    constexpr QLatin1StringView header{"AUTH"};
    if (isJson) {
        const QJsonObject object{{u"$header"_s, header},
                                 {u"credentials"_s, QJsonArray::fromStringList(packet.credentials)}};
        return QString::fromUtf8(QJsonDocument(object).toJson(QJsonDocument::Compact));
    }
    QStringList parts{header};
    for (QString field : packet.credentials) {
        parts.append(field.replace(u'#', u"<num>"_s)
                         .replace(u'%', u"<percent>"_s)
                         .replace(u'$', u"<dollar>"_s)
                         .replace(u'&', u"<and>"_s));
    }
    parts.append(u"%"_s);
    return parts.join(fieldSeparator);
}

// Servers know MEX and pair groups only as text. In JSON, those with an older aolib refuse MC for its new field
// "no_repeat"; in text it is only one more bit.
bool isAlwaysText(const ao2::PacketToServer &packet)
{
    return std::holds_alternative<ao2::MEXToServer>(packet) || std::holds_alternative<ao2::PGToServer>(packet)
        || std::holds_alternative<ao2::PGP>(packet) || std::holds_alternative<ao2::MCToServer>(packet);
}

std::expected<QString, ProtocolError> encodePacket(const ao2::PacketToServer &packet, const LegacyFields &legacy,
                                                   bool usesJson)
{
    const bool isJson = usesJson && !isAlwaysText(packet);
    const auto frame = ao2::writePacket(packet, isJson ? ao2::WireFormat::Json : ao2::WireFormat::Text);
    if (!frame) {
        return std::unexpected(ProtocolError{.header = frame.error().header, .reason = frame.error().reason});
    }
    return isJson ? *frame : withLegacyFields(*frame, legacy);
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
    const auto *login = std::get_if<LoginPacket>(&packet.packet);
    const std::expected<QString, ProtocolError> frame = login != nullptr
        ? encodeLogin(*login, m_usesJson)
        : encodePacket(std::get<ao2::PacketToServer>(packet.packet), packet.legacy, m_usesJson);
    if (!frame) {
        return frame;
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
