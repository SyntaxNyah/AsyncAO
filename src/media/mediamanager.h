// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "media/formats.h"
#include "media/growingfile.h"
#include "media/mount.h"
#include "media/webmount.h"
#include "network/proxy.h"

#include <QCache>
#include <QDeadlineTimer>
#include <QFlags>
#include <QFuture>
#include <QHash>
#include <QList>
#include <QObject>
#include <QPromise>
#include <QStringList>
#include <QThreadPool>
#include <QUrl>

#include <chrono>
#include <expected>
#include <memory>
#include <utility>
#include <vector>

namespace ao::media {
Q_NAMESPACE

class DiskCache;

// Where the manager searches. The order is always this one; a flag only leaves a place out.
enum class Source {
    // The player's folders and zip packs.
    Folders = 1,
    // The packages in the folder next to the program.
    Packages = 2,
    // The server, and after it its mirrors.
    Web = 4,
};
Q_DECLARE_FLAGS(Sources, Source)
Q_FLAG_NS(Sources)
Q_DECLARE_OPERATORS_FOR_FLAGS(Sources)
inline constexpr Sources everySource = Source::Folders | Source::Packages | Source::Web;

enum class Urgency {
    Later,
    // The message on the screen needs it.
    Now,
};

// What to search for: an address below a server's, without a format unless the group is Exact. Only a song can be
// anywhere else on the web. Nothing else is loaded from there, because themes write addresses, too.
struct MediaKey
{
    QUrl name;
    // Other names for the same thing. One is only asked for when all before it are known not to exist.
    QList<QUrl> otherSpellings = {}; // NOLINT(readability-redundant-member-init)
    Group group = Group::Exact;
    // For a song: the answer comes when the download begins, and not when it is complete.
    bool isStream = false;
};

struct MediaFile
{
    // Empty for a stream.
    QByteArray bytes = {};
    // Only for a stream. A download ends when nobody holds this any more.
    std::shared_ptr<GrowingFile> stream = nullptr;
    // The name it was found under, with its format.
    QUrl url;
    // From the player's own files, and not the server's.
    bool isOwn = false;
};

struct MediaError
{
    enum class Kind {
        // No place has the file.
        Missing,
        // A place where it could be does not work.
        Failed,
    } kind = Kind::Missing;
    QString text = {};
};

// The names of the files in one folder, without those in folders inside it.
struct FolderList
{
    // Empty as well for a server that does not tell.
    QStringList ofServer;
    // From the player's own folders. Zip packs are not listed.
    QStringList own;
};

using MediaResult = std::expected<MediaFile, MediaError>;

struct MediaOptions
{
    // Empty to keep no downloads for the next session.
    QString cacheFolder;
    static constexpr qint64 defaultMemory = qint64{64} * 1024 * 1024;
    // For downloaded files that were used last.
    qint64 memoryLimit = defaultMemory;
    // 0 is no limit.
    qint64 diskLimit = 0;
    WebMountTimes times = {};
    // How long searches wait for a new server's list of formats.
    static constexpr std::chrono::seconds defaultListWait{3};
    std::chrono::milliseconds listWait = defaultListWait;
};

// Finds files: in memory, in the disk cache, in the player's folders, in the packages and on the web, in this order.
// Its tables and all downloads are on the thread it lives on, files are read on a thread pool.
class MediaManager : public QObject
{
    Q_OBJECT

public:
    // One call of get(), on its way to the manager's thread.
    struct Ask;

    explicit MediaManager(const MediaOptions &options);
    Q_DISABLE_COPY_MOVE(MediaManager)
    ~MediaManager() override;

    // From every thread. Asks for the same key are answered together. The future is cancelled when the manager goes.
    [[nodiscard]] QFuture<MediaResult> get(const MediaKey &key, Urgency urgency = Urgency::Later);

    // From every thread. An address below a server's, without a slash at the end. Asks the server every time.
    [[nodiscard]] QFuture<FolderList> list(const QUrl &folder);

