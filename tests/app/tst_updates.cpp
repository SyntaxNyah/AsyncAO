// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "../update/files.h"
#include "../update/webserver.h"
#include "../update/zipbuilder.h"
#include "app/connections.h"
#include "app/mainwindow.h"
#include "app/media.h"
#include "app/pictures.h"
#include "app/updates.h"
#include "input.h"
#include "stubs.h"
#include "ui/screen.h"

#include <QCryptographicHash>
#include <QJsonArray>
#include <QJsonDocument>
#include <QJsonObject>
#include <QSignalSpy>
#include <QTemporaryDir>
#include <QTest>

#include <memory>

using namespace Qt::StringLiterals;
using ao::app::Connections;
using ao::app::MainWindow;
using ao::app::Media;
using ao::app::Pictures;
using ao::app::Presence;
using ao::app::Services;
using ao::app::Updates;
using ao::app::stubs::PasswordStub;
using ao::config::Settings;
using ao::network::ProxyMode;
using ao::passwords::PasswordStore;
using ao::ui::Screen;
using ao::update::UpdaterOptions;
using ao::wardrobe::Wardrobe;
using namespace ao::update::stubs;

namespace {

constexpr QLatin1StringView assetName{"asyncao-windows-x86_64-bundle.zip"};
constexpr std::chrono::milliseconds enoughForNothing{300};

} // namespace

class UpdatesTest : public QObject
{
    Q_OBJECT

private Q_SLOTS:
    void init();
    void cleanup();

    void aDevelopmentBuildSaysSo();
    void anUpdateIsAnnouncedOnce();
    void nothingCoversTheScreenOfAServer();
    void installingAsksForARestart();
    void whereItCannotInstallThePageOpens();
    void aFailedInstallationSaysWhy();
    void onlyAWebPageIsOpened();
    void installingDuringACheckEndsTheCheck();
    void noCheckOnStartWhenTurnedOff();
    void aPrereleaseTicksPrereleasesOnce();
    void aFailedCheckSaysSo();
    void changingPrereleasesChecksAgain();
    void closingDuringADownloadChangesNothing();

private:
    [[nodiscard]] UpdaterOptions options() const;
    void open(const UpdaterOptions &options, const QString &screenName = u"servers"_s);
    void publish(const QString &page = u"https://example.org/release"_s);
    [[nodiscard]] Screen *current() const;
    [[nodiscard]] Screen *overlay() const;
    void click(Screen *screen, const QString &id);
    [[nodiscard]] static bool has(Screen *screen, const QString &id);

    std::unique_ptr<QTemporaryDir> m_folder;
    std::unique_ptr<Settings> m_settings;
    std::unique_ptr<PasswordStore> m_passwords;
    std::unique_ptr<WebServer> m_web;
    std::unique_ptr<Connections> m_connections;
    std::unique_ptr<Presence> m_presence;
    std::unique_ptr<Updates> m_updates;
    std::unique_ptr<Media> m_media;
    std::unique_ptr<Pictures> m_pictures;
    std::unique_ptr<Wardrobe> m_wardrobe;
    std::unique_ptr<ao::app::Inventory> m_inventory;
    std::unique_ptr<ao::app::Themes> m_themes;

    std::unique_ptr<MainWindow> m_window;
    QList<QUrl> m_pages;
};

void UpdatesTest::init()
{
    m_folder = std::make_unique<QTemporaryDir>();
    m_settings = std::make_unique<Settings>(m_folder->filePath(u"settings.json"_s));
    m_settings->proxyMode.set(ProxyMode::Direct);
    m_settings->settingsTab.set(u"updates"_s);
    m_passwords = std::make_unique<PasswordStore>(std::make_unique<PasswordStub>());
    m_web = std::make_unique<WebServer>();
    m_web->on("/list", {.body = "[]", .header = {}});
    m_connections = std::make_unique<Connections>();
    m_presence = std::make_unique<Presence>(*m_settings, QStringList());
    m_media = std::make_unique<Media>(*m_settings, *m_passwords, ao::media::MediaOptions(), QString());
    m_pictures = std::make_unique<Pictures>(m_media->manager());
    m_wardrobe = std::make_unique<Wardrobe>(m_folder->filePath(u"wardrobe.json"_s));
    m_inventory = std::make_unique<ao::app::Inventory>(m_folder->filePath(u"inventories"_s));
    m_pages.clear();
    QVERIFY(writeFile(m_folder->filePath(u"program/asyncao.exe"_s), "old program"));
    publish();
}

