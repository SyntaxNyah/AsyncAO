#pragma once

#include <QString>

#include <expected>
#include <functional>

namespace ao::ui {

// A value counts as true unless it is empty or "false".
[[nodiscard]] bool isTrue(const QString &value);

// Works out an if= attribute, such as "server.can_flip && !(ic.mode == 'shout' || ic.locked)".
// Nothing at all is true. The error says what cannot be read.
[[nodiscard]] std::expected<bool, QString> evaluate(const QString &condition,
                                                    const std::function<QString(const QString &name)> &valueOf);

} // namespace ao::ui
