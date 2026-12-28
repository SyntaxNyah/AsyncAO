// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "media/mediamanager.h"

#include "media/archivemount.h"
#include "media/diskcache.h"
#include "media/foldermount.h"
#include "media/folderpage.h"
#include "values/webaddress.h"

#include <QDir>
#include <QLoggingCategory>
#include <QNetworkAccessManager>
#include <QTimer>
#include <QtConcurrentRun>

#include <algorithm>
#include <utility>

namespace ao::media {

using namespace Qt::StringLiterals;

namespace {

Q_STATIC_LOGGING_CATEGORY(lcMedia, "ao.media", QtInfoMsg)

// Downloads that run at the same time on one server.
constexpr int mostDownloads = 16;
// Past these the tables start over, which only costs searching again.
constexpr qsizetype mostFound = 16'384;
constexpr qsizetype mostRejected = 1024;
constexpr qsizetype mostHosts = 64;
constexpr std::chrono::minutes rejectedFor{5};

QUrl below(const QUrl &address, const QString &path)
{
    QUrl url = address;
    url.setPath(address.path(QUrl::FullyDecoded) + path, QUrl::DecodedMode);
    return url;
}

// The part of an address after another one, decoded; nothing when it is not below it.
std::optional<QString> pathBelow(const QUrl &address, const QUrl &url)
{
    if (url.scheme() != address.scheme() || url.authority() != address.authority() || url.query() != address.query()
        || url.hasFragment()) {
        return std::nullopt;
    }
    const QString path = url.path(QUrl::FullyDecoded);
    const QString start = address.path(QUrl::FullyDecoded);
    if (!path.startsWith(start) || path.size() == start.size()) {
        return std::nullopt;
    }
    return path.sliced(start.size());
}

QUrl withFormat(const QUrl &name, const QString &format)
{
    QUrl url = name;
    url.setPath(name.path(QUrl::FullyDecoded) + format, QUrl::DecodedMode);
    return url;
}

QString formatOf(const QUrl &url)
{
    const QString name = url.fileName(QUrl::FullyDecoded);
    const qsizetype dot = name.lastIndexOf(u'.');
    return dot < 0 ? QString() : name.sliced(dot);
}

} // namespace

struct MediaManager::Ask
{
    MediaKey key;
    Urgency urgency = Urgency::Later;
    QPromise<MediaResult> promise;
};

struct MediaManager::OwnMount
{
    Source source = Source::Folders;
    // On the disk.
    QString path;
    // A search keeps those it started with, also when the player changes the folders. Its last user can be one of the
    // mount's own answers, so it goes later.
    std::shared_ptr<Mount> mount;
};

struct MediaManager::Host
{
    QUrl address;
    bool hasFormatList = false;
    // One of its own, as the proxy depends on the address.
    std::unique_ptr<QNetworkAccessManager> network;
    std::unique_ptr<WebMount> mount;
    Formats formats;
    // Why it cannot be reached with the player's settings.
    QString error;
    // Downloads wait for the proxy.
    bool isProxyKnown = false;
    // Searches wait for the formats, but not for long.
    bool areFormatsKnown = false;
    int downloads = 0;
    // What waits for a free download.
    QList<std::pair<RequestPointer, Candidate>> now;
    QList<std::pair<RequestPointer, Candidate>> later;
    // Searches that wait for the formats.
    QList<RequestPointer> searches;
    bool isAsking = false;
};

struct MediaManager::Server
{
    // The server's own first, then the mirrors.
    std::vector<std::shared_ptr<Host>> hosts;
};

// One copy that may exist.
struct MediaManager::Candidate
{
    enum class Kind {
        Memory,
        Disk,
        Own,
        Web,
    } kind = Kind::Memory;
    QUrl url;
    // For the player's files, with their mount, and the web.
    QString path;
    std::shared_ptr<Mount> mount;
    std::shared_ptr<Host> host;

