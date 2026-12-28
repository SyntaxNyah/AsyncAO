// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "update/updater.h"

#include <QCoreApplication>
#include <QCryptographicHash>
#include <QDir>
#include <QFile>
#include <QHostAddress>
#include <QLockFile>
#include <QLoggingCategory>
#include <QNetworkReply>
#include <QNetworkRequest>

namespace ao::update {

using namespace Qt::StringLiterals;

namespace {

Q_STATIC_LOGGING_CATEGORY(lcUpdate, "ao.update", QtInfoMsg)

constexpr int maximumRedirects = 5;
constexpr qint64 readBufferBytes = qint64{1024} * 1024;
constexpr int httpOk = 200;
constexpr QLatin1StringView downloadName{"download"};
constexpr QLatin1StringView filesName{"files"};

QString updaterText(const char *text)
{
    return QCoreApplication::translate("Updater", text);
}

constexpr bool isRedirect(int status)
{
    constexpr std::array redirects{301, 302, 303, 307, 308};
    return std::ranges::find(redirects, status) != redirects.end();
}

QNetworkRequest requestFor(const QUrl &url, std::chrono::milliseconds quiet)
{
    QNetworkRequest request(url);
    // GitHub refuses a request without one.
    request.setHeader(QNetworkRequest::UserAgentHeader, u"AsyncAO-updater"_s);
    request.setRawHeader("Accept", "application/vnd.github+json, application/octet-stream");
    request.setTransferTimeout(quiet);
    // Every step is checked here.
    request.setAttribute(QNetworkRequest::RedirectPolicyAttribute, QNetworkRequest::ManualRedirectPolicy);
    return request;
}

} // namespace

// The releases of AsyncAO 2 are in the same list, so it has to be long enough to hold one of ours.
QUrl releasesAddress()
{
    return QUrl(u"https://api.github.com/repos/SyntaxNyah/AsyncAO/releases?per_page=50"_s);
}

struct Updater::Job
{
    explicit Job(const QString &folder)
        : lock(QDir(folder).filePath(lockFileName)), staging(QDir(folder).filePath(stagingFolderName))
    {
        lock.setStaleLockTime(std::chrono::milliseconds::zero());
    }
    Q_DISABLE_COPY_MOVE(Job)
    ~Job()
    {
        file.close();
        // Another program's files are not ours to remove.
        if (lock.isLocked()) {
            staging.removeRecursively();
        }
    }

