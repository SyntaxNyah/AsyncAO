#pragma once

#include <QByteArray>
#include <QHash>
#include <QString>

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

private:
    // By section and key, in small letters. Of a key that is there twice, the last one counts.
    QHash<std::pair<QString, QString>, QString> m_values;
};

} // namespace ao::courtroom
