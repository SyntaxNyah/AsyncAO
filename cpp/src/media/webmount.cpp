#include "media/webmount.h"

#include <QCoreApplication>
#include <QFutureWatcher>
#include <QHttp1Configuration>
#include <QNetworkAccessManager>
#include <QNetworkReply>
#include <QNetworkRequest>
#include <QPointer>
#include <QPromise>
#include <QTimer>

#include <algorithm>
#include <utility>

namespace ao::media {

using namespace Qt::StringLiterals;

namespace {

constexpr int maximumRedirects = 5;
// Over HTTP/2 all files come over one connection.
constexpr qsizetype connectionsPerServer = 16;
constexpr int attempts = 2;
constexpr int httpOk = 200;
constexpr int httpPartialContent = 206;
constexpr int httpNotFound = 404;
constexpr int httpGone = 410;
constexpr int firstServerError = 500;
// Past this the table starts over, which only costs asking again.
constexpr qsizetype mostMissing = 65'536;

ReadError failure(const QString &text)
{
    return {.kind = ReadError::Kind::Failed, .text = text};
}

} // namespace

struct WebMount::Download
{
    Download() = default;
    Q_DISABLE_COPY_MOVE(Download)
    ~Download()
    {
        // The mount went away in the middle of it.
        if (const auto file = opening ? opening->file.lock() : nullptr) {
            file->abort();
        }
    }

    QString path;
    QPromise<ReadResult> promise;
    QPointer<QNetworkReply> reply;
    int attempt = 0;
    // Why we ended it ourselves.
    QString refusal;

    // Only for a stream. It is kept by those who use it.
    struct Opening
    {
        // Until the file comes. It would hold the file otherwise.
        std::optional<QPromise<StreamResult>> promise;
        std::weak_ptr<GrowingFile> file;
        qint64 received = 0;
        // What this reply sends again.
        qint64 repeated = 0;
    };
    std::optional<Opening> opening;

    [[nodiscard]] bool isOpen() const { return opening && !opening->promise; }
    // Nobody waits for it any more.
    [[nodiscard]] bool isUnwanted() const
    {
        if (!opening) {
            return promise.isCanceled();
        }
        return opening->promise ? opening->promise->isCanceled() : opening->file.expired();
    }