    [[nodiscard]] Found found() const { return {.url = url, .isOwn = kind == Kind::Own}; }
};

// One search, for all who asked for the same.
struct MediaManager::Request
{
    MediaKey key;
    Urgency urgency = Urgency::Later;
    std::vector<std::shared_ptr<Ask>> asks;
    // Where it was found last, then the names not looked at yet.
    std::optional<Found> last;
    QList<QUrl> names;
    // The copies of the current name that were not asked for yet.
    QList<Candidate> candidates;
    // One of them did not work, so the file may exist and no later name counts.
    std::optional<QString> failure;
    bool isSearching = false;
    bool goesOn = false;

    [[nodiscard]] RequestName name() const { return {.url = key.name, .group = key.group, .isStream = key.isStream}; }
    [[nodiscard]] bool isWanted() const
    {
        return std::ranges::any_of(asks, [](const auto &ask) { return !ask->promise.isCanceled(); });
    }
};

MediaManager::MediaManager(const MediaOptions &options)
    : m_options(options), m_files(this), m_disk(new DiskCache(options.cacheFolder, m_files, options.diskLimit, this)),
      m_memory(options.memoryLimit)
{
    m_files.setObjectName(u"media files"_s);
    connect(this, &MediaManager::asked, this, &MediaManager::handleAsk, Qt::QueuedConnection);
    connect(this, &MediaManager::rejected, this, &MediaManager::dropFile, Qt::QueuedConnection);
}

MediaManager::~MediaManager()
{
    m_ownMounts.clear();
    m_hosts.clear();
    delete std::exchange(m_disk, nullptr);
    m_files.waitForDone();
}

QFuture<MediaResult> MediaManager::get(const MediaKey &key, Urgency urgency)
{
    const auto ask = std::make_shared<Ask>();
    ask->key = key;
    ask->urgency = urgency;
    ask->promise.start();
    QFuture<MediaResult> future = ask->promise.future();
    Q_EMIT asked(ask, QPrivateSignal());
    return future;
}

QFuture<FolderList> MediaManager::list(const QUrl &folder)
{
    return QtFuture::makeReadyVoidFuture().then(this, [this, folder] { return listHere(folder); }).unwrap();
}

QFuture<FolderList> MediaManager::listHere(const QUrl &folder)
{
    const Server *server = serverOf(folder);
    const auto path = server == nullptr ? std::nullopt : pathBelow(server->hosts.front()->address, folder);
    if (!path || !folded(*path)) {
        return QtFuture::makeReadyValueFuture(FolderList());
    }
    QStringList folders;
    for (const auto &mount : m_ownMounts) {
        if (isUsed(*mount)) {
            folders.append(mount->path + u'/' + *path);
        }
    }
    const std::shared_ptr<Host> host = server->hosts.front();
    const bool isAsked = m_sources.testFlag(Source::Web) && host->isProxyKnown && host->error.isEmpty();
    QFuture<ReadResult> page = isAsked ? host->mount->getFolder(*path)
                                       : QtFuture::makeReadyValueFuture<ReadResult>(std::unexpected(ReadError{}));
    return page.then(&m_files, [folder, folders](const ReadResult &result) {
        FolderList list;
        if (result) {
            list.ofServer = filesInPage(*result, folder);
        }
        for (const QString &playerFolder : folders) {
            // Nothing for a zip pack, which is no folder.
            list.own.append(QDir(playerFolder).entryList(QDir::Files));
        }
        list.own.removeDuplicates();
        return list;
    });
}

void MediaManager::reject(const MediaFile &file)
{
    Q_EMIT rejected(file.url, file.isOwn, QPrivateSignal());
}

void MediaManager::handleAsk(const std::shared_ptr<Ask> &ask)
{
    const RequestName name{.url = ask->key.name, .group = ask->key.group, .isStream = ask->key.isStream};
    if (const RequestPointer running = m_requests.value(name)) {
        running->asks.push_back(ask);
        if (ask->urgency == Urgency::Now && running->urgency == Urgency::Later) {
            running->urgency = Urgency::Now;
            for (const auto &host : std::as_const(m_hosts)) {
                const auto isIt = [&running](const auto &waiting) { return waiting.first == running; };
                if (const auto waiting = std::ranges::find_if(host->later, isIt); waiting != host->later.end()) {
                    host->now.append(*waiting);
                    host->later.erase(waiting);
                }
            }
        }
        return;
    }
    const auto request = std::make_shared<Request>();
    request->key = ask->key;
    request->urgency = ask->urgency;
    request->asks.push_back(ask);
    if (const auto last = m_found.constFind(name); last != m_found.constEnd()) {
        request->last = *last;
    }
    request->names = QList<QUrl>{ask->key.name} + ask->key.otherSpellings;
    m_requests.insert(name, request);
    search(request);
}

void MediaManager::dropFile(const QUrl &url, bool isOwn)
{
    if (m_rejected.size() >= mostRejected) {
        m_rejected.clear();
    }
    m_rejected.insert({.url = url, .isOwn = isOwn}, QDeadlineTimer(rejectedFor));
    if (!isOwn) {
        m_memory.remove(url);
        m_disk->remove(url);
    }
}

bool MediaManager::isRejected(const Found &found) const
{
    const auto rejected = m_rejected.constFind(found);
    return rejected != m_rejected.constEnd() && !rejected->hasExpired();
}

void MediaManager::search(const RequestPointer &request)
{
    // An answer that is already there comes back in here at once, so a loop keeps the stack from growing.
    request->goesOn = true;
    if (request->isSearching) {
        return;
    }
    request->isSearching = true;
    while (std::exchange(request->goesOn, false)) {
        askNext(request);
    }
    request->isSearching = false;
}

// Any copy of a name wins over every copy of the next name, as in AO2-Client (path_functions.cpp, get_real_path).
void MediaManager::askNext(const RequestPointer &request)
{
    while (request->candidates.isEmpty()) {
        if (!request->isWanted()) {
            m_requests.remove(request->name());
            return;
        }
        if (request->failure) {
            end(request, std::unexpected(MediaError{.kind = MediaError::Kind::Failed, .text = *request->failure}));
            return;
        }
        if (const auto last = std::exchange(request->last, std::nullopt)) {
            request->candidates = candidatesOf(*last);
            continue;
        }
        if (request->names.isEmpty()) {
            m_found.remove(request->name());
            end(request, std::unexpected(MediaError{}));
            return;
        }
        if (const Server *server = serverOf(request->names.constFirst());
            server != nullptr && request->key.group != Group::Exact && m_sources.testFlag(Source::Web)) {
            const auto isUnknown = [](const auto &host) { return !host->areFormatsKnown; };
            const auto unknown = std::ranges::find_if(server->hosts, isUnknown);
            if (unknown != server->hosts.end()) {
                (*unknown)->searches.append(request);
                return;
            }
        }
        request->candidates = candidatesOf(request->names.takeFirst(), request->key);
    }
    readFrom(request, request->candidates.takeFirst());
}

bool MediaManager::isUsed(const OwnMount &mount) const
{
    return m_sources.testFlag(mount.source);
}

void MediaManager::addOwnCandidates(const Server &server, const QUrl &url, QList<Candidate> &held,
                                    QList<Candidate> &unknown) const
{
    const auto path = pathBelow(server.hosts.front()->address, url);
    if (!path || isRejected({.url = url, .isOwn = true})) {
        return;
    }
    for (const auto &mount : m_ownMounts) {
        const Answer answer = isUsed(*mount) ? mount->mount->has(*path) : Answer::No;
        if (answer != Answer::No) {
            (answer == Answer::Yes ? held : unknown)
                .append(
                    {.kind = Candidate::Kind::Own, .url = url, .path = *path, .mount = mount->mount, .host = nullptr});
        }
    }
}

void MediaManager::addHostCandidates(const std::shared_ptr<Host> &host, const QUrl &url, QList<Candidate> &held,
                                     QList<Candidate> &unknown) const
{
    if (isRejected({.url = url, .isOwn = false})) {
        return;
    }
    if (m_memory.contains(url)) {
        held.append({.kind = Candidate::Kind::Memory, .url = url, .path = {}, .mount = nullptr, .host = host});
        return;
    }
    const Answer onDisk = m_disk->has(url);
    if (onDisk != Answer::No) {
        (onDisk == Answer::Yes ? held : unknown)
            .append({.kind = Candidate::Kind::Disk, .url = url, .path = {}, .mount = nullptr, .host = host});
    }
}

QList<MediaManager::Candidate> MediaManager::candidatesOf(const QUrl &name, const MediaKey &key)
{
    // First what is known to exist, then what has to be tried, each in the order of the places.
    QList<Candidate> held;
    QList<Candidate> unknown;
    QList<Candidate> onWeb;
    const Server *server = serverOf(name);
    std::vector<std::shared_ptr<Host>> hosts;
    std::optional<QString> path;
    if (server != nullptr) {
        hosts = server->hosts;
        path = pathBelow(hosts.front()->address, name);
    } else if (key.isStream && values::isWebPage(name)) {
        // Some addresses, as those of Discord, only work with their query.
        QUrl address = name.adjusted(QUrl::RemovePath | QUrl::RemoveFragment);
        address.setPath(u"/"_s);
        hosts = {hostOf(address, false)};
        path = pathBelow(address, name);
    }
    if (!path) {
        return {};
    }
    for (const auto &host : hosts) {
        const QStringList formats = host->formats.of(key.group);
        for (const QString &format : formats) {
            const QUrl url = withFormat(below(host->address, *path), format);
            addHostCandidates(host, url, held, unknown);
            if (m_sources.testFlag(Source::Web) && !isRejected({.url = url, .isOwn = false})
                && host->mount->has(*path + format) != Answer::No) {
                onWeb.append(
                    {.kind = Candidate::Kind::Web, .url = url, .path = *path + format, .mount = nullptr, .host = host});
            }
        }
    }
    if (server != nullptr) {
        // The server's list describes its files, not the player's.
        const QStringList formats = everyFormat(key.group);
        for (const QString &format : formats) {
            addOwnCandidates(*server, withFormat(name, format), held, unknown);
        }
    }
    return held + unknown + onWeb;
}

QList<MediaManager::Candidate> MediaManager::candidatesOf(const Found &found)
{
    QList<Candidate> held;
    QList<Candidate> unknown;
    for (const Server &server : m_servers) {
        if (found.isOwn) {
            addOwnCandidates(server, found.url, held, unknown);
            continue;
        }
        for (const auto &host : server.hosts) {
            if (pathBelow(host->address, found.url)) {
                addHostCandidates(host, found.url, held, unknown);
            }
        }
    }
    // On the web it costs a request, for which the whole order counts.
    return held + unknown;
}

void MediaManager::readFrom(const RequestPointer &request, const Candidate &place)
{
    switch (place.kind) {
    case Candidate::Kind::Memory:
        if (const QByteArray *bytes = m_memory.object(place.url)) {
            succeed(request, place, *bytes);
        } else {
            search(request);
        }
        return;
    case Candidate::Kind::Disk:
        m_disk->get(place.url).then(
            this, [this, request, place](const ReadResult &result) { handleResult(request, place, result); });
        return;
    case Candidate::Kind::Own:
        place.mount->get(place.path).then(this, [this, request, place](const ReadResult &result) {
            handleResult(request, place, result);
        });
        return;
    case Candidate::Kind::Web:
        if (request->key.isStream) {
            if (const auto running = m_streams.value(place.url).lock()) {
                end(request, MediaFile{.stream = running, .url = place.url});
                return;
            }
        }
        (request->urgency == Urgency::Now ? place.host->now : place.host->later).append({request, place});
        askWaiting(place.host);
        return;
    }
}

void MediaManager::askWaiting(const std::shared_ptr<Host> &host)
{
    // As in search(), an answer can come back in here at once.
    if (host->isAsking) {
        return;
    }
    host->isAsking = true;
    while (host->isProxyKnown && host->downloads < mostDownloads && !(host->now.isEmpty() && host->later.isEmpty())) {
        const auto [request, place] = host->now.isEmpty() ? host->later.takeFirst() : host->now.takeFirst();
        if (!request->isWanted()) {
            m_requests.remove(request->name());
            continue;
        }
        if (!host->error.isEmpty()) {
            handleResult(request, place,
                         std::unexpected(ReadError{.kind = ReadError::Kind::Failed, .text = host->error}));
            continue;
        }
        ++host->downloads;
        if (request->key.isStream) {
            askForStream(host, request, place);
            continue;
        }
        // Another request can have found out in the meantime; then this costs nothing.
        host->mount->get(place.path).then(this, [this, host, request, place](const ReadResult &result) {
            --host->downloads;
            handleResult(request, place, result);
            askWaiting(host);
        });
    }
    host->isAsking = false;
}

void MediaManager::handleResult(const RequestPointer &request, const Candidate &place, const ReadResult &result)
{
    if (result) {
        succeed(request, place, *result);
        return;
    }
    if (result.error().kind == ReadError::Kind::Failed) {
        request->failure = result.error().text;
    }
    search(request);
}

void MediaManager::askForStream(const std::shared_ptr<Host> &host, const RequestPointer &request,
                                const Candidate &place)
{
    const auto release = [this, host] {
        --host->downloads;
        askWaiting(host);
    };
    host->mount->stream(place.path).then(this, [this, request, place, release](const StreamResult &result) {
        if (!result) {
            handleResult(request, place, std::unexpected(result.error()));
            release();
            return;
        }
        m_streams.insert(place.url, result->file);
        QFuture<ReadResult> whole = result->whole;
        whole.then(this, [this, url = place.url, release](const ReadResult &file) {
            m_streams.remove(url);
            if (file) {
                m_disk->put(url, *file);
            }
            release();
        });
        countFound(request, place);
        end(request, MediaFile{.stream = result->file, .url = place.url});
    });
}

void MediaManager::succeed(const RequestPointer &request, const Candidate &place, const QByteArray &bytes)
{
    if (place.kind == Candidate::Kind::Web) {
        m_disk->put(place.url, bytes);
    }
    if (place.kind == Candidate::Kind::Web || place.kind == Candidate::Kind::Disk) {
        // A file over the limit is not kept.
        m_memory.insert(place.url, new QByteArray(bytes), bytes.size());
    }
    countFound(request, place);
    const bool isOwn = place.kind == Candidate::Kind::Own;
    if (request->key.isStream) {
        end(request, MediaFile{.stream = std::make_shared<GrowingFile>(bytes), .url = place.url, .isOwn = isOwn});
    } else {
        end(request, MediaFile{.bytes = bytes, .url = place.url, .isOwn = isOwn});
    }
}

void MediaManager::countFound(const RequestPointer &request, const Candidate &place)
{
    if (request->key.group != Group::Exact) {
        if (place.host != nullptr && place.kind == Candidate::Kind::Web) {
            place.host->formats.countFound(request->key.group, formatOf(place.url));
        }
        if (m_found.size() >= mostFound) {
            m_found.clear();
        }
        m_found.insert(request->name(), place.found());
    }
}

void MediaManager::end(const RequestPointer &request, const MediaResult &result)
{
    m_requests.remove(request->name());
    for (const auto &ask : request->asks) {
        ask->promise.addResult(result);
        ask->promise.finish();
    }
}

void MediaManager::useServer(const QUrl &assets, const QList<QUrl> &mirrors)
{
    Server server;
    server.hosts.push_back(hostOf(assets, true));
    for (const QUrl &mirror : mirrors) {
        if (mirror != assets) {
            server.hosts.push_back(hostOf(mirror, true));
        }
    }
    std::erase_if(m_servers, [&assets](const Server &other) { return other.hosts.front()->address == assets; });
    // The one joined last comes first, and the oldest go.
    m_servers.insert(m_servers.begin(), std::move(server));
    if (std::cmp_greater(m_servers.size(), mostHosts)) {
        m_servers.pop_back();
    }
}

std::shared_ptr<MediaManager::OwnMount> MediaManager::openMount(Source source, const QString &path)
{
    Mount *mount = nullptr;
    if (path.endsWith(u".zip", Qt::CaseInsensitive)) {
        mount = new ArchiveMount(path, m_files);
    } else {
        mount = new FolderMount(path, m_files);
    }
    return std::make_shared<OwnMount>(source, path,
                                      std::shared_ptr<Mount>(mount, [](Mount *unused) { unused->deleteLater(); }));
}

void MediaManager::setFolders(const QStringList &folders, const QStringList &packages)
{
    const auto before = std::exchange(m_ownMounts, {});
    const auto add = [this, &before](const QStringList &paths, Source source) {
        for (const QString &path : paths) {
            const auto isSame = [&](const auto &mount) { return mount->source == source && mount->path == path; };
            const auto same = std::ranges::find_if(before, isSame);
            m_ownMounts.push_back(same != before.end() ? *same : openMount(source, path));
        }
    };
    add(folders, Source::Folders);
    add(packages, Source::Packages);
}

void MediaManager::setSources(Sources sources)
{
    m_sources = sources;
}

void MediaManager::setDiskLimit(qint64 limit)
{
    m_disk->setLimit(limit);
}

void MediaManager::setProxy(const network::ProxySettings &proxy)
{
    if (proxy == m_proxy) {
        return;
    }
    m_proxy = proxy;
    for (const auto &host : std::as_const(m_hosts)) {
        connectHost(host);
    }
}

const MediaManager::Server *MediaManager::serverOf(const QUrl &url) const
{
    const auto isIn
        = [&url](const Server &server) { return pathBelow(server.hosts.front()->address, url).has_value(); };
    const auto server = std::ranges::find_if(m_servers, isIn);
    return server == m_servers.end() ? nullptr : &*server;
}

std::shared_ptr<MediaManager::Host> MediaManager::hostOf(const QUrl &address, bool hasFormatList)
{
    if (const auto host = m_hosts.value(address)) {
        return host;
    }
    if (m_hosts.size() >= mostHosts) {
        // Those of servers and running downloads stay alive without the table.
        m_hosts.clear();
    }
    const auto host = std::make_shared<Host>();
    host->address = address;
    host->hasFormatList = hasFormatList;
    host->network = std::make_unique<QNetworkAccessManager>();
    host->mount = std::make_unique<WebMount>(address, *host->network, m_options.times);
    m_hosts.insert(address, host);
    connectHost(host);
    if (hasFormatList) {
        // A server that does not answer cannot hold up what is in the player's folders.
        QTimer::singleShot(m_options.listWait, this, [this, weak = std::weak_ptr(host)] {
            if (const auto waiting = weak.lock()) {
                startSearches(*waiting);
            }
        });
    }
    return host;
}

void MediaManager::connectHost(const std::shared_ptr<Host> &host)
{
    host->isProxyKnown = false;
    // The system can run a script to find the proxy, which takes its time.
    QtConcurrent::run(&m_files, network::proxyFor, host->address, m_proxy)
        .then(this, [this, host, settings = m_proxy](const std::expected<QNetworkProxy, QString> &proxy) {
            // The settings changed again; their own answer is on its way.
            if (settings != m_proxy) {
                return;
            }
            host->error = proxy ? QString() : proxy.error();
            if (proxy) {
                host->network->setProxy(*proxy);
            }
            host->isProxyKnown = true;
            if (proxy && host->hasFormatList) {
                readFormatList(host);
            } else {
                startSearches(*host);
            }
            askWaiting(host);
        });
}

void MediaManager::readFormatList(const std::shared_ptr<Host> &host)
{
    host->mount->get(QString(formatListName)).then(this, [this, host](const ReadResult &result) {
        if (result) {
            if (const auto lists = parseFormatLists(*result)) {
                host->formats.setLists(*lists);
            } else {
                qCWarning(lcMedia).noquote() << host->address.toDisplayString() << lists.error();
            }
        }
        startSearches(*host);
    });
}

void MediaManager::startSearches(Host &host)
{
    host.areFormatsKnown = true;
    const QList<RequestPointer> searches = std::exchange(host.searches, {});
    for (const RequestPointer &request : searches) {
        search(request);
    }
}

} // namespace ao::media

#include "moc_mediamanager.cpp"