void UpdatesTest::cleanup()
{
    m_window.reset();
    m_themes.reset();

    m_inventory.reset();
    m_wardrobe.reset();
    m_pictures.reset();
    m_media.reset();
    m_updates.reset();
    m_presence.reset();
    m_connections.reset();
    m_web.reset();
    m_passwords.reset();
    m_settings.reset();
    m_folder.reset();
}

UpdaterOptions UpdatesTest::options() const
{
    return {.releases = m_web->url(u"/releases"_s),
            .current = ao::update::parseVersion(u"1.0.0"),
            .assetName = assetName,
            .installation = ao::update::Installation{.folder = m_folder->filePath(u"program"_s),
                                                     .program = u"asyncao.exe"_s,
                                                     .isSingleFile = false,
                                                     .dataFolderName = u"config-qt"_s},
            .transport = ao::update::Transport::HttpsOrLocalHttp};
}

void UpdatesTest::publish(const QString &page)
{
    const auto asset = [this](const QString &name, const QString &path) {
        return QJsonObject{{u"name"_s, name}, {u"browser_download_url"_s, m_web->url(path).toString()}};
    };
    const QJsonObject release{
        {u"tag_name"_s, u"v3.0.0"_s},
        {u"body"_s,
         u"## Faster\n\n- Pictures show **sooner** than they did before, also with a long line that "
         "has to wrap\n- {update.title} <b>stays text</b>\n\nThanks for playing."_s},
        {u"html_url"_s, page},
        {u"assets"_s, QJsonArray{asset(assetName, u"/asset"_s), asset(u"SHA256SUMS.txt"_s, u"/sums"_s)}}};
    const QByteArray zip = zipOf({{.name = "asyncao.exe", .data = "new program"}});
    m_web->on("/releases", {.body = QJsonDocument(QJsonArray{release}).toJson(), .header = {}});
    m_web->on("/asset", {.body = zip, .header = {}});
    m_web->on("/sums",
              {.body = QCryptographicHash::hash(zip, QCryptographicHash::Sha256).toHex() + "  "
                   + QByteArray(assetName.data()) + '\n',
               .header = {}});
}

void UpdatesTest::open(const UpdaterOptions &options, const QString &screenName)
{
    const QString version = options.current && options.current->isPrerelease() ? u"3.0.0-rc.1"_s : u"1.0.0"_s;
    m_updates = std::make_unique<Updates>(*m_settings, *m_passwords, options, version,
                                          [this](const QUrl &page) { m_pages.append(page); });
    m_window.reset();
    m_themes = std::make_unique<ao::app::Themes>(*m_settings, QString());
    m_window = std::make_unique<MainWindow>(Services{.settings = m_settings.get(),
                                                     .passwords = m_passwords.get(),
                                                     .connections = m_connections.get(),
                                                     .presence = m_presence.get(),
                                                     .updates = m_updates.get(),
                                                     .media = m_media.get(),
                                                     .pictures = m_pictures.get(),
                                                     .wardrobe = m_wardrobe.get(),
                                                     .inventory = m_inventory.get(),
                                                     .themes = m_themes.get()},
                                            QList<QUrl>{m_web->url(u"/list"_s)});
    m_window->open(screenName);
    QTRY_VERIFY(m_window->isVisible());
    m_window->requestActivate();
    QVERIFY(QTest::qWaitForWindowActive(m_window.get()));
}

Screen *UpdatesTest::current() const
{
    const auto all = m_window->contentItem()->findChildren<Screen *>(Qt::FindDirectChildrenOnly);
    const auto found
        = std::ranges::find_if(all, [](const Screen *screen) { return screen->isVisible() && screen->z() == 0; });
    return found != all.end() ? *found : nullptr;
}

Screen *UpdatesTest::overlay() const
{
    const auto all = m_window->contentItem()->findChildren<Screen *>(Qt::FindDirectChildrenOnly);
    const auto found
        = std::ranges::find_if(all, [](const Screen *screen) { return screen->isVisible() && screen->z() > 0; });
    return found != all.end() ? *found : nullptr;
}

