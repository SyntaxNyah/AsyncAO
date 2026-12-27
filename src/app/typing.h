#pragma once

#include <QKeyEvent>
#include <QString>

namespace ao::app {

// What the key writes, for a list that starts a search when the player just types. Empty for a space at the start, a
// shortcut and every key that writes nothing.
[[nodiscard]] QString typedText(const QKeyEvent &event);

} // namespace ao::app
