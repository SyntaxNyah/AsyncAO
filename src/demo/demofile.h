// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "demo/demo.h"

#include <QList>
#include <QString>
#include <QStringList>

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

struct Record
{
    // The pause before this record.
    std::chrono::milliseconds pause{0};
    // As they are in the file: one, or a message behind the packets with its group and its style. None where one was
    // deleted, and in the last record when the file ends with a pause.
    QStringList packets;

    bool operator==(const Record &) const = default;
};
// Everything in a file, whether it can be played or not.
using Script = QList<Record>;

[[nodiscard]] Script scriptOf(const QString &text);
[[nodiscard]] QString textOf(const Script &script);
// Reads the disk.
[[nodiscard]] std::expected<Script, QString> readScriptFile(const QString &path);
// The error says why nothing of it can be played.
[[nodiscard]] std::expected<Demo, QString> readDemo(const Script &script);

// What can be written differently in a message, a line of the out-of-character chat or a song.
struct Words
{
    // The one that is chosen, not that of the character.
    QString name;
    // The text with its markup; nothing for a song.
    std::optional<QString> text;

    bool operator==(const Words &) const = default;
};
// Nothing for any other record.
[[nodiscard]] std::optional<Words> wordsOf(const Record &record);
// The record with other words; nothing when a file cannot have them.
[[nodiscard]] std::optional<Record> withWords(const Record &record, const Words &words);

} // namespace ao::demo
