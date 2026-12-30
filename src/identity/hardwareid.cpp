// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "identity/hardwareid.h"

#include <QCryptographicHash>
#include <QDir>
#include <QSettings>
#include <QSysInfo>

namespace ao::identity {

using namespace Qt::StringLiterals;

namespace {

constexpr QByteArrayView salt("AsyncAO-HDID-v2\0", 16);
constexpr QByteArrayView separator("\x1f");

QByteArray hashOf(const QByteArray &data)
{
    QCryptographicHash hash(QCryptographicHash::Sha256);
    hash.addData(salt);
    hash.addData(data);
    return hash.result().toHex();
}

// The number of the Windows account: the profile that has our home folder. Empty on other systems.
QString accountId()
{
    const QSettings profiles(u"HKEY_LOCAL_MACHINE\\SOFTWARE\\Microsoft\\Windows NT\\CurrentVersion\\ProfileList"_s,
                             QSettings::NativeFormat);
    const QStringList ids = profiles.childGroups();
    for (const QString &id : ids) {
        const QString folder = profiles.value(id + u"/ProfileImagePath"_s).toString();
        if (!folder.isEmpty() && QDir(QDir::fromNativeSeparators(folder)) == QDir::home()) {
            return id;
        }
    }
    return {};
}

QStringList propertiesOfThisMachine()
{
    const QString machineId = QString::fromUtf8(QSysInfo::machineUniqueId()).trimmed();
    const QString system = QSysInfo::kernelType();
    QStringList properties;
    if (system == u"winnt") {
        if (const QString account = accountId(); !account.isEmpty()) {
            properties.append(u"sid="_s + account);
        }
    }
    if (!machineId.isEmpty()) {
        const QString name = system == u"winnt" ? u"machineguid="_s
            : system == u"darwin"               ? u"platformuuid="_s
                                                : u"machineid="_s;
        properties.append(name + machineId);
    }
    if (properties.isEmpty()) {
        const QString host = QSysInfo::machineHostName().trimmed();
        properties.append(host.isEmpty() ? u"fallback=asyncao"_s : u"host="_s + host);
    }
    return properties;
}

} // namespace

QString hardwareIdFor(const QUrl &server, const QStringList &machine)
{
    // The same server counts as one, encrypted or not.
    constexpr QStringView start = u"//";
    QString address = server.toString(QUrl::RemoveScheme).toLower();
    address.remove(0, address.startsWith(start) ? start.size() : 0);
    address.chop(address.endsWith(u'/') ? 1 : 0);
    const QByteArray device = hashOf(machine.join(QString::fromLatin1(separator)).toUtf8());
    return u"asyncao-"_s
        + QString::fromLatin1(hashOf("server:" + address.toUtf8() + separator.toByteArray() + "hdid:" + device));
}

QString hardwareIdFor(const QUrl &server)
{
    static const QStringList machine = propertiesOfThisMachine();
    return hardwareIdFor(server, machine);
}

} // namespace ao::identity
