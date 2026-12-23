#pragma once

#include <QString>
#include <QUrl>

namespace ao::courtroom {

// Where a server's files are. Folders and files have small letters there, as webAO expects them.
class AssetAddresses
{
public:
    AssetAddresses() = default;
    // As the server sends it, with or without the slash at the end. Anything but a web address counts as none.
    explicit AssetAddresses(const QString &address);

    [[nodiscard]] bool isEmpty() const { return m_base.isEmpty(); }
    // Ends in a slash.
    [[nodiscard]] const QUrl &base() const { return m_base; }

    // Without the format.
    [[nodiscard]] QUrl characterIcon(const QString &character) const;
    // Characters the server lets players wear without taking them.
    [[nodiscard]] QUrl iniswapList() const { return file(QStringLiteral("iniswaps.ini")); }

private:
    // Names of others are in it, so it never leads out of the server's folder.
    [[nodiscard]] QUrl file(const QString &path) const;

    QUrl m_base;
};

} // namespace ao::courtroom