bool UpdatesTest::has(Screen *screen, const QString &id)
{
    if (screen == nullptr) {
        return false;
    }
    screen->ensurePolished();
    return screen->item(id) != nullptr;
}

void UpdatesTest::click(Screen *screen, const QString &id)
{
    QVERIFY2(has(screen, id), qPrintable(id));
    (void)m_window->grabWindow();
    const auto *item = screen->item(id);
    QTest::mouseClick(m_window.get(), Qt::LeftButton, {}, item->mapToScene(item->boundingRect().center()).toPoint());
}

void UpdatesTest::aDevelopmentBuildSaysSo()
{
    UpdaterOptions development = options();
    development.current = std::nullopt;
    open(development, u"settings"_s);

    m_updates->start();
    m_updates->check();
    QTest::qWait(enoughForNothing);

    QVERIFY(has(current(), u"update-status"_s));
    QVERIFY(!has(current(), u"update-check"_s));
    QVERIFY(!m_web->requests().contains("/releases"));
    QVERIFY(overlay() == nullptr);
}

void UpdatesTest::anUpdateIsAnnouncedOnce()
{
    open(options());
    const Screen *servers = current();

    m_updates->start();

    QTRY_VERIFY(has(overlay(), u"update-install"_s));
    QVERIFY(!servers->isEnabled());
    // What is behind cannot be clicked.
    click(current(), u"open-settings"_s);
    QTest::qWait(enoughForNothing);
    QCOMPARE(current(), servers);

    click(overlay(), u"update-later"_s);
    QTRY_VERIFY(overlay() == nullptr);
    QVERIFY(servers->isEnabled());

    click(current(), u"open-settings"_s);
    QTRY_VERIFY(has(current(), u"update-open"_s));
    // Its button is in view only after scrolling to it.
    Q_EMIT current()->actionRequested(written(u"update.check"_s));
    QTRY_COMPARE(m_web->requests().count("/releases"), 2);
    QTest::qWait(enoughForNothing);
    QVERIFY(overlay() == nullptr);

    // The screen's button is in view only after scrolling to it, so it is asked for directly.
    Q_EMIT current()->actionRequested(written(u"update.open"_s));
    QTRY_VERIFY(overlay() != nullptr);
    QTest::keyClick(m_window.get(), Qt::Key_Escape);
    QTRY_VERIFY(overlay() == nullptr);
}

void UpdatesTest::nothingCoversTheScreenOfAServer()
{
    open(options());
    auto connection = m_connections->create({.url = QUrl(u"ws://127.0.0.1:1"_s), .proxy = {}, .hardwareId = {}});

    m_updates->start();

    QTRY_VERIFY(m_updates->isAnnouncementDue());
    QTest::qWait(enoughForNothing);
    QVERIFY(overlay() == nullptr);

    connection.reset();
    QTRY_VERIFY(overlay() != nullptr);
}

void UpdatesTest::installingAsksForARestart()
{
    open(options());
    const QSignalSpy restart(m_updates.get(), &Updates::restartRequested);
    m_updates->start();
    QTRY_VERIFY(has(overlay(), u"update-install"_s));
    QCOMPARE(m_updates->restartProgram(), QString());

    click(overlay(), u"update-install"_s);

    QTRY_COMPARE(restart.size(), 1);
    QCOMPARE(m_updates->restartProgram(), m_folder->filePath(u"program/asyncao.exe"_s));
    QCOMPARE(readFile(m_folder->filePath(u"program/asyncao.exe"_s)), "new program");
}

void UpdatesTest::whereItCannotInstallThePageOpens()
{
    UpdaterOptions without = options();
    without.installation = std::nullopt;
    open(without);
    m_updates->start();
    QTRY_VERIFY(has(overlay(), u"update-install"_s));

    click(overlay(), u"update-install"_s);

    QTRY_COMPARE(m_pages, QList<QUrl>{QUrl(u"https://example.org/release"_s)});
    QVERIFY(!m_web->requests().contains("/asset"));
}

