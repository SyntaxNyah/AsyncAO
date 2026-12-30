// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "files.h"
#include "update/updater.h"
#include "webserver.h"
#include "zipbuilder.h"

#include <QCryptographicHash>
#include <QJsonArray>
#include <QJsonDocument>
#include <QJsonObject>
#include <QSignalSpy>
#include <QTemporaryDir>
#include <QTest>

#include <memory>

using namespace Qt::StringLiterals;
using ao::network::ProxyMode;
using ao::network::ProxySettings;
using ao::update::AvailableUpdate;
using ao::update::Installation;
using ao::update::parseVersion;
using ao::update::Transport;
using ao::update::Updater;
using ao::update::UpdaterOptions;
using namespace ao::update::stubs;
using namespace std::chrono_literals;

namespace {

constexpr QLatin1StringView assetName{"asyncao-windows-x86_64-bundle.zip"};
// Longer than a test needs to see that nothing comes.
constexpr std::chrono::milliseconds enoughForNothing{300};

ProxySettings direct()
{
    return {.mode = ProxyMode::Direct, .address = {}, .bypass = {}, .login = {}};
}

QByteArray sumLine(const QByteArray &data, const QString &name = assetName)
{
    return QCryptographicHash::hash(data, QCryptographicHash::Sha256).toHex() + "  " + name.toUtf8() + '\n';
}

} // namespace

class UpdaterTest : public QObject
{
    Q_OBJECT

private Q_SLOTS:
    void init();
    void cleanup();

    void aCheckOffersTheRelease();
    void aCheckWithNothingNewer();
    void aDevelopmentBuildDoesNothing();
    void onlyHttpsIsUsed();
    void aFailedCheckSaysWhy_data();
    void aFailedCheckSaysWhy();
    void redirectsAreFollowed();
    void aLaterCheckReplacesTheOneRunning();
    void anUpdateIsInstalled();
    void aSingleFileIsReplaced();
    void aBadDownloadInstallsNothing_data();
    void aBadDownloadInstallsNothing();
    void cancellingLeavesNothing_data();
    void cancellingLeavesNothing();
    void cancellingBeforeUnpackingChangesNothing();
    void closingDuringADownloadLeavesNothing();
    void anotherUpdateIsNotDisturbed();
    void leftoversAreRemovedOnlyByARelease();

private:
    using Answer = WebServer::Answer;

    [[nodiscard]] QString inFolder(const QString &path) const { return m_folder->filePath(path); }
    [[nodiscard]] UpdaterOptions options() const;
    [[nodiscard]] AvailableUpdate offer() const;
    void start(const UpdaterOptions &options);
    // The feed with one release that is newer, and its download with the right sum.
    void publish(const QByteArray &download);

    std::unique_ptr<QTemporaryDir> m_folder;
    std::unique_ptr<WebServer> m_web;
    std::unique_ptr<Updater> m_updater;
    std::unique_ptr<QSignalSpy> m_checked;
    std::unique_ptr<QSignalSpy> m_checkFailed;
    std::unique_ptr<QSignalSpy> m_installed;
    std::unique_ptr<QSignalSpy> m_failed;
    std::unique_ptr<QSignalSpy> m_cancelled;
    std::unique_ptr<QSignalSpy> m_progressed;
};

void UpdaterTest::init()
{
    m_folder = std::make_unique<QTemporaryDir>();
    m_web = std::make_unique<WebServer>();
    QVERIFY(writeFile(inFolder(u"asyncao.exe"_s), "old program"));
    QVERIFY(writeFile(inFolder(u"config-qt/settings.json"_s), "the player's"));
    publish(zipOf({{.name = "asyncao.exe", .data = "new program"}, {.name = "platforms/q.dll", .data = "plugin"}}));
    start(options());
}

void UpdaterTest::cleanup()
{
    m_updater.reset();
    m_web.reset();
    m_folder.reset();
}

