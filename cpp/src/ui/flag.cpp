#include "ui/flag.h"

namespace ao::ui {

using namespace Qt::StringLiterals;

bool isTrue(const QString &value)
{
    return !value.isEmpty() && value != u"false";
}

QString flag(bool isOn)
{
    return isOn ? u"true"_s : QString();
}

} // namespace ao::ui
