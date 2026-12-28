// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include <QByteArray>
#include <QFuture>
#include <QObject>
#include <QString>

#include <expected>
#include <optional>

namespace ao::media {

// No picture, sound or text of a server comes near this.
inline constexpr qint64 largestFile = qint64{64} * 1024 * 1024;

// Whether a mount has a file, as far as it knows without looking.
enum class Answer {
    No,
    Yes,
    Unknown,
};

struct ReadError
{
    enum class Kind {
        // The file is not there.
        Absent,
        // The file may exist, but it could not be read.
        Failed,
    } kind = Kind::Absent;
    // Empty when the file is not there.
    QString text = {};
    bool operator==(const ReadError &) const = default;
};

using ReadResult = std::expected<QByteArray, ReadError>;

// A place that holds files: a folder, an archive or a server. It is asked for one exact file, such as
// "characters/Phoenix/char.ini", written without %-escapes. It is used on the thread it lives on and never blocks it.
class Mount : public QObject
{
    Q_OBJECT

public:
    using QObject::QObject;

    [[nodiscard]] virtual Answer has(const QString &path) const = 0;
    // The future is cancelled when the mount is deleted.
    [[nodiscard]] virtual QFuture<ReadResult> get(const QString &path) = 0;
};

// A path split into its folder, "" for the top, and the file's name, both in small letters: servers and Windows do not
// tell large and small ones apart.
struct FoldedPath
{
    QString folder;
    QString name;
};

// Nothing for a path that leaves the mount or could name something else than a file in it.
[[nodiscard]] std::optional<FoldedPath> folded(const QString &path);

} // namespace ao::media