UpdaterOptions UpdaterTest::options() const
{
    return {.releases = m_web->url(u"/releases"_s),
            .current = parseVersion(u"1.0.0"),
            .assetName = assetName,
            .installation = Installation{.folder = m_folder->path(),
                                         .program = u"asyncao.exe"_s,
                                         .isSingleFile = false,
                                         .dataFolderName = u"config-qt"_s},
            .transport = Transport::HttpsOrLocalHttp};
}

AvailableUpdate UpdaterTest::offer() const
{
    return {.version = u"3.0.0"_s,
            .notes = {},
            .page = {},
            .isPrerelease = false,
            .assetName = assetName,
            .asset = m_web->url(u"/asset"_s),
            .sums = m_web->url(u"/sums"_s)};
}

void UpdaterTest::start(const UpdaterOptions &options)
{
    m_updater = std::make_unique<Updater>(options);
    Updater *updater = m_updater.get();
    m_checked = std::make_unique<QSignalSpy>(updater, &Updater::checked);
    m_checkFailed = std::make_unique<QSignalSpy>(updater, &Updater::checkFailed);
    m_installed = std::make_unique<QSignalSpy>(updater, &Updater::installed);
    m_failed = std::make_unique<QSignalSpy>(updater, &Updater::installFailed);
    m_cancelled = std::make_unique<QSignalSpy>(updater, &Updater::cancelled);
    m_progressed = std::make_unique<QSignalSpy>(updater, &Updater::progressed);
}

void UpdaterTest::publish(const QByteArray &download)
{
    const auto asset = [this](const QString &name, const QString &path) {
        return QJsonObject{{u"name"_s, name}, {u"browser_download_url"_s, m_web->url(path).toString()}};
    };
    const QJsonObject release{
        {u"tag_name"_s, u"v3.0.0"_s},
        {u"assets"_s, QJsonArray{asset(assetName, u"/asset"_s), asset(u"SHA256SUMS.txt"_s, u"/sums"_s)}}};
    m_web->on("/releases", {.body = QJsonDocument(QJsonArray{release}).toJson(), .header = {}});
    m_web->on("/asset", {.body = download, .header = {}});
    m_web->on("/sums", {.body = sumLine(download), .header = {}});
}

void UpdaterTest::aCheckOffersTheRelease()
{
    m_updater->check(false, direct());

    QTRY_COMPARE(m_checked->size(), 1);
    QCOMPARE(m_checked->first().at(0).toBool(), false);
    const auto found = m_checked->first().at(1).value<std::optional<AvailableUpdate>>();
    QVERIFY(found);
    QCOMPARE(found->version, u"3.0.0");
    QCOMPARE(m_checked->first().at(2).toBool(), true);

    // Without an installation the offer stands, but cannot be installed.
    UpdaterOptions without = options();
    without.installation = std::nullopt;
    start(without);
    m_updater->check(true, direct());
    QTRY_COMPARE(m_checked->size(), 1);
    QVERIFY(m_checked->first().at(1).value<std::optional<AvailableUpdate>>());
    QCOMPARE(m_checked->first().at(2).toBool(), false);
    m_updater->install(offer(), direct());
    QCOMPARE(m_failed->size(), 1);
}

void UpdaterTest::aCheckWithNothingNewer()
{
    UpdaterOptions newest = options();
    newest.current = parseVersion(u"3.0.0");
    start(newest);

    m_updater->check(false, direct());

    QTRY_COMPARE(m_checked->size(), 1);
    QVERIFY(!m_checked->first().at(1).value<std::optional<AvailableUpdate>>());
}

void UpdaterTest::aDevelopmentBuildDoesNothing()
{
    UpdaterOptions development = options();
    development.current = std::nullopt;
    start(development);
    const auto before = contentsOf(m_folder->path());

    m_updater->check(true, direct());
    m_updater->install(offer(), direct());
    m_updater->removeLeftovers();
    QTest::qWait(enoughForNothing);

    QVERIFY(m_web->requests().isEmpty());
    QCOMPARE(m_checked->size() + m_checkFailed->size() + m_installed->size() + m_failed->size(), 0);
    QCOMPARE(contentsOf(m_folder->path()), before);
}

