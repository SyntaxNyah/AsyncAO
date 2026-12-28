// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include <QByteArray>
#include <QList>
#include <QtEndian>

#include <limits>

namespace ao::archive::stubs {

enum class Numbers { Normal, Large };

struct File
{
    QByteArray name;
    QByteArray bytes;
    quint16 method = 8;
    quint16 flags = 0;
};

template<typename Number> QByteArray number(Number value)
{
    QByteArray bytes(sizeof(Number), '\0');
    qToLittleEndian(value, bytes.data());
    return bytes;
}

inline quint32 checksumOf(const QByteArray &bytes)
{
    constexpr quint32 polynomial = 0xEDB88320U;
    quint32 checksum = ~0U;
    for (const char byte : bytes) {
        checksum ^= static_cast<quint8>(byte);
        for (int bit = 0; bit < 8; ++bit) {
            checksum = (checksum & 1U) != 0 ? polynomial ^ (checksum >> 1U) : checksum >> 1U;
        }
    }
    return ~checksum;
}

// qCompress() puts a length and a zlib header before the data and a checksum after it.
inline QByteArray deflated(const QByteArray &bytes)
{
    if (bytes.isEmpty()) {
        return QByteArray::fromHex("0300");
    }
    constexpr qsizetype before = 6;
    constexpr qsizetype after = 4;
    return qCompress(bytes).sliced(before).chopped(after);
}

// An archive as other programs write it. With large numbers, all of them stand in the zip64 records.
inline QByteArray zip(const QList<File> &files, Numbers numbers = Numbers::Normal, const QByteArray &comment = {})
{
    constexpr quint16 version = 45;
    const bool isLarge = numbers == Numbers::Large;
    QByteArray body;
    QByteArray list;
    for (const File &file : files) {
        const QByteArray packed = file.method == 8 ? deflated(file.bytes) : file.bytes;
        const auto offset = static_cast<quint32>(body.size());
        const QByteArray common = number(version) + number(file.flags) + number(file.method) + number(quint32{0})
            + number(checksumOf(file.bytes));
        body += "PK\3\4" + common + number(static_cast<quint32>(packed.size()))
            + number(static_cast<quint32>(file.bytes.size())) + number(static_cast<quint16>(file.name.size()))
            + number(quint16{0}) + file.name + packed;
        const quint32 large = std::numeric_limits<quint32>::max();
        const QByteArray extra = isLarge
            ? number(quint16{1}) + number(quint16{24}) + number(static_cast<quint64>(file.bytes.size()))
                + number(static_cast<quint64>(packed.size())) + number(quint64{offset})
            : QByteArray();
        list += "PK\1\2" + number(version) + common + number(isLarge ? large : static_cast<quint32>(packed.size()))
            + number(isLarge ? large : static_cast<quint32>(file.bytes.size()))
            + number(static_cast<quint16>(file.name.size())) + number(static_cast<quint16>(extra.size()))
            + number(quint16{0}) + number(quint32{0}) + number(quint32{0}) + number(isLarge ? large : offset)
            + file.name + extra;
    }
    const auto count = static_cast<quint16>(files.size());
    QByteArray end;
    if (isLarge) {
        end = "PK\6\6" + number(quint64{44}) + number(version) + number(version) + number(quint64{0})
            + number(quint64{count}) + number(quint64{count}) + number(static_cast<quint64>(list.size()))
            + number(static_cast<quint64>(body.size())) + "PK\6\7" + number(quint32{0})
            + number(static_cast<quint64>(body.size() + list.size())) + number(quint32{1});
    }
    const quint16 shownCount = isLarge ? std::numeric_limits<quint16>::max() : count;
    const quint32 shownSize = isLarge ? std::numeric_limits<quint32>::max() : static_cast<quint32>(list.size());
    const quint32 shownOffset = isLarge ? std::numeric_limits<quint32>::max() : static_cast<quint32>(body.size());
    return body + list + end + "PK\5\6" + number(quint32{0}) + number(shownCount) + number(shownCount)
        + number(shownSize) + number(shownOffset) + number(static_cast<quint16>(comment.size())) + comment;
}

} // namespace ao::archive::stubs
