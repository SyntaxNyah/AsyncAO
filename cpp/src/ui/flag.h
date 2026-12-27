#pragma once

#include <QString>

namespace ao::ui {

// A value counts as true unless it is empty or "false".
[[nodiscard]] bool isTrue(const QString &value);
// The value that says so.
[[nodiscard]] QString flag(bool isOn);

} // namespace ao::ui
