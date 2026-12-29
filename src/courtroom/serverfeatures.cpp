// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "courtroom/serverfeatures.h"

#include <QRegularExpression>

namespace ao::courtroom {

using namespace Qt::StringLiterals;

ServerFeatures::ServerFeatures(const QStringList &names)
{
    // Servers differ in how they write them.
    m_names.reserve(names.size());
    for (const QString &name : names) {
        m_names.append(name.trimmed().toLower());
    }
}

LoginMethod ServerFeatures::loginMethod() const
{
    QStringList methods = m_names.filter(QRegularExpression(u"^auth_"_s));
    // It only says that the server answers a login.
    methods.removeAll(feature::authPacket);
    methods.removeDuplicates();
    if (methods.isEmpty()) {
        return LoginMethod::None;
    }
    if (methods == QStringList(u"auth_password"_s)) {
        return LoginMethod::Password;
    }
    return methods == QStringList(u"auth_basic"_s) ? LoginMethod::Basic : LoginMethod::Unsupported;
}

} // namespace ao::courtroom
