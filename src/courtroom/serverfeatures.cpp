// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "courtroom/serverfeatures.h"

namespace ao::courtroom {

ServerFeatures::ServerFeatures(const QStringList &names)
{
    // Servers differ in how they write them.
    m_names.reserve(names.size());
    for (const QString &name : names) {
        m_names.append(name.trimmed().toLower());
    }
}

} // namespace ao::courtroom
