#pragma once

#include <QList>
#include <QString>
#include <QStringView>

namespace ao2::detail {

QString unescapeFanta(QStringView text);
void appendEscaped(QString &out, QStringView text);

// True for [+-]digits of any length.
bool isWireInteger(QStringView token);

// Reads [+-]digits that fit an int, the way std::stoi does after the C++ binding's digit check.
bool parseWireInt(QStringView token, int &value);

} // namespace ao2::detail
