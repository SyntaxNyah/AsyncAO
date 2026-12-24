#pragma once

#include "app/room.h"

#include <QList>
#include <QString>

namespace ao::app {

// What servers only name in their commands because the client has it: "person", "character" and "song".
[[nodiscard]] QList<courtroom::CommandValue> knownValues(const Room &room, const QString &list);

} // namespace ao::app
