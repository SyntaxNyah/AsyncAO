#pragma once

#include <QString>
#include <QStringList>

#include <expected>
#include <functional>

namespace ao::ui {

// A value counts as true unless it is empty or "false".
[[nodiscard]] bool isTrue(const QString &value);
// The value that says so.
[[nodiscard]] QString flag(bool isOn);

// An if= attribute, such as "server.can_flip && !(ic.mode == 'shout' || ic.locked)". Nothing at all is true.
class Condition
{
public:
    // The error says what cannot be read.
    [[nodiscard]] static std::expected<Condition, QString> read(const QString &text);

    [[nodiscard]] bool holds(const std::function<QString(const QString &name)> &valueOf) const;

private:
    QStringList m_pieces;
};

} // namespace ao::ui
