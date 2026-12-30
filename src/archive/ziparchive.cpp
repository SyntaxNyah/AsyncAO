// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "archive/ziparchive.h"

#include <QCoreApplication>
#include <QFile>
#include <QStringDecoder>
#include <QtEndian>

#include <concepts>
#include <limits>
#include <optional>
#include <utility>
#include <zlib.h>

namespace ao::archive {

using namespace Qt::StringLiterals;

namespace {

// The records of the format and where their fields are, from PKWARE's APPNOTE.TXT.
namespace local {
constexpr quint32 signature = 0x04034b50;
constexpr qsizetype nameSize = 26;
constexpr qsizetype extraSize = 28;
constexpr qsizetype size = 30;
} // namespace local

namespace central {
constexpr quint32 signature = 0x02014b50;
constexpr qsizetype system = 5;
constexpr qsizetype flags = 8;
constexpr qsizetype method = 10;
constexpr qsizetype checksum = 16;
constexpr qsizetype packedSize = 20;
constexpr qsizetype fileSize = 24;
constexpr qsizetype nameSize = 28;
constexpr qsizetype extraSize = 30;
constexpr qsizetype commentSize = 32;
constexpr qsizetype mode = 40;
constexpr qsizetype offset = 42;
constexpr qsizetype size = 46;
} // namespace central

namespace end {
constexpr quint32 signature = 0x06054b50;
constexpr qsizetype entryCount = 10;
constexpr qsizetype listSize = 12;
constexpr qsizetype listOffset = 16;
constexpr qsizetype commentSize = 20;
constexpr qsizetype size = 22;
} // namespace end

// Zip64: where the numbers of a large archive are.
namespace locator64 {
constexpr quint32 signature = 0x07064b50;
constexpr qsizetype endOffset = 8;
constexpr qsizetype size = 20;
} // namespace locator64

namespace end64 {
constexpr quint32 signature = 0x06064b50;
constexpr qsizetype entryCount = 32;
constexpr qsizetype listSize = 40;
constexpr qsizetype listOffset = 48;
constexpr qsizetype size = 56;
} // namespace end64

constexpr quint16 extra64 = 1;
constexpr quint32 isInExtra = std::numeric_limits<quint32>::max();
constexpr quint16 isEncrypted = 1;
constexpr quint8 systemUnix = 3;
constexpr quint8 systemMac = 19;
constexpr quint16 modeType = 0170000;
constexpr quint16 modeLink = 0120000;
constexpr quint16 modeExecutable = 0111;
constexpr quint16 methodStored = 0;
constexpr quint16 methodDeflated = 8;

constexpr qsizetype longestComment = std::numeric_limits<quint16>::max();
constexpr qint64 largestList = qint64{256} * 1024 * 1024;
constexpr qint64 mostEntries = qint64{1024} * 1024;

QString zipText(const char *text)
{
    return QCoreApplication::translate("Zip", text);
}

QString damaged()
{
    return zipText(QT_TRANSLATE_NOOP("Zip", "The archive is damaged."));
}

template<std::unsigned_integral Number> Number numberAt(QByteArrayView bytes, qsizetype position)
{
    return qFromLittleEndian<Number>(bytes.sliced(position, sizeof(Number)).data());
}

// The bytes at a place in the file, or nothing when they are not all there.
std::optional<QByteArray> bytesAt(QFile &file, qint64 position, qint64 size)
{
    if (position < 0 || size < 0 || position > file.size() || size > file.size() - position || !file.seek(position)) {
        return std::nullopt;
    }
    QByteArray bytes = file.read(size);
    if (bytes.size() != size) {
        return std::nullopt;
    }
    return bytes;
}

// Where the list of files is.
struct List
{
    qint64 position = 0;
    qint64 size = 0;
    qint64 entryCount = 0;
    // What stands before the archive in the same file; the archive's own numbers do not count it.
    qint64 before = 0;
};

// A list that ends where the end record starts. The numbers come from the file.
std::optional<List> listBefore(qint64 endPosition, quint64 size, quint64 offset, quint64 entryCount)
{
    if (std::cmp_greater(size, endPosition) || offset > static_cast<quint64>(endPosition) - size) {
        return std::nullopt;
    }
    const qint64 position = endPosition - static_cast<qint64>(size);
    return List{.position = position,
                .size = static_cast<qint64>(size),
                .entryCount = static_cast<qint64>(qMin(entryCount, static_cast<quint64>(mostEntries) + 1)),
                .before = position - static_cast<qint64>(offset)};
}

std::optional<List> findList64(QFile &file, qint64 endPosition)
{
    const qint64 locatorPosition = endPosition - locator64::size;
    const auto locator = bytesAt(file, locatorPosition, locator64::size);
    if (!locator || numberAt<quint32>(*locator, 0) != locator64::signature) {
        return std::nullopt;
    }
    const auto position = numberAt<quint64>(*locator, locator64::endOffset);
    if (std::cmp_greater(position, locatorPosition)) {
        return std::nullopt;
    }
    const auto record = bytesAt(file, static_cast<qint64>(position), end64::size);
    if (!record || numberAt<quint32>(*record, 0) != end64::signature) {
        return std::nullopt;
    }
    return listBefore(static_cast<qint64>(position), numberAt<quint64>(*record, end64::listSize),
                      numberAt<quint64>(*record, end64::listOffset), numberAt<quint64>(*record, end64::entryCount));
}

std::optional<List> findList(QFile &file)
{
    const qint64 tailSize = qMin(file.size(), qint64{end::size} + longestComment);
    const qint64 tailPosition = file.size() - tailSize;
    const auto tail = bytesAt(file, tailPosition, tailSize);
    if (!tail) {
        return std::nullopt;
    }
    // The end record is the last thing in the file, except for a comment.
    for (qsizetype at = tail->size() - end::size; at >= 0; --at) {
        if (numberAt<quint32>(*tail, at) != end::signature
            || numberAt<quint16>(*tail, at + end::commentSize) != tail->size() - at - end::size) {
            continue;
        }
        const qint64 position = tailPosition + at;
        const auto entryCount = numberAt<quint16>(*tail, at + end::entryCount);
        const auto size = numberAt<quint32>(*tail, at + end::listSize);
        const auto offset = numberAt<quint32>(*tail, at + end::listOffset);
        if (entryCount == std::numeric_limits<quint16>::max() || size == isInExtra || offset == isInExtra) {
            if (auto list = findList64(file, position)) {
                return list;
            }
        }
        return listBefore(position, size, offset, entryCount);
    }
    return std::nullopt;
}

// Fills in the numbers that were too large for their own fields. They follow each other in the extra field.
bool readExtra64(QByteArrayView extra, quint64 &size, quint64 &packedSize, quint64 &offset)
{
    constexpr qsizetype headerSize = 4;
    while (extra.size() >= headerSize) {
        const auto id = numberAt<quint16>(extra, 0);
        const qsizetype fieldSize = numberAt<quint16>(extra, sizeof(quint16));
        extra = extra.sliced(headerSize);
        if (fieldSize > extra.size()) {
            return false;
        }
        QByteArrayView field = extra.first(fieldSize);
        extra = extra.sliced(fieldSize);
        if (id != extra64) {
            continue;
        }
        for (quint64 *number : {&size, &packedSize, &offset}) {
            if (*number != isInExtra) {
                continue;
            }
            if (field.size() < qsizetype{sizeof(quint64)}) {
                return false;
            }
            *number = numberAt<quint64>(field, 0);
            field = field.sliced(sizeof(quint64));
        }
        return true;
    }
    return true;
}

// Old archives hold names in the letters of the computer that made them, which nothing in the archive tells.
QString nameFrom(QByteArrayView bytes)
{
    QStringDecoder utf8(QStringDecoder::Utf8, QStringDecoder::Flag::Stateless);
    QString name = utf8.decode(bytes);
    if (utf8.hasError()) {
        name = QString::fromLatin1(bytes);
    }
    return name.replace(u'\\', u'/');
}

ZipEntry::Method methodFrom(QByteArrayView header)
{
    if ((numberAt<quint16>(header, central::flags) & isEncrypted) != 0) {
        return ZipEntry::Method::Other;
    }
    switch (numberAt<quint16>(header, central::method)) {
    case methodStored:
        return ZipEntry::Method::Stored;
    case methodDeflated:
        return ZipEntry::Method::Deflated;
    default:
        return ZipEntry::Method::Other;
    }
}

// Takes one record off the front of the list. The entry is nothing for a folder.
bool takeEntry(QByteArrayView &list, qint64 before, std::optional<ZipEntry> &entry)
{
    entry.reset();
    if (list.size() < central::size || numberAt<quint32>(list, 0) != central::signature) {
        return false;
    }
    const qsizetype nameSize = numberAt<quint16>(list, central::nameSize);
    const qsizetype extraSize = numberAt<quint16>(list, central::extraSize);
    const qsizetype commentSize = numberAt<quint16>(list, central::commentSize);
    const QByteArrayView header = list.first(central::size);
    list = list.sliced(central::size);
    if (nameSize + extraSize + commentSize > list.size()) {
        return false;
    }
    const QString path = nameFrom(list.first(nameSize));
    const QByteArrayView extra = list.sliced(nameSize, extraSize);
    list = list.sliced(nameSize + extraSize + commentSize);

    quint64 size = numberAt<quint32>(header, central::fileSize);
    quint64 packedSize = numberAt<quint32>(header, central::packedSize);
    quint64 offset = numberAt<quint32>(header, central::offset);
    if (!readExtra64(extra, size, packedSize, offset)) {
        return false;
    }
    if (path.endsWith(u'/')) {
        return true;
    }
    constexpr auto largest = static_cast<quint64>(std::numeric_limits<qint64>::max());
    qint64 position = 0;
    if (path.isEmpty() || size > largest || packedSize > largest || offset > largest
        || qAddOverflow(static_cast<qint64>(offset), before, &position)) {
        return false;
    }
    // Other systems keep something else there.
    const auto system = numberAt<quint8>(header, central::system);
    const quint16 mode
        = system == systemUnix || system == systemMac ? numberAt<quint16>(header, central::mode) : quint16{0};
    entry = ZipEntry{.path = path,
                     .size = static_cast<qint64>(size),
                     .packedSize = static_cast<qint64>(packedSize),
                     .offset = position,
                     .checksum = numberAt<quint32>(header, central::checksum),
                     .method = methodFrom(header),
                     .isLink = (mode & modeType) == modeLink,
                     .isExecutable = (mode & modeExecutable) != 0};
    return true;
}

// zlib takes bytes as unsigned char, and wants them changeable even where it only reads.
Bytef *zlibBytes(QByteArray &bytes)
{
    return reinterpret_cast<Bytef *>(bytes.data()); // NOLINT(cppcoreguidelines-pro-type-reinterpret-cast)
}

// Unpacks into exactly this many bytes, so an archive that lies about a size cannot fill the memory.
std::optional<QByteArray> inflate(QByteArray packed, qsizetype size)
{
    // zlib wants a place to write to even when nothing comes.
    QByteArray result(qMax(size, qsizetype{1}), Qt::Uninitialized);
    z_stream stream{};
    stream.next_in = zlibBytes(packed);
    stream.avail_in = static_cast<uInt>(packed.size());
    stream.next_out = zlibBytes(result);
    stream.avail_out = static_cast<uInt>(result.size());
    // Negative: there is no zlib header around the data.
    if (inflateInit2(&stream, -MAX_WBITS) != Z_OK) {
        return std::nullopt;
    }
    const int status = ::inflate(&stream, Z_FINISH);
    const uLong written = stream.total_out;
    inflateEnd(&stream);
    if (status != Z_STREAM_END || std::cmp_not_equal(written, size)) {
        return std::nullopt;
    }
    result.truncate(size);
    return result;
}

quint32 checksumOf(QByteArray &bytes)
{
    return static_cast<quint32>(crc32(0, zlibBytes(bytes), static_cast<uInt>(bytes.size())));
}

} // namespace

std::expected<ZipArchive, QString> ZipArchive::open(const QString &fileName)
{
    QFile file(fileName);
    if (!file.open(QIODevice::ReadOnly)) {
        return std::unexpected(file.errorString());
    }
    const auto list = findList(file);
    if (!list) {
        return std::unexpected(zipText(QT_TRANSLATE_NOOP("Zip", "This is not a zip archive.")));
    }
    if (list->size > largestList || list->entryCount > mostEntries) {
        return std::unexpected(zipText(QT_TRANSLATE_NOOP("Zip", "The archive holds too many files.")));
    }
    const auto bytes = bytesAt(file, list->position, list->size);
    if (!bytes) {
        return std::unexpected(damaged());
    }
    ZipArchive archive;
    archive.m_fileName = fileName;
    QByteArrayView rest = *bytes;
    std::optional<ZipEntry> entry;
    for (qint64 i = 0; i < list->entryCount; ++i) {
        if (!takeEntry(rest, list->before, entry)) {
            return std::unexpected(damaged());
        }
        if (entry) {
            archive.m_entries.append(*std::move(entry));
        }
    }
    return archive;
}

std::expected<QByteArray, QString> ZipArchive::read(const ZipEntry &entry, qint64 limit) const
{
    // zlib counts in 32 bits.
    constexpr qint64 largestFile = std::numeric_limits<qint32>::max() / 2;
    limit = qMin(limit, largestFile);
    if (entry.size > limit || entry.packedSize > limit) {
        return std::unexpected(zipText(QT_TRANSLATE_NOOP("Zip", "The file in the archive is too large.")));
    }
    if (entry.method == ZipEntry::Method::Other) {
        return std::unexpected(zipText(QT_TRANSLATE_NOOP("Zip", "The file is encrypted or packed in a rare way.")));
    }
    QFile file(m_fileName);
    if (!file.open(QIODevice::ReadOnly)) {
        return std::unexpected(file.errorString());
    }
    const auto header = bytesAt(file, entry.offset, local::size);
    if (!header || numberAt<quint32>(*header, 0) != local::signature) {
        return std::unexpected(damaged());
    }
    // The name and the extra field can differ from those in the list.
    const qint64 start = entry.offset + local::size + numberAt<quint16>(*header, local::nameSize)
        + numberAt<quint16>(*header, local::extraSize);
    auto bytes = bytesAt(file, start, entry.packedSize);
    if (bytes && entry.method == ZipEntry::Method::Deflated) {
        bytes = inflate(*std::move(bytes), entry.size);
    }
    if (!bytes || bytes->size() != entry.size || checksumOf(*bytes) != entry.checksum) {
        return std::unexpected(damaged());
    }
    return *std::move(bytes);
}

} // namespace ao::archive
