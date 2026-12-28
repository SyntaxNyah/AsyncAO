// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "media/growingfile.h"
#include "media/mount.h"

#include <QDeadlineTimer>
#include <QHash>
#include <QUrl>

#include <chrono>
#include <memory>

class QNetworkAccessManager;
class QNetworkReply;

namespace ao::media {

struct WebMountTimes
{
    static constexpr std::chrono::minutes defaultMissing{1};
    static constexpr std::chrono::seconds defaultQuiet{15};
    static constexpr std::chrono::milliseconds defaultRetry{300};
    static constexpr std::chrono::milliseconds defaultFirstPause{500};
    static constexpr std::chrono::seconds defaultLongestPause{30};

    // How long a file stays missing before the server is asked again, so that one its owner adds turns up.
    std::chrono::milliseconds missing = defaultMissing;
    // A download that goes quiet for this long has failed.
    std::chrono::milliseconds quiet = defaultQuiet;
    // A failed download is tried once more after this.
    std::chrono::milliseconds retry = defaultRetry;
    // A server that keeps failing is left alone for this long, and for twice as long each time, up to the most.
    std::chrono::milliseconds firstPause = defaultFirstPause;
    std::chrono::milliseconds longestPause = defaultLongestPause;
};

// A file that can be used while it is downloaded.
struct Stream
{
    // The download ends when nobody holds this any more.
    std::shared_ptr<GrowingFile> file;
    // Has all of it at the end.
    QFuture<ReadResult> whole;
};
using StreamResult = std::expected<Stream, ReadError>;

// The files of a server, below one address.
class WebMount : public Mount
{
    Q_OBJECT

public:
    // The address ends in a slash. The network outlives the mount.
    WebMount(QUrl address, QNetworkAccessManager &network, const WebMountTimes &times = {}, QObject *parent = nullptr);

    [[nodiscard]] Answer has(const QString &path) const override;
    // Cancelling the future ends the download.
    [[nodiscard]] QFuture<ReadResult> get(const QString &path) override;
    // The page that many servers show for a folder.
    [[nodiscard]] QFuture<ReadResult> getFolder(const QString &folder);
    // Answers as soon as the server sends the file. A download that breaks off goes on where it was.
    [[nodiscard]] QFuture<StreamResult> stream(const QString &path);

private:
    struct Download;

    [[nodiscard]] std::optional<ReadError> refusal(const QString &path) const;
    [[nodiscard]] QFuture<ReadResult> download(const QString &path);
    void start(const std::shared_ptr<Download> &download);
    static void receive(const std::shared_ptr<Download> &download, QNetworkReply &reply);
    void retry(const std::shared_ptr<Download> &download);
    void finish(const std::shared_ptr<Download> &download, QNetworkReply &reply);
    void countFailure();

    QUrl m_address;
    QNetworkAccessManager &m_network;
    WebMountTimes m_times;
    // Files that the server does not have, and until when that counts.
    QHash<QString, QDeadlineTimer> m_missing;
    QDeadlineTimer m_pause;
    int m_failures = 0;
};

} // namespace ao::media