void UpdaterTest::onlyHttpsIsUsed()
{
    UpdaterOptions strict = options();
    strict.transport = Transport::HttpsOnly;
    start(strict);

    m_updater->check(false, direct());
    m_updater->install(offer(), direct());

    QCOMPARE(m_checkFailed->size(), 1);
    QCOMPARE(m_failed->size(), 1);
    QTest::qWait(enoughForNothing);
    QVERIFY(m_web->requests().isEmpty());
}

void UpdaterTest::aFailedCheckSaysWhy_data()
{
    QTest::addColumn<QByteArray>("status");
    QTest::addColumn<QByteArray>("header");
    QTest::addColumn<QByteArray>("body");
    QTest::addColumn<bool>("announcesLength");
    QTest::addColumn<bool>("stalls");
    const QByteArray list = "[]";
    const QByteArray big(200, ' ');
    QTest::newRow("not found") << QByteArray("404 Not Found") << QByteArray() << list << true << false;
    QTest::newRow("not a list") << QByteArray("200 OK") << QByteArray() << QByteArray("{}") << true << false;
    QTest::newRow("too big") << QByteArray("200 OK") << QByteArray() << big << true << false;
    QTest::newRow("too big without length") << QByteArray("200 OK") << QByteArray() << big << false << false;
    QTest::newRow("redirect to http") << QByteArray("302 Found")
                                      << QByteArray("Location: http://updates.invalid/releases\r\n") << QByteArray()
                                      << true << false;
    QTest::newRow("redirect to a file") << QByteArray("302 Found") << QByteArray("Location: file:///etc/passwd\r\n")
                                        << QByteArray() << true << false;
    QTest::newRow("redirects without end")
        << QByteArray("302 Found") << QByteArray("Location: /releases\r\n") << QByteArray() << true << false;
    QTest::newRow("redirect nowhere") << QByteArray("302 Found") << QByteArray() << QByteArray() << true << false;
    QTest::newRow("quiet") << QByteArray("200 OK") << QByteArray() << list << true << true;
}

void UpdaterTest::aFailedCheckSaysWhy()
{
    QFETCH(const QByteArray, status);
    QFETCH(const QByteArray, header);
    QFETCH(const QByteArray, body);
    QFETCH(const bool, announcesLength);
    QFETCH(const bool, stalls);
    UpdaterOptions small = options();
    small.limits.releases = 100;
    small.limits.answer = 500ms;
    start(small);
    m_web->on("/releases",
              {.status = status,
               .body = body,
               .header = header,
               .announcesLength = announcesLength,
               .stallAfter = stalls ? 1 : -1});

    m_updater->check(false, direct());

    QTRY_COMPARE(m_checkFailed->size(), 1);
    QVERIFY(!m_checkFailed->first().at(1).toString().isEmpty());
    QCOMPARE(m_checked->size(), 0);
}

void UpdaterTest::redirectsAreFollowed()
{
    m_web->on("/moved", {.status = "302 Found", .body = {}, .header = "Location: /releases\r\n"});
    UpdaterOptions moved = options();
    moved.releases = m_web->url(u"/moved"_s);
    start(moved);

    m_updater->check(false, direct());

    QTRY_COMPARE(m_checked->size() + m_checkFailed->size(), 1);
    QCOMPARE(m_checkFailed->value(0).value(1).toString(), QString());
    QCOMPARE(m_web->requests(), QList<QByteArray>({"/moved", "/releases"}));
}

void UpdaterTest::aLaterCheckReplacesTheOneRunning()
{
    m_updater->check(false, direct());
    m_updater->check(true, direct());

    QTRY_COMPARE(m_checked->size(), 1);
    QCOMPARE(m_checked->first().at(0).toBool(), true);
    QTest::qWait(enoughForNothing);
    QCOMPARE(m_checked->size() + m_checkFailed->size(), 1);
}

