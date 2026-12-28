// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "courtroom/inifile.h"

#include <QList>
#include <QStringView>

namespace ao::courtroom {

IniFile::IniFile(const QByteArray &file)
{
    QString text = QString::fromUtf8(file);
    text.replace(u'\r', u'\n');
    QString section;
    const QList<QStringView> lines = QStringView(text).split(u'\n', Qt::SkipEmptyParts);
    for (const QStringView whole : lines) {
        // The rest of a line after a ; is a comment, wherever it stands.
        const qsizetype comment = whole.indexOf(u';');
        const QStringView line = (comment < 0 ? whole : whole.first(comment)).trimmed();
        if (line.startsWith(u'[') && line.endsWith(u']')) {
            section = line.sliced(1).chopped(1).trimmed().toString().toLower();
            continue;
        }
        const qsizetype equals = line.indexOf(u'=');
        if (equals <= 0) {
            continue;
        }
        QStringView value = line.sliced(equals + 1).trimmed();
        if (value.size() > 1 && value.startsWith(u'"') && value.endsWith(u'"')) {
            value = value.sliced(1).chopped(1);
        }
        const QString key = line.first(equals).trimmed().toString();
        const std::pair place{section, key.toLower()};
        if (!m_values.contains(place)) {
            m_keys[section].append(key);
        }
        m_values.insert(place, value.toString());
    }
}

QString IniFile::value(const QString &section, const QString &key) const
{
    return m_values.value({section.toLower(), key.toLower()});
}

} // namespace ao::courtroom