    void end(const ReadResult &result)
    {
        if (opening && opening->promise) {
            opening->promise->addResult(std::unexpected(result.error_or(ReadError{})));
            opening->promise->finish();
        } else if (opening) {
            if (const auto file = opening->file.lock()) {
                if (result) {
                    file->finish();
                } else {
                    file->abort();
                }
            }
        }
        promise.addResult(result);
        promise.finish();
    }
};

WebMount::WebMount(QUrl address, QNetworkAccessManager &network, const WebMountTimes &times, QObject *parent)
    : Mount(parent), m_address(std::move(address)), m_network(network), m_times(times)
{
}

Answer WebMount::has(const QString &path) const
{
    if (!folded(path)) {
        return Answer::No;
    }
    const auto missing = m_missing.constFind(path);
    return missing != m_missing.constEnd() && !missing->hasExpired() ? Answer::No : Answer::Unknown;
}

std::optional<ReadError> WebMount::refusal(const QString &path) const
{
    if (has(path) == Answer::No) {
        return ReadError{};
    }
    if (m_failures > 0 && !m_pause.hasExpired()) {
        return failure(tr("The server does not answer."));
    }
    return std::nullopt;
}

QFuture<StreamResult> WebMount::stream(const QString &path)
{
    if (const auto refused = refusal(path)) {
        return QtFuture::makeReadyValueFuture<StreamResult>(std::unexpected(*refused));
    }
    const auto download = std::make_shared<Download>();
    download->path = path;
    download->promise.start();
    QPromise<StreamResult> opened;
    opened.start();
    const QFuture<StreamResult> future = opened.future();
    download->opening.emplace(std::move(opened));
    start(download);
    return future;
}

void WebMount::receive(const std::shared_ptr<Download> &download, QNetworkReply &reply)
{
    if (!download->opening || download->isUnwanted()) {
        reply.abort();
        return;
    }
    const int status = reply.attribute(QNetworkRequest::HttpStatusCodeAttribute).toInt();
    if (status != httpOk && status != httpPartialContent) {
        return;
    }
    Download::Opening &opening = *download->opening;
    QByteArray bytes = reply.readAll();
    if (opening.promise) {
        if (bytes.isEmpty()) {
            return;
        }
        bool hasSize = false;
        const qint64 size = reply.header(QNetworkRequest::ContentLengthHeader).toLongLong(&hasSize);
        const auto file = std::make_shared<GrowingFile>(hasSize ? size : GrowingFile::unknownSize);
        opening.file = file;
        opening.promise->addResult(Stream{.file = file, .whole = download->promise.future()});
        opening.promise->finish();
        opening.promise.reset();
    }
    // A server that cannot go on in the middle sends the file from its beginning.
    const qint64 known = std::min<qint64>(opening.repeated, bytes.size());
    opening.repeated -= known;
    bytes.remove(0, known);
    if (const auto file = opening.file.lock(); file && !bytes.isEmpty()) {
        opening.received += bytes.size();
        // It works again, so the next break is a new one.
        download->attempt = 1;
        file->append(bytes);
    }
}

QFuture<ReadResult> WebMount::get(const QString &path)
{
    if (const auto refused = refusal(path)) {
        return QtFuture::makeReadyValueFuture<ReadResult>(std::unexpected(*refused));
    }
    return download(path);
}

QFuture<ReadResult> WebMount::getFolder(const QString &folder)
{
    if (const auto refused = refusal(folder)) {
        return QtFuture::makeReadyValueFuture<ReadResult>(std::unexpected(*refused));
    }
    return download(folder + u'/');
}

QFuture<ReadResult> WebMount::download(const QString &path)
{
    const auto download = std::make_shared<Download>();
    download->path = path;
    download->promise.start();
    const QFuture<ReadResult> future = download->promise.future();
    auto *watcher = new QFutureWatcher<ReadResult>(this);
    connect(watcher, &QFutureWatcherBase::canceled, this, [weak = std::weak_ptr(download)] {
        if (const auto cancelled = weak.lock(); cancelled && cancelled->reply != nullptr) {
            cancelled->reply->abort();
        }
    });
    connect(watcher, &QFutureWatcherBase::finished, watcher, &QObject::deleteLater);
    watcher->setFuture(future);
    start(download);
    return future;
}

void WebMount::start(const std::shared_ptr<Download> &download)
{
    ++download->attempt;
    QUrl url = m_address;
    // As decoded text, so that a "?", "#" or "%" in a name stays part of the name.
    url.setPath(m_address.path(QUrl::FullyDecoded) + download->path, QUrl::DecodedMode);
    QNetworkRequest request(url);
    request.setHeader(QNetworkRequest::UserAgentHeader,
                      QString(QCoreApplication::applicationName() + u'/' + QCoreApplication::applicationVersion()));
    request.setTransferTimeout(m_times.quiet);
    request.setAttribute(QNetworkRequest::RedirectPolicyAttribute, QNetworkRequest::NoLessSafeRedirectPolicy);
    request.setMaximumRedirectsAllowed(maximumRedirects);
    QHttp1Configuration http1;
    http1.setNumberOfConnectionsPerHost(connectionsPerServer);
    request.setHttp1Configuration(http1);

    if (download->opening) {
        // The size has to be that of the file.
        request.setRawHeader("Accept-Encoding"_ba, "identity"_ba);
        if (download->opening->received > 0) {
            request.setRawHeader("Range"_ba, "bytes="_ba + QByteArray::number(download->opening->received) + '-');
        }
    }

    QNetworkReply *reply = m_network.get(request);
    // Deleting it ends the download, so nothing goes on without the mount.
    reply->setParent(this);
    download->reply = reply;
    connect(reply, &QNetworkReply::downloadProgress, this, [reply, download](qint64 received, qint64 total) {
        if (qMax(received, total) > largestFile && download->refusal.isEmpty()) {
            download->refusal = tr("The file is too large.");
            reply->abort();
        }
    });
    if (download->opening) {
        connect(reply, &QNetworkReply::metaDataChanged, this, [reply, download] {
            const int status = reply->attribute(QNetworkRequest::HttpStatusCodeAttribute).toInt();
            download->opening->repeated = status == httpPartialContent ? 0 : download->opening->received;
        });
        connect(reply, &QNetworkReply::readyRead, this, [this, reply, download] { receive(download, *reply); });
    }
    connect(reply, &QNetworkReply::finished, this, [this, reply, download] {
        reply->deleteLater();
        finish(download, *reply);
    });
}

void WebMount::finish(const std::shared_ptr<Download> &download, QNetworkReply &reply)
{
    if (download->isUnwanted()) {
        download->end(std::unexpected(failure(QString())));
        return;
    }
    if (!download->refusal.isEmpty()) {
        download->end(std::unexpected(failure(download->refusal)));
        return;
    }
    const int status = reply.attribute(QNetworkRequest::HttpStatusCodeAttribute).toInt();
    const bool isRest = download->isOpen() && status == httpPartialContent;
    const bool isWhole = reply.error() == QNetworkReply::NoError && (status == httpOk || isRest);
    QByteArray bytes;
    if (isWhole && download->opening) {
        receive(download, reply);
        if (const auto file = download->opening->file.lock()) {
            bytes = file->bytes();
        }
    } else if (isWhole) {
        bytes = reply.readAll();
    }
    if (status == httpNotFound || status == httpGone || (isWhole && bytes.isEmpty())) {
        m_failures = 0;
        if (m_missing.size() >= mostMissing) {
            m_missing.clear();
        }
        m_missing.insert(download->path, QDeadlineTimer(m_times.missing));
        download->end(std::unexpected(ReadError{}));
        return;
    }
    if (isWhole) {
        m_failures = 0;
        download->end(bytes);
        return;
    }
    // A server that says no to one file is well; one without a proper answer often has one the next time.
    const bool isServerWell = status > httpOk && status < firstServerError;
    if (!isServerWell && download->attempt < attempts) {
        retry(download);
        return;
    }
    if (!isServerWell) {
        countFailure();
    }
    download->end(std::unexpected(failure(reply.error() == QNetworkReply::NoError
                                              ? tr("The server answered with status %1.").arg(status)
                                              : reply.errorString())));
}

void WebMount::retry(const std::shared_ptr<Download> &download)
{
    QTimer::singleShot(m_times.retry, this, [this, download] {
        if (download->isUnwanted()) {
            download->end(std::unexpected(failure(QString())));
        } else {
            start(download);
        }
    });
}

void WebMount::countFailure()
{
    // The downloads that fail together count as one failure.
    if (m_failures > 0 && !m_pause.hasExpired()) {
        return;
    }
    constexpr int mostDoublings = 16;
    const auto pause = m_times.firstPause * (1 << std::min(m_failures, mostDoublings));
    m_pause.setRemainingTime(std::min(pause, m_times.longestPause));
    ++m_failures;
}

} // namespace ao::media

#include "moc_webmount.cpp"