void UpdaterTest::anUpdateIsInstalled()
{
    m_updater->install(offer(), direct());

    QTRY_COMPARE(m_installed->size() + m_failed->size(), 1);
    QCOMPARE(m_failed->value(0).value(0).toString(), QString());
    QCOMPARE(m_installed->first().first().toString(), inFolder(u"asyncao.exe"_s));
    QCOMPARE(readFile(inFolder(u"asyncao.exe"_s)), "new program");
    QCOMPARE(readFile(inFolder(u"platforms/q.dll"_s)), "plugin");
    QCOMPARE(readFile(inFolder(u"asyncao.exe.old"_s)), "old program");
    QCOMPARE(readFile(inFolder(u"config-qt/settings.json"_s)), "the player's");
    QVERIFY(!QFile::exists(inFolder(u".asyncao-update"_s)));
    QVERIFY(!QFile::exists(inFolder(u".asyncao-update.lock"_s)));
    QVERIFY(!m_progressed->isEmpty());
}

void UpdaterTest::aSingleFileIsReplaced()
{
    UpdaterOptions image = options();
    image.installation->program = u"AsyncAO.AppImage"_s;
    image.installation->isSingleFile = true;
    start(image);
    QVERIFY(writeFile(inFolder(u"AsyncAO.AppImage"_s), "old image"));
    publish("new image");

    m_updater->install(offer(), direct());

    QTRY_COMPARE(m_installed->size(), 1);
    QCOMPARE(readFile(inFolder(u"AsyncAO.AppImage"_s)), "new image");
    QCOMPARE(readFile(inFolder(u"AsyncAO.AppImage.old"_s)), "old image");
#ifndef Q_OS_WIN
    QVERIFY(QFile::permissions(inFolder(u"AsyncAO.AppImage"_s)).testFlag(QFileDevice::ExeOwner));
#endif
}

void UpdaterTest::aBadDownloadInstallsNothing_data()
{
    QTest::addColumn<QString>("fault");
    for (const char *fault : {"wrong sum", "no sums", "no line", "sums missing", "sums too big", "asset missing",
                              "asset too big", "asset too big without length", "asset cut short", "asset quiet",
                              "no program", "hostile name", "not a zip"}) {
        QTest::newRow(fault) << QString::fromLatin1(fault);
    }
}

void UpdaterTest::aBadDownloadInstallsNothing()
{
    QFETCH(const QString, fault);
    UpdaterOptions small = options();
    small.limits.sums = 200;
    small.limits.download = 1000;
    small.limits.wholeDownload = 500ms;
    start(small);
    AvailableUpdate wanted = offer();
    const QByteArray good = zipOf({{.name = "asyncao.exe", .data = "new program"}});
    publish(good);
    if (fault == u"wrong sum") {
        m_web->on("/sums", {.body = sumLine("something else"), .header = {}});
    } else if (fault == u"no sums") {
        wanted.sums.clear();
    } else if (fault == u"no line") {
        m_web->on("/sums", {.body = sumLine(good, u"other.zip"_s), .header = {}});
    } else if (fault == u"sums missing") {
        m_web->on("/sums", {.status = "404 Not Found", .body = {}, .header = {}});
    } else if (fault == u"sums too big") {
        m_web->on("/sums", {.body = sumLine(good).repeated(3), .header = {}});
    } else if (fault == u"asset missing") {
        m_web->on("/asset", {.status = "404 Not Found", .body = {}, .header = {}});
    } else if (fault == u"asset too big") {
        m_web->on("/asset", {.body = "x", .header = {}, .announced = 1001, .stallAfter = 1});
    } else if (fault == u"asset too big without length") {
        m_web->on("/asset", {.body = QByteArray(1001, 'x'), .header = {}, .announcesLength = false});
    } else if (fault == u"asset cut short") {
        m_web->on("/asset", {.body = good.first(10), .header = {}, .announced = good.size()});
    } else if (fault == u"asset quiet") {
        m_web->on("/asset", {.body = good, .header = {}, .stallAfter = 10});
    } else if (fault == u"no program") {
        publish(zipOf({{.name = "AsyncAO/asyncao.exe", .data = "new program"}}));
    } else if (fault == u"hostile name") {
        publish(zipOf({{.name = "asyncao.exe", .data = "new program"}, {.name = "../evil", .data = "x"}}));
    } else {
        publish("not a zip file");
    }
    const auto before = contentsOf(m_folder->path());

    m_updater->install(wanted, direct());

    QTRY_COMPARE(m_failed->size(), 1);
    QVERIFY(!m_failed->first().first().toString().isEmpty());
    QCOMPARE(m_installed->size(), 0);
    QCOMPARE(contentsOf(m_folder->path()), before);
}

