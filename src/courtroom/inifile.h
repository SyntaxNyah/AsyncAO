// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include <QByteArray>
#include <QHash>
#include <QString>
#include <QStringList>

#include <utility>

namespace ao::courtroom {

// The INI files of characters, backgrounds and themes, read as AO2-Client's QSettings reads them. Sections and keys are
// found in capital and small letters alike.
class IniFile
{
public:
    IniFile() = default;
    explicit IniFile(const QByteArray &file);

    // Empty when it is not there. The first keys of a file belong to the section without a name.
    [[nodiscard]] QString value(const QString &section, const QString &key) const;
    // In small letters and no order.
    [[nodiscard]] QStringList sections() const { return m_keys.keys(); }
    // Those of a section as they are written, each once, in the order of the file.
    [[nodiscard]] QStringList keys(const QString &section) const { return m_keys.value(section.toLower()); }

private:
    // By section and key, in small letters. Of a key that is there twice, the last one counts.
    QHash<std::pair<QString, QString>, QString> m_values;
    QHash<QString, QStringList> m_keys;
};

} // namespace ao::courtroom