void UpdatesTest::aFailedInstallationSaysWhy()
{
    m_web->on("/sums", {.status = "404 Not Found", .body = {}, .header = {}});
    open(options());
    m_updates->start();
    QTRY_VERIFY(has(overlay(), u"update-install"_s));

    QTest::ignoreMessage(QtWarningMsg, QRegularExpression(u"not installed"_s));
    click(overlay(), u"update-install"_s);

    QTRY_VERIFY(has(overlay(), u"update-page"_s));
    QVERIFY(has(overlay(), u"update-line"_s));
    click(overlay(), u"update-page"_s);
    QTRY_COMPARE(m_pages.size(), 1);
}

void UpdatesTest::onlyAWebPageIsOpened()
{
    publish(u"file:///C:/Windows/System32/calc.exe"_s);
    UpdaterOptions without = options();
    without.installation = std::nullopt;
    open(without);
    m_updates->start();
    QTRY_VERIFY(has(overlay(), u"update-install"_s));

    click(overlay(), u"update-install"_s);
    QTest::qWait(enoughForNothing);

    QVERIFY(m_pages.isEmpty());
}

void UpdatesTest::installingDuringACheckEndsTheCheck()
{
    open(options(), u"settings"_s);
    m_updates->start();
    QTRY_VERIFY(overlay() != nullptr);
    m_web->on("/asset", {.body = QByteArray(1000, 'x'), .header = {}, .stallAfter = 10});

    m_updates->check();
    m_updates->install();
    QTRY_VERIFY(m_web->requests().contains("/asset"));

    QCOMPARE(m_updates->model().texts.value(u"update.checking"_s), QString());
}

void UpdatesTest::noCheckOnStartWhenTurnedOff()
{
    m_settings->updatesCheck.set(false);
    open(options());

    m_updates->start();
    QTest::qWait(enoughForNothing);

    QVERIFY(!m_web->requests().contains("/releases"));
    m_updates->check();
    QTRY_VERIFY(overlay() != nullptr);
}

void UpdatesTest::aPrereleaseTicksPrereleasesOnce()
{
    UpdaterOptions candidate = options();
    candidate.current = ao::update::parseVersion(u"3.0.0-rc.1");
    open(candidate);

    m_updates->start();

    QVERIFY(m_settings->updatesPrereleases());
    QCOMPARE(m_settings->updatesTickedFor(), u"3.0.0-rc.1");
    QTRY_VERIFY(overlay() != nullptr);
    QCOMPARE(m_web->requests().count("/releases"), 1);

    // Turning it off holds for this pre-release.
    m_window.reset();
    m_updates.reset();
    m_settings->updatesPrereleases.set(false);
    open(candidate);
    m_updates->start();
    QVERIFY(!m_settings->updatesPrereleases());
}

void UpdatesTest::aFailedCheckSaysSo()
{
    m_web->on("/releases", {.body = "no list", .header = {}});
    open(options(), u"settings"_s);

    m_updates->start();

    QTRY_VERIFY(!current()->model().texts.value(u"update.status.failed"_s).isEmpty());
    QVERIFY(overlay() == nullptr);
}

void UpdatesTest::changingPrereleasesChecksAgain()
{
    open(options(), u"settings"_s);
    m_updates->start();
    QTRY_VERIFY(overlay() != nullptr);
    Q_EMIT overlay()->actionRequested(written(u"update.later"_s));
    QTRY_VERIFY(overlay() == nullptr);

    Q_EMIT current()->valueEdited(u"updates.prereleases"_s, typed(u"true"_s));

    QVERIFY(m_settings->updatesPrereleases());
    QTRY_COMPARE(m_web->requests().count("/releases"), 2);
    QTRY_VERIFY(has(current(), u"update-offer"_s));
}

void UpdatesTest::closingDuringADownloadChangesNothing()
{
    m_web->on("/asset", {.body = QByteArray(1000, 'x'), .header = {}, .stallAfter = 10});
    open(options());
    m_updates->start();
    QTRY_VERIFY(overlay() != nullptr);
    const auto before = contentsOf(m_folder->filePath(u"program"_s));
    click(overlay(), u"update-install"_s);
    QTRY_VERIFY(m_web->requests().contains("/asset"));
    QTRY_VERIFY(has(overlay(), u"update-progress"_s));

    m_window.reset();
    m_updates.reset();

    QCOMPARE(contentsOf(m_folder->filePath(u"program"_s)), before);
}

QTEST_MAIN(UpdatesTest)
#include "tst_updates.moc"
