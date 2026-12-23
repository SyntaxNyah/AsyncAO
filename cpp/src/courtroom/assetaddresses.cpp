#include "courtroom/assetaddresses.h"

#include <QStringList>

namespace ao::courtroom {

using namespace Qt::StringLiterals;

AssetAddresses::AssetAddresses(const QString &address)
{
    QUrl url(address.trimmed());
    if ((url.scheme() != u"http" && url.scheme() != u"https") || url.host().isEmpty()) {
        return;
    }
    url.setQuery(QString());
    url.setFragment(QString());
    QString path = url.path(QUrl::FullyDecoded);
    while (path.endsWith(u'/')) {
        path.chop(1);
    }
    url.setPath(path + u'/', QUrl::DecodedMode);
    m_base = url;
}

QUrl AssetAddresses::file(const QString &path) const
{
    if (m_base.isEmpty()) {
        return {};
    }
    QStringList parts;
    QString slashes = path;
    slashes.replace(u'\\', u'/');
    const QStringList given = slashes.split(u'/', Qt::SkipEmptyParts);
    for (const QString &part : given) {
        if (part == u"..") {
            if (!parts.isEmpty()) {
                parts.removeLast();
            }
        } else if (part != u".") {
            parts.append(part.toLower());
        }
    }
    QUrl url = m_base;
    url.setPath(m_base.path(QUrl::FullyDecoded) + parts.join(u'/'), QUrl::DecodedMode);
    return url;
}

QUrl AssetAddresses::characterIcon(const QString &character) const
{
    return file(u"characters/%1/char_icon"_s.arg(character));
}

} // namespace ao::courtroom