    QLockFile lock;
    QDir staging;
    QFile file;
    QByteArray wantedSum;
    QByteArray sums;
    QCryptographicHash hash{QCryptographicHash::Sha256};
};

Updater::Updater(UpdaterOptions options) : m_options(std::move(options))
{
    m_deadline.setSingleShot(true);
    connect(&m_deadline, &QTimer::timeout, this, [this] {
        if (m_reply != nullptr) {
            m_requestError = updaterText(QT_TRANSLATE_NOOP("Updater", "The server took too long."));
            m_reply->abort();
        }
    });
    connect(this, &Updater::cancelRequested, this, &Updater::stop, Qt::QueuedConnection);
}

Updater::~Updater()
{
    endRequest();
}

void Updater::cancel()
{
    m_isCancelled = true;
    Q_EMIT cancelRequested();
}

void Updater::stop()
{
    endRequest();
    if (m_job) {
        m_job.reset();
        Q_EMIT cancelled();
    }
}

void Updater::endRequest()
{
    m_deadline.stop();
    if (QNetworkReply *reply = m_reply) {
        m_reply = nullptr;
        reply->disconnect(this);
        reply->abort();
        reply->deleteLater();
    }
}

void Updater::removeLeftovers()
{
    if (!m_options.current || m_job) {
        return;
    }
    if (m_options.installation) {
        update::removeLeftovers(*m_options.installation);
    }
    removeVersion2(m_options.version2);
}

bool Updater::isAllowed(const QUrl &url) const
{
    if (!url.isValid() || url.host().isEmpty()) {
        return false;
    }
    if (url.scheme() == u"https") {
        return true;
    }
    return m_options.transport == Transport::HttpsOrLocalHttp && url.scheme() == u"http"
        && QHostAddress(url.host()).isLoopback();
}

void Updater::send(const Request &request, int redirects)
{
    if (!isAllowed(request.url)) {
        request.finish(updaterText(QT_TRANSLATE_NOOP("Updater", "Only https addresses are used, not %1"))
                           .arg(request.url.toDisplayString()));
        return;
    }
    // May run a proxy script, which is fine off the GUI thread.
    const auto proxy = network::proxyFor(request.url, request.proxy);
    if (!proxy) {
        request.finish(proxy.error());
        return;
    }
    m_network.setProxy(*proxy);
    m_requestError.clear();
    m_received = 0;
    QNetworkReply *reply = m_network.get(requestFor(request.url, m_options.limits.quiet));
    m_reply = reply;
    reply->setReadBufferSize(readBufferBytes);
    m_deadline.start(request.deadline);

    const auto read = [this, reply, request] {
        const int status = reply->attribute(QNetworkRequest::HttpStatusCodeAttribute).toInt();
        // Closed once we ended it.
        if (!reply->isOpen() || !m_requestError.isEmpty()) {
            return;
        }
        if (status != httpOk) {
            reply->readAll();
            return;
        }
        const QVariant announced = reply->header(QNetworkRequest::ContentLengthHeader);
        const QByteArray bytes = reply->readAll();
        m_received += bytes.size();
        if (m_received > request.limit || announced.toLongLong() > request.limit) {
            m_requestError = updaterText(QT_TRANSLATE_NOOP("Updater", "The server sent more than is allowed."));
            reply->abort();
        } else if (!bytes.isEmpty() && !request.receive(bytes)) {
            m_requestError = updaterText(QT_TRANSLATE_NOOP("Updater", "The download could not be written."));
            reply->abort();
        }
    };
    connect(reply, &QNetworkReply::metaDataChanged, this, read);
    connect(reply, &QNetworkReply::readyRead, this, read);
    connect(reply, &QNetworkReply::finished, this, [this, reply, request, redirects, read] {
        read();
        finishReply(reply, request, redirects);
    });
}

void Updater::finishReply(QNetworkReply *reply, const Request &request, int redirects)
{
    if (reply != m_reply) {
        return;
    }
    m_reply = nullptr;
    m_deadline.stop();
    reply->deleteLater();

    const int status = reply->attribute(QNetworkRequest::HttpStatusCodeAttribute).toInt();
    if (!m_requestError.isEmpty()) {
        request.finish(m_requestError);
    } else if (isRedirect(status)) {
        // header() only reads whole addresses.
        const QUrl location = QUrl::fromEncoded(reply->rawHeader("Location"), QUrl::StrictMode);
        if (location.isEmpty() || redirects >= maximumRedirects) {
            request.finish(updaterText(QT_TRANSLATE_NOOP("Updater", "The server redirected too often.")));
            return;
        }
        Request next = request;
        next.url = request.url.resolved(location);
        send(next, redirects + 1);
    } else if (reply->error() != QNetworkReply::NoError) {
        request.finish(reply->errorString());
    } else if (status != httpOk) {
        request.finish(updaterText(QT_TRANSLATE_NOOP("Updater", "The server answered %1.")).arg(status));
    } else {
        request.finish({});
    }
}

void Updater::check(bool includePrereleases, const network::ProxySettings &proxy)
{
    if (!m_options.current || m_job) {
        return;
    }
    endRequest();
    const auto body = std::make_shared<QByteArray>();
    send({.url = m_options.releases,
          .proxy = proxy,
          .limit = m_options.limits.releases,
          .deadline = m_options.limits.answer,
          .receive =
              [body](const QByteArray &bytes) {
                  body->append(bytes);
                  return true;
              },
          .finish =
              [this, body, includePrereleases](const QString &error) {
                  if (!error.isEmpty()) {
                      Q_EMIT checkFailed(includePrereleases, error);
                      return;
                  }
                  const auto releases = parseReleases(*body);
                  if (!releases) {
                      Q_EMIT checkFailed(includePrereleases, releases.error());
                      return;
                  }
                  const auto offer
                      = chooseRelease(*releases, *m_options.current, includePrereleases, m_options.assetName);
                  const auto &installation = m_options.installation;
                  Q_EMIT checked(includePrereleases, offer, offer && installation && canWrite(installation->folder));
              }},
         0);
}

void Updater::install(const AvailableUpdate &offer, const network::ProxySettings &proxy)
{
    if (!m_options.current || m_job) {
        return;
    }
    m_isCancelled = false;
    endRequest();
    if (!m_options.installation || !canWrite(m_options.installation->folder)) {
        Q_EMIT installFailed(updaterText(QT_TRANSLATE_NOOP("Updater", "AsyncAO cannot replace itself here.")));
        return;
    }
    if (offer.sums.isEmpty()) {
        Q_EMIT installFailed(
            updaterText(QT_TRANSLATE_NOOP("Updater", "The release has no checksums, so it is not installed.")));
        return;
    }
    m_job = std::make_unique<Job>(m_options.installation->folder);
    if (!m_job->lock.tryLock()) {
        failInstall(updaterText(QT_TRANSLATE_NOOP("Updater", "Another AsyncAO is installing an update.")));
        return;
    }
    m_job->staging.removeRecursively();
    if (!m_job->staging.mkpath(u"."_s)) {
        failInstall(updaterText(QT_TRANSLATE_NOOP("Updater", "The download could not be written.")));
        return;
    }
    downloadSums(offer, proxy);
}

void Updater::downloadSums(const AvailableUpdate &offer, const network::ProxySettings &proxy)
{
    send({.url = offer.sums,
          .proxy = proxy,
          .limit = m_options.limits.sums,
          .deadline = m_options.limits.answer,
          .receive =
              [this](const QByteArray &bytes) {
                  m_job->sums.append(bytes);
                  return true;
              },
          .finish =
              [this, offer, proxy](const QString &error) {
                  if (!error.isEmpty()) {
                      failInstall(error);
                      return;
                  }
                  const auto sum = parseSums(m_job->sums, offer.assetName);
                  if (!sum) {
                      failInstall(updaterText(QT_TRANSLATE_NOOP(
                          "Updater", "The release has no checksum for the download, so it is not installed.")));
                      return;
                  }
                  m_job->wantedSum = *sum;
                  downloadAsset(offer, proxy);
              }},
         0);
}

void Updater::downloadAsset(const AvailableUpdate &offer, const network::ProxySettings &proxy)
{
    m_job->file.setFileName(m_job->staging.filePath(downloadName));
    if (!m_job->file.open(QIODevice::WriteOnly | QIODevice::NewOnly)) {
        failInstall(updaterText(QT_TRANSLATE_NOOP("Updater", "The download could not be written.")));
        return;
    }
    const auto percent = std::make_shared<qint64>(-1);
    send({.url = offer.asset,
          .proxy = proxy,
          .limit = m_options.limits.download,
          .deadline = m_options.limits.wholeDownload,
          .receive =
              [this, percent](const QByteArray &bytes) {
                  m_job->hash.addData(bytes);
                  if (m_job->file.write(bytes) != bytes.size()) {
                      return false;
                  }
                  const qint64 total = m_reply->header(QNetworkRequest::ContentLengthHeader).toLongLong();
                  // Once per percent is enough for a progress line; without a length, once per MiB.
                  const qint64 step = total > 0 ? m_received * 100 / total : m_received / readBufferBytes;
                  if (step != *percent) {
                      *percent = step;
                      Q_EMIT progressed(m_received, total);
                  }
                  return true;
              },
          .finish =
              [this](const QString &error) {
                  if (error.isEmpty()) {
                      finishInstall();
                  } else {
                      failInstall(error);
                  }
              }},
         0);
}

void Updater::finishInstall()
{
    if (!m_job || !m_options.installation) {
        return;
    }
    const Installation &installation = *m_options.installation;
    if (!m_job->file.flush()) {
        failInstall(updaterText(QT_TRANSLATE_NOOP("Updater", "The download could not be written.")));
        return;
    }
    m_job->file.close();
    if (m_job->hash.result() != m_job->wantedSum) {
        failInstall(updaterText(
            QT_TRANSLATE_NOOP("Updater", "The download does not match its checksum, so it is not installed.")));
        return;
    }

    const QString staged = m_job->staging.filePath(filesName);
    QStringList files;
    if (installation.isSingleFile) {
        const QString program = QDir(staged).filePath(installation.program);
        constexpr auto executable = QFileDevice::ReadOwner | QFileDevice::WriteOwner | QFileDevice::ExeOwner
            | QFileDevice::ReadGroup | QFileDevice::ExeGroup | QFileDevice::ReadOther | QFileDevice::ExeOther;
        if (!m_job->staging.mkpath(filesName) || !m_job->file.rename(program)
            || !QFile::setPermissions(program, executable)) {
            failInstall(updaterText(QT_TRANSLATE_NOOP("Updater", "The download could not be written.")));
            return;
        }
        files.append(installation.program);
    } else {
        const auto unpacked = unpack(m_job->file.fileName(), staged, installation.dataFolderName,
                                     [this] { return m_isCancelled.load(); });
        if (!unpacked) {
            // An empty error is a cancel, whose signal is on its way.
            if (!unpacked.error().isEmpty()) {
                failInstall(unpacked.error());
            }
            return;
        }
        files = *unpacked;
    }
    if (!files.contains(installation.program)) {
        failInstall(
            updaterText(QT_TRANSLATE_NOOP("Updater", "The download does not contain %1.")).arg(installation.program));
        return;
    }
    if (m_isCancelled) {
        return;
    }
    if (const auto swapped = swapIn(staged, files, installation); !swapped) {
        failInstall(swapped.error());
        return;
    }
    m_job.reset();
    Q_EMIT installed(QDir(installation.folder).filePath(installation.program));
}

void Updater::failInstall(const QString &error)
{
    qCWarning(lcUpdate).noquote() << "the update was not installed:" << error;
    m_job.reset();
    Q_EMIT installFailed(error);
}

} // namespace ao::update

#include "moc_updater.cpp"
