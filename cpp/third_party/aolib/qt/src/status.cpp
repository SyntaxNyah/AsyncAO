#include "status.h"

namespace ao2::detail {

void Status::failField(QLatin1StringView field, const QString &problem)
{
    fail(QString(field) + QLatin1StringView(": ") + problem);
}

void Status::absorb(const Status &other, QLatin1StringView field)
{
    if (other.failed())
        failField(field, other.reason());
}

QString notANumber(QStringView token)
{
    return QLatin1StringView("not a number: '") + token + QLatin1Char('\'');
}

QString unknownNumber(int number)
{
    return QLatin1StringView("unknown value ") + QString::number(number);
}

QString unknownName(QStringView name)
{
    return QLatin1StringView("unknown value '") + name + QLatin1Char('\'');
}

} // namespace ao2::detail
