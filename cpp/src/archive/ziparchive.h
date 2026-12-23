#pragma once

#include <QByteArray>
#include <QList>
#include <QString>

#include <expected>

namespace ao::archive {

// One file in an archive, as the archive describes it.
struct ZipEntry
{
    // With / between the folders. It can hold anything, .. as well.
    QString path;
    qint64 size = 0;
    qint64 packedSize = 0;
    // Where the file's own header starts.
    qint64 offset = 0;
    quint32 checksum = 0;
    bool isPacked = false;
};

// A .zip file. It stays as it was read, so every thread can use the same one.
class ZipArchive
{
public:
    // Reads the list of files. Folders, encrypted files and files packed in a rare way are left out.
    [[nodiscard]] static std::expected<ZipArchive, QString> open(const QString &fileName);

    [[nodiscard]] const QList<ZipEntry> &entries() const { return m_entries; }

    // Unpacks one of the entries, or says why it cannot; a file larger than the limit is refused.
    [[nodiscard]] std::expected<QByteArray, QString> read(const ZipEntry &entry, qint64 limit) const;

private:
    QString m_fileName;
    QList<ZipEntry> m_entries;
};

} // namespace ao::archive
