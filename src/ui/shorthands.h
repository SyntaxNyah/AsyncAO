#pragma once

#include "ui/style.h"

#include <QString>

namespace ao::ui {

// Adds what a property stands for: its longhands for a shorthand, and the common name for one with several names.
void addDeclaration(Declarations &declarations, const QString &written, const QString &value);

} // namespace ao::ui
