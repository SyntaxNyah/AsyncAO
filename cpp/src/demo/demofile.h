#pragma once

#include "demo/demo.h"

#include <QString>

#include <ao2/packets.h>
#include <chrono>
#include <expected>
#include <optional>

// The .demo files of AO2-Client: what a server has sent, one packet after the other, with the times between them.
namespace ao::demo {

inline constexpr QLatin1StringView fileEnding{".demo"};

// The packet as a file has it; nothing for one that does not belong there.
[[nodiscard]] std::optional<QString> recordOf(const ao2::PacketToClient &packet);
// The time between two packets.
[[nodiscard]] QString recordOf(std::chrono::milliseconds pause);

// The error says why nothing of it can be played.
[[nodiscard]] std::expected<Demo, QString> readDemo(const QString &text);
// Reads the disk.
[[nodiscard]] std::expected<Demo, QString> readDemoFile(const QString &path);

} // namespace ao::demo
