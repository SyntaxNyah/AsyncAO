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
    QString path;
    QPromise<ReadResult> promise;
    QPointer<QNetworkReply> reply;
    int attempt = 0;
    // Why we ended it ourselves.
    QString refusal;

    void end(const ReadResult &result)
    {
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

QFuture<ReadResult> WebMount::get(const QString &path)
{
    if (has(path) == Answer::No) {
        return QtFuture::makeReadyValueFuture<ReadResult>(std::unexpected(ReadError{}));
    }
    if (m_failures > 0 && !m_pause.hasExpired()) {
        return QtFuture::makeReadyValueFuture<ReadResult>(std::unexpected(failure(tr("The server does not answer."))));
    }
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
    connect(reply, &QNetworkReply::finished, this, [this, reply, download] {
        reply->deleteLater();
        finish(download, *reply);
    });
}

void WebMount::finish(const std::shared_ptr<Download> &download, QNetworkReply &reply)
{
    if (download->promise.isCanceled()) {
        download->promise.finish();
        return;
    }
    if (!download->refusal.isEmpty()) {
        download->end(std::unexpected(failure(download->refusal)));
        return;
    }
    const int status = reply.attribute(QNetworkRequest::HttpStatusCodeAttribute).toInt();
    const bool isWhole = reply.error() == QNetworkReply::NoError && status == httpOk;
    const QByteArray bytes = isWhole ? reply.readAll() : QByteArray();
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
        QTimer::singleShot(m_times.retry, this, [this, download] {
            if (download->promise.isCanceled()) {
                download->promise.finish();
            } else {
                start(download);
            }
        });
        return;
    }
    if (!isServerWell) {
        countFailure();
    }
    download->end(std::unexpected(failure(reply.error() == QNetworkReply::NoError
                                              ? tr("The server answered with status %1.").arg(status)
                                              : reply.errorString())));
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