    // From every thread: this file cannot be used, for example because it is no picture. The next get() of its key goes
    // on to the next place.
    void reject(const MediaFile &file);

public Q_SLOTS:
    // The address ends in a slash, and so do those of the mirrors.
    void useServer(const QUrl &assets, const QList<QUrl> &mirrors);
    // Folders and zip packs, the first one first.
    void setFolders(const QStringList &folders, const QStringList &packages);
    void setSources(ao::media::Sources sources);
    void setProxy(const ao::network::ProxySettings &proxy);
    void setDiskLimit(qint64 limit);

Q_SIGNALS:
    // For the slots below.
    void asked(const std::shared_ptr<ao::media::MediaManager::Ask> &ask, QPrivateSignal);
    void rejected(const QUrl &url, bool isOwn, QPrivateSignal);

private:
    struct Host;
    struct OwnMount;
    struct Candidate;
    struct Request;
    struct Server;
    using RequestPointer = std::shared_ptr<Request>;

    struct Found
    {
        QUrl url;
        bool isOwn = false;
        bool operator==(const Found &) const = default;
        friend size_t qHash(const Found &found, size_t seed = 0) { return qHashMulti(seed, found.url, found.isOwn); }
    };
    struct RequestName
    {
        QUrl url;
        Group group = Group::Exact;
        bool isStream = false;
        bool operator==(const RequestName &) const = default;
        friend size_t qHash(const RequestName &name, size_t seed = 0)
        {
            return qHashMulti(seed, name.url, name.group, name.isStream);
        }
    };

    void handleAsk(const std::shared_ptr<Ask> &ask);
    [[nodiscard]] QFuture<FolderList> listHere(const QUrl &folder);
    void dropFile(const QUrl &url, bool isOwn);

    void search(const RequestPointer &request);
    void askNext(const RequestPointer &request);
    [[nodiscard]] QList<Candidate> candidatesOf(const QUrl &name, const MediaKey &key);
    [[nodiscard]] QList<Candidate> candidatesOf(const Found &found);
    void addOwnCandidates(const Server &server, const QUrl &url, QList<Candidate> &held,
                          QList<Candidate> &unknown) const;
    void addHostCandidates(const std::shared_ptr<Host> &host, const QUrl &url, QList<Candidate> &held,
                           QList<Candidate> &unknown) const;
    [[nodiscard]] std::shared_ptr<OwnMount> openMount(Source source, const QString &path);
    [[nodiscard]] bool isUsed(const OwnMount &mount) const;
    [[nodiscard]] bool isRejected(const Found &found) const;

    void readFrom(const RequestPointer &request, const Candidate &place);
    void handleResult(const RequestPointer &request, const Candidate &place, const ReadResult &result);
    void askForStream(const std::shared_ptr<Host> &host, const RequestPointer &request, const Candidate &place);
    void countFound(const RequestPointer &request, const Candidate &place);
    void succeed(const RequestPointer &request, const Candidate &place, const QByteArray &bytes);
    void end(const RequestPointer &request, const MediaResult &result);
    void askWaiting(const std::shared_ptr<Host> &host);

    // The host of an address, new when it was not used before.
    std::shared_ptr<Host> hostOf(const QUrl &address, bool hasFormatList);
    void connectHost(const std::shared_ptr<Host> &host);
    void readFormatList(const std::shared_ptr<Host> &host);
    void startSearches(Host &host);
    [[nodiscard]] const Server *serverOf(const QUrl &url) const;

    MediaOptions m_options;
    QThreadPool m_files;
    DiskCache *m_disk;
    QCache<QUrl, QByteArray> m_memory;
    std::vector<std::shared_ptr<OwnMount>> m_ownMounts;
    Sources m_sources = everySource;
    network::ProxySettings m_proxy;
    QHash<QUrl, std::shared_ptr<Host>> m_hosts;
    std::vector<Server> m_servers;
    QHash<RequestName, RequestPointer> m_requests;
    // Songs that are being downloaded.
    QHash<QUrl, std::weak_ptr<GrowingFile>> m_streams;
    // Where each name was found last, which is where to look first the next time.
    QHash<RequestName, Found> m_found;
    // Files that nobody could use, and for how long they are passed over.
    QHash<Found, QDeadlineTimer> m_rejected;
};

} // namespace ao::media
