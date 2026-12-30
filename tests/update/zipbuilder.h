// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include <QByteArray>
#include <QList>
#include <QString>

namespace ao::update::stubs {

constexpr quint32 plainFile = 0100644;
constexpr quint32 programFile = 0100755;
constexpr quint32 symbolicLink = 0120777;
constexpr quint32 folderEntry = 040755;

struct ZipEntry
{
    QByteArray name;
    QByteArray data;
    quint32 mode = plainFile;
};

inline quint32 crc32(const QByteArray &data)
{
    constexpr quint32 polynomial = 0xedb88320U;
    constexpr int bits = 8;
    quint32 crc = 0xffffffffU;
    for (const char byte : data) {
        crc ^= static_cast<quint8>(byte);
        for (int bit = 0; bit < bits; ++bit) {
            crc = (crc >> 1) ^ ((crc & 1U) != 0 ? polynomial : 0U);
        }
    }
    return ~crc;
}

inline void append(QByteArray &to, quint32 value, int bytes)
{
    for (int i = 0; i < bytes; ++i) {
        to.append(static_cast<char>((quint64{value} >> (8 * i)) & 0xffU));
    }
}

// A zip file of uncompressed entries, with whatever names the test wants.
inline QByteArray zipOf(const QList<ZipEntry> &entries)
{
    constexpr quint32 utf8Names = 0x0800;
    constexpr quint32 madeOnUnix = 0x0314;
    QByteArray files;
    QByteArray directory;
    for (const ZipEntry &entry : entries) {
        const auto offset = static_cast<quint32>(files.size());
        const auto size = static_cast<quint32>(entry.data.size());
        const auto nameSize = static_cast<quint32>(entry.name.size());
        QByteArray common;
        append(common, 20, 2);
        append(common, utf8Names, 2);
        append(common, 0, 2); // stored
        append(common, 0, 4); // time and date
        append(common, crc32(entry.data), 4);
        append(common, size, 4);
        append(common, size, 4);
        append(common, nameSize, 2);
        append(common, 0, 2); // extra field

        append(files, 0x04034b50, 4);
        files += common + entry.name + entry.data;

        append(directory, 0x02014b50, 4);
        append(directory, madeOnUnix, 2);
        directory += common;
        append(directory, 0, 6); // comment, disk, internal attributes
        append(directory, entry.mode << 16, 4);
        append(directory, offset, 4);
        directory += entry.name;
    }
    const auto count = static_cast<quint32>(entries.size());
    QByteArray end;
    append(end, 0x06054b50, 4);
    append(end, 0, 4);
    append(end, count, 2);
    append(end, count, 2);
    append(end, static_cast<quint32>(directory.size()), 4);
    append(end, static_cast<quint32>(files.size()), 4);
    append(end, 0, 2);
    return files + directory + end;
}

} // namespace ao::update::stubs
