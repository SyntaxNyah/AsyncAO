#pragma once

#include <QString>

namespace ao::config {

// Renames a file that cannot be used, so that saving does not write over it. Returns the new name; empty when it could
// not be renamed.
[[nodiscard]] QString keepDamagedFile(const QString &file);

} // namespace ao::config