void UpdaterTest::cancellingLeavesNothing_data()
{
    QTest::addColumn<QByteArray>("stalling");
    QTest::newRow("sums") << QByteArray("/sums");
    QTest::newRow("download") << QByteArray("/asset");
}

void UpdaterTest::cancellingLeavesNothing()
{
    QFETCH(const QByteArray, stalling);
    const QByteArray body(1000, 'x');
    m_web->on(stalling, {.body = body, .header = {}, .stallAfter = 10});
    const auto before = contentsOf(m_folder->path());
    m_updater->install(offer(), direct());
    QTRY_VERIFY(m_web->requests().contains(stalling));
    QVERIFY(QFile::exists(inFolder(u".asyncao-update"_s)));
    if (stalling == "/asset") {
        QTRY_VERIFY(!m_progressed->isEmpty());
    }

    m_updater->cancel();

    QTRY_COMPARE(m_cancelled->size(), 1);
    QCOMPARE(contentsOf(m_folder->path()), before);
    QCOMPARE(m_installed->size() + m_failed->size(), 0);

    // And it can be done again.
    publish(zipOf({{.name = "asyncao.exe", .data = "new program"}}));
    m_updater->install(offer(), direct());
    QTRY_COMPARE(m_installed->size(), 1);
}

void UpdaterTest::cancellingBeforeUnpackingChangesNothing()
{
    const auto before = contentsOf(m_folder->path());
    // The last progress comes when everything is there.
    connect(m_updater.get(), &Updater::progressed, this, [this](qint64 received, qint64 total) {
        if (received == total) {
            m_updater->cancel();
        }
    });

    m_updater->install(offer(), direct());

    QTRY_COMPARE(m_cancelled->size(), 1);
    QCOMPARE(contentsOf(m_folder->path()), before);
    QCOMPARE(m_installed->size() + m_failed->size(), 0);
}

void UpdaterTest::closingDuringADownloadLeavesNothing()
{
    m_web->on("/asset", {.body = QByteArray(1000, 'x'), .header = {}, .stallAfter = 10});
    const auto before = contentsOf(m_folder->path());
    m_updater->install(offer(), direct());
    QTRY_VERIFY(!m_progressed->isEmpty());

    m_updater.reset();

    QCOMPARE(contentsOf(m_folder->path()), before);
}

void UpdaterTest::anotherUpdateIsNotDisturbed()
{
    m_web->on("/asset", {.body = QByteArray(1000, 'x'), .header = {}, .stallAfter = 10});
    m_updater->install(offer(), direct());
    QTRY_VERIFY(!m_progressed->isEmpty());
    const auto during = contentsOf(m_folder->path());
    Updater second(options());
    const QSignalSpy failed(&second, &Updater::installFailed);

    second.install(offer(), direct());
    second.removeLeftovers();

    QCOMPARE(failed.size(), 1);
    QCOMPARE(contentsOf(m_folder->path()), during);
}

void UpdaterTest::leftoversAreRemovedOnlyByARelease()
{
    QVERIFY(writeFile(inFolder(u".asyncao-update/download"_s), "half"));

    m_updater->removeLeftovers();

    QVERIFY(!QFile::exists(inFolder(u".asyncao-update"_s)));
}

QTEST_GUILESS_MAIN(UpdaterTest)
#include "tst_updater.moc"
