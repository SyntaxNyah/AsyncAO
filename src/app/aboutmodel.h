#pragma once

#include "ui/theme.h"

namespace ao::app {

// What the About screen shows.
[[nodiscard]] ui::Model aboutModel();
// Whether one of its links leads there.
[[nodiscard]] bool isAboutLink(const QString &address);

} // namespace ao::app
