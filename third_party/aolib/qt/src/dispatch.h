#pragma once

#include "packet_io.h"

#include <algorithm>
#include <optional>

namespace ao2::detail {

template<class Variant>
struct TextEntry
{
    QLatin1StringView header;
    std::expected<Variant, QString> (*read)(TextReader &);
};

template<class Variant>
struct JsonEntry
{
    QLatin1StringView header;
    std::expected<Variant, QString> (*read)(const QJsonObject &);
};

// Finds the reader for a header in a table sorted by header; nothing for a header the table lacks.
template<class Entry, std::size_t N, class Input>
auto dispatch(const Entry (&table)[N], QStringView header, Input &input)
    -> std::optional<decltype(table[0].read(input))>
{
    const auto entry = std::lower_bound(std::begin(table), std::end(table), header,
                                        [](const Entry &candidate, QStringView wanted) {
                                            return wanted.compare(candidate.header) > 0;
                                        });
    if (entry == std::end(table) || header.compare(entry->header) != 0)
        return std::nullopt;
    return entry->read(input);
}

// Implemented by the generated sources, one pair per wire form and direction.
std::optional<std::expected<PacketToClient, QString>> readTextToClient(QStringView header, TextReader &in);
std::optional<std::expected<PacketToServer, QString>> readTextToServer(QStringView header, TextReader &in);
std::optional<std::expected<PacketToClient, QString>> readJsonToClient(QStringView header, const QJsonObject &object);
std::optional<std::expected<PacketToServer, QString>> readJsonToServer(QStringView header, const QJsonObject &object);

std::expected<QString, WriteError> writeText(const PacketToClient &packet);
std::expected<QString, WriteError> writeText(const PacketToServer &packet);
std::expected<QString, WriteError> writeJson(const PacketToClient &packet);
std::expected<QString, WriteError> writeJson(const PacketToServer &packet);

} // namespace ao2::detail
