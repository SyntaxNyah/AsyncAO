// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "network/proxy.h"
#include "update/install.h"
#include "update/release.h"
#include "update/version2.h"

#include <QElapsedTimer>
#include <QNetworkAccessManager>
#include <QObject>
#include <QPointer>
#include <QTimer>
#include <QUrl>

#include <atomic>
#include <chrono>
#include <functional>
#include <memory>
#include <optional>

class QNetworkReply;

namespace ao::update {

enum class Transport {
    HttpsOnly,
    // For tests, which serve plain HTTP on this computer.
    HttpsOrLocalHttp,
};

inline constexpr qint64 kibibyte = 1024;
inline constexpr qint64 mebibyte = 1024 * kibibyte;
inline constexpr qint64 largestReleaseList = 8 * mebibyte;
inline constexpr qint64 largestSumList = 64 * kibibyte;
inline constexpr qint64 largestDownload = 512 * mebibyte;
inline constexpr std::chrono::seconds quietLimit{20};
inline constexpr std::chrono::seconds answerLimit{60};
inline constexpr std::chrono::minutes downloadLimit{30};

struct Limits
{
    qint64 releases = largestReleaseList;
    qint64 sums = largestSumList;
    qint64 download = largestDownload;
    // A transfer that goes quiet for this long ends.
    std::chrono::milliseconds quiet = quietLimit;
    // And one that only trickles ends after this.
    std::chrono::milliseconds answer = answerLimit;
    std::chrono::milliseconds wholeDownload = downloadLimit;
};

[[nodiscard]] QUrl releasesAddress();

struct UpdaterOptions
{
    QUrl releases;
    // Nothing for a development build, which never looks for updates.
    std::optional<Version> current;
    QString assetName;
    // Nothing when the program cannot replace itself.
    std::optional<Installation> installation;
    Version2Remains version2 = {};
    Transport transport = Transport::HttpsOnly;
    Limits limits = {};
};

// Looks for a newer release, downloads it, checks it and puts it in place. It reads and writes files, so the
// application gives it a thread of its own and reaches it through queued signals.
class Updater : public QObject
{
    Q_OBJECT

public:
    explicit Updater(UpdaterOptions options);
    Q_DISABLE_COPY_MOVE(Updater)
    ~Updater() override;

    // From any thread. An installation that is already moving files into place is not stopped.
    void cancel();

public Q_SLOTS:
    // Deletes files that earlier updates have left, and moves those of AsyncAO 2 into a folder.
    void removeLeftovers();
    // Replaces a check that is still running; ignored while an update is being installed.
    void check(bool includePrereleases, const ao::network::ProxySettings &proxy);
    void install(const ao::update::AvailableUpdate &offer, const ao::network::ProxySettings &proxy);

Q_SIGNALS:
    // The first value is that of check(). Without an offer the program is up to date; the last value says whether
    // install() can do it.
    void checked(bool includePrereleases, const std::optional<ao::update::AvailableUpdate> &offer, bool canInstall);
    void checkFailed(bool includePrereleases, const QString &error);
    void progressed(qint64 received, qint64 total);
    // Everything is in place; the program to start is the new one.
    void installed(const QString &program);
    void installFailed(const QString &error);
    // An installation ended because of cancel().
    void cancelled();

    void cancelRequested();

private:
    struct Job;
    struct Request
    {
        QUrl url;
        network::ProxySettings proxy;
        qint64 limit = 0;
        std::chrono::milliseconds deadline{};
        // False ends the request.
        std::function<bool(const QByteArray &)> receive;
        // The error is empty when all of it arrived.
        std::function<void(const QString &)> finish;
    };

    void stop();
    void send(const Request &request, int redirects);
    void finishReply(QNetworkReply *reply, const Request &request, int redirects);
    void endRequest();
    [[nodiscard]] bool isAllowed(const QUrl &url) const;

    void downloadSums(const AvailableUpdate &offer, const network::ProxySettings &proxy);
    void downloadAsset(const AvailableUpdate &offer, const network::ProxySettings &proxy);
    void finishInstall();
    void failInstall(const QString &error);

    UpdaterOptions m_options;
    QNetworkAccessManager m_network{this};
    QTimer m_deadline{this};
    QPointer<QNetworkReply> m_reply;
    // Why we ended the current request ourselves.
    QString m_requestError;
    qint64 m_received = 0;
    // Set while an update is being installed. It removes its files when it goes.
    std::unique_ptr<Job> m_job;
    std::atomic<bool> m_isCancelled = false;
};

} // namespace ao::update
