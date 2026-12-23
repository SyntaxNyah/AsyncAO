#pragma once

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

private:
    struct Download;

    void start(const std::shared_ptr<Download> &download);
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
