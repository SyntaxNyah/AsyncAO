#pragma once

#include <QLatin1StringView>
#include <QString>
#include <QStringView>

namespace ao2::detail {

// What every reader and writer shares: the first problem found, kept as a readable reason.
class Status
{
public:
    [[nodiscard]] bool failed() const { return !m_reason.isEmpty(); }
    [[nodiscard]] const QString &reason() const { return m_reason; }

    void fail(const QString &reason)
    {
        if (!failed())
            m_reason = reason;
    }

    void failField(QLatin1StringView field, const QString &problem);
    void absorb(const Status &other, QLatin1StringView field);

private:
    QString m_reason;
};

QString notANumber(QStringView token);
QString unknownNumber(int number);
QString unknownName(QStringView name);

} // namespace ao2::detail
