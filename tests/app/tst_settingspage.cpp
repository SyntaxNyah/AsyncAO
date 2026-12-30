// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/accountspage.h"
#include "app/extrahosts.h"
#include "app/media.h"
#include "app/proxysettings.h"
#include "app/settingspage.h"
#include "input.h"
#include "stubs.h"
#include "ui/theme.h"

#include <QDir>
#include <QFile>
#include <QQuickWindow>
#include <QTemporaryDir>
#include <QTest>

#include <memory>

using namespace Qt::StringLiterals;
using ao::config::Settings;
using ao::network::ProxyMode;
using ao::passwords::BackendStatus;
using ao::passwords::PasswordBackend;
using ao::passwords::PasswordStore;
using ao::ui::Screen;

namespace {

// Answers at once, so that the tests need not wait.
class TestBackend : public PasswordBackend
{
public:
    explicit TestBackend(BackendStatus status) : m_status(status) { }

    void read(const QString & /*key*/, Answer answer) override { answer(m_status, u"saved"_s); }
    void write(const QString & /*key*/, const QString & /*password*/, Answer answer) override { answer(m_status, {}); }
    void remove(const QString & /*key*/, Answer answer) override { answer(m_status, {}); }

private:
    BackendStatus m_status;
};

} // namespace

class SettingsPageTest : public QObject
{
    Q_OBJECT

private Q_SLOTS:
    void init();
    void cleanup();

    void onlyAManualProxyHasAnAddress();
    void editingChangesTheSettings();
    void anUnusableAddressIsNotSaved_data();
    void anUnusableAddressIsNotSaved();
    void aMasterServerNeedsAWebAddress();
    void thePasswordOnlyGoesToThePasswordStore();
    void withoutAPasswordStoreThePageSaysSo();
    void aProxyWithoutAUserNeedsNoPassword_data();
    void aProxyWithoutAUserNeedsNoPassword();
    void aProxyWithAUserWaitsForItsPassword_data();
    void aProxyWithAUserWaitsForItsPassword();
    void nobodyIsCalledWhenTheContextIsGone();
    void checkboxesTurnTheirSettingOnAndOff();
    void foldersCanBeAddedAndRemoved();
    void extraHostsCanBeAddedAndMoved();
    void theSearchFindsSettings();
    void rememberedLoginsCanBeChanged();
    void aLoginCanGetAUsername();
    void loginsCanBeForgotten();
    void theProxyPasswordCanBeForgotten();
    void aMissingDeviceStaysChosen();
    void theThemeGetsNothingTyped();
    void anEmptyThemeWorks();

private:
    void open(BackendStatus passwordStatus);
    void type(const QString &id, const QString &text);
    void click(const QString &id);

    std::unique_ptr<QTemporaryDir> m_folder;
    std::unique_ptr<Settings> m_settings;
    std::unique_ptr<PasswordStore> m_passwords;
    std::unique_ptr<QQuickWindow> m_window;
    // Belongs to the window.
    Screen *m_screen = nullptr;
};

void SettingsPageTest::init()
{
    m_folder = std::make_unique<QTemporaryDir>();
    m_settings = std::make_unique<Settings>(m_folder->filePath(u"settings.json"_s));
    m_settings->proxyMode.set(ProxyMode::Manual);
    m_settings->settingsTab.set(u"network"_s);
    open(BackendStatus::Done);
}

void SettingsPageTest::cleanup()
{
    m_window.reset();
    m_passwords.reset();
    m_settings.reset();
}

void SettingsPageTest::open(BackendStatus passwordStatus)
{
    m_window.reset();
    m_passwords = std::make_unique<PasswordStore>(std::make_unique<TestBackend>(passwordStatus));
    const auto theme = ao::ui::loadTheme(u":/themes/default"_s);
    QVERIFY2(theme.has_value(), theme.has_value() ? "" : qPrintable(theme.error().message));

    constexpr QSize windowSize(900, 600);
    m_window = std::make_unique<QQuickWindow>();
    m_window->resize(windowSize);
    m_screen = new Screen(*theme, u"settings"_s, {}, m_window->contentItem());
    m_screen->setSize(windowSize);
    new ao::app::SettingsPage(*m_screen, *m_settings, *m_passwords);
    new ao::app::AccountsPage(*m_screen, *m_settings, *m_passwords);
    m_window->show();
    m_window->requestActivate();
    QVERIFY(QTest::qWaitForWindowActive(m_window.get()));
    m_screen->ensurePolished();
}

void SettingsPageTest::type(const QString &id, const QString &text)
{
    (void)m_window->grabWindow();
    const auto *item = m_screen->item(id);
    QTest::mouseClick(m_window.get(), Qt::LeftButton, {}, item->mapToScene(item->boundingRect().center()).toPoint());
    QTest::keySequence(m_window.get(), QKeySequence::SelectAll);
    for (const QChar letter : text) {
        QTest::keyClick(m_window.get(), letter.toLatin1());
        m_screen->ensurePolished();
    }
}

void SettingsPageTest::click(const QString &id)
{
    (void)m_window->grabWindow();
    const auto *item = m_screen->item(id);
    QVERIFY2(item != nullptr, qPrintable(id));
    QTest::mouseClick(m_window.get(), Qt::LeftButton, {}, item->mapToScene(item->boundingRect().center()).toPoint());
    m_screen->ensurePolished();
}

void SettingsPageTest::rememberedLoginsCanBeChanged()
{
    ao::app::Accounts accounts(*m_settings, *m_passwords);
    const QUrl first(u"wss://one.test"_s);
    const QUrl second(u"ws://two.test:27016"_s);
    m_settings->settingsTab.set(u"accounts"_s);
    m_screen->ensurePolished();
    QVERIFY(m_screen->item(u"accounts-none"_s) != nullptr);
    accounts.remember({.name = u"One"_s, .url = first}, {.username = u"nick"_s, .password = u"1"_s});
    accounts.remember({.name = u"Two"_s, .url = second}, {.username = u"root"_s, .password = u"2"_s});

    click(u"account-1-automatic"_s);
    QVERIFY(accounts.find(second)->isAutomatic);
    QVERIFY(!accounts.find(first)->isAutomatic);

    click(u"account-1-change"_s);
    type(u"account-password"_s, u"new"_s);
    click(u"account-save"_s);

    QCOMPARE(accounts.login(second)->username, u"root"_s);
    QCOMPARE(accounts.login(second)->password, u"new"_s);
    QCOMPARE(accounts.login(first)->password, u"1"_s);
    QVERIFY(accounts.find(second)->isAutomatic);
    QVERIFY(m_screen->item(u"account-password"_s) == nullptr);
    // What is typed is only for the fields.
    QCOMPARE(m_screen->model().texts.value(u"accounts.password"_s), QString());
    QCOMPARE(m_screen->model().fields.value(u"accounts.password"_s), QString());
}

void SettingsPageTest::aLoginCanGetAUsername()
{
    ao::app::Accounts accounts(*m_settings, *m_passwords);
    const QUrl url(u"wss://one.test"_s);
    accounts.remember({.name = u"One"_s, .url = url, .isAutomatic = true}, {.username = {}, .password = u"1"_s});
    m_settings->settingsTab.set(u"accounts"_s);
    const auto method = [this] { return m_screen->model().texts.value(u"accounts.method"_s); };
    const auto choose = [this](Qt::Key direction) {
        click(u"account-method"_s);
        QTest::keyClick(m_window.get(), direction);
        QTest::keyClick(m_window.get(), Qt::Key_Return);
        m_screen->ensurePolished();
    };
    click(u"account-0-change"_s);
    QCOMPARE(method(), u"password"_s);
    QVERIFY(m_screen->item(u"account-username"_s) == nullptr);

    choose(Qt::Key_Down);
    // It needs one now.
    click(u"account-save"_s);
    QVERIFY(m_screen->item(u"account-username"_s) != nullptr);
    type(u"account-username"_s, u"nick"_s);
    click(u"account-save"_s);
    QCOMPARE(accounts.login(url)->username, u"nick"_s);
    QCOMPARE(accounts.login(url)->password, u"1"_s);
    QVERIFY(accounts.find(url)->isAutomatic);

    click(u"account-0-change"_s);
    QCOMPARE(method(), u"basic"_s);
    choose(Qt::Key_Up);
    click(u"account-save"_s);
    QCOMPARE(accounts.login(url)->username, QString());
    QCOMPARE(accounts.login(url)->password, u"1"_s);
}

void SettingsPageTest::loginsCanBeForgotten()
{
    ao::app::Accounts accounts(*m_settings, *m_passwords);
    const QUrl first(u"wss://one.test"_s);
    const QUrl second(u"wss://two.test"_s);
    accounts.remember({.name = u"One"_s, .url = first}, {.username = {}, .password = u"1"_s});
    accounts.remember({.name = u"Two"_s, .url = second}, {.username = {}, .password = u"2"_s});
    m_settings->settingsTab.set(u"accounts"_s);
    click(u"account-0-change"_s);

    click(u"account-0-forget"_s);

    QCOMPARE(accounts.all().size(), 1);
    QVERIFY(accounts.find(second).has_value());
    QCOMPARE(accounts.login(first)->password, QString());
    QCOMPARE(accounts.login(second)->password, u"2"_s);
    QVERIFY(m_screen->item(u"account-password"_s) == nullptr);
}

void SettingsPageTest::theProxyPasswordCanBeForgotten()
{
    m_settings->settingsTab.set(u"accounts"_s);
    QCOMPARE(m_passwords->password(ao::app::proxyPasswordKey()), u"saved"_s);

    click(u"account-proxy-forget"_s);

    QCOMPARE(m_passwords->password(ao::app::proxyPasswordKey()), QString());
    QVERIFY(m_screen->item(u"account-proxy-none"_s) != nullptr);
}

void SettingsPageTest::onlyAManualProxyHasAnAddress()
{
    QVERIFY(m_screen->item(u"proxy-address"_s) != nullptr);

    Q_EMIT m_screen->valueEdited(u"network.proxy.mode"_s, typed(u"Direct"_s));
    m_screen->ensurePolished();
    QVERIFY(m_screen->item(u"proxy-address"_s) == nullptr);
    QCOMPARE(m_settings->proxyMode(), ProxyMode::Direct);

    m_settings->proxyMode.set(ProxyMode::Manual);
    m_screen->ensurePolished();
    QVERIFY(m_screen->item(u"proxy-address"_s) != nullptr);
}

void SettingsPageTest::editingChangesTheSettings()
{
    type(u"proxy-address"_s, u"proxy.lan:8080"_s);
    type(u"proxy-user"_s, u"nick"_s);

    QCOMPARE(m_settings->proxyAddress(), u"proxy.lan:8080"_s);
    QCOMPARE(m_settings->proxyUser(), u"nick"_s);
    QVERIFY(m_screen->item(u"proxy-problem"_s) == nullptr);
}

void SettingsPageTest::anUnusableAddressIsNotSaved_data()
{
    QTest::addColumn<QString>("address");
    QTest::newRow("scheme") << u"ftp://proxy.lan"_s;
    QTest::newRow("login") << u"http://nick:1234@proxy.lan"_s;
}

void SettingsPageTest::anUnusableAddressIsNotSaved()
{
    QFETCH(QString, address);

    type(u"proxy-address"_s, address);

    QVERIFY(m_screen->item(u"proxy-problem"_s) != nullptr);
    QCOMPARE(m_settings->proxyAddress(), QString());
    // The player can go on and correct it.
    QCOMPARE(m_window->activeFocusItem()->property("text").toString(), address);
}

void SettingsPageTest::aMasterServerNeedsAWebAddress()
{
    type(u"server-list-address"_s, u"list.test"_s);
    m_screen->ensurePolished();
    QVERIFY(m_screen->item(u"server-list-wrong"_s) != nullptr);

    type(u"server-list-address"_s, u"https://list.test"_s);
    m_screen->ensurePolished();
    QVERIFY(m_screen->item(u"server-list-wrong"_s) == nullptr);
    QCOMPARE(m_settings->serverListAddress(), u"https://list.test"_s);
}

void SettingsPageTest::thePasswordOnlyGoesToThePasswordStore()
{
    const QString key = u"network/proxy/password"_s;
    QCOMPARE(m_passwords->password(key), u"saved"_s);

    type(u"proxy-password"_s, u"secret"_s);

    QCOMPARE(m_passwords->password(key), u"secret"_s);
    m_window.reset();
    m_settings.reset();
    QFile file(m_folder->filePath(u"settings.json"_s));
    QVERIFY(file.open(QIODevice::ReadOnly));
    QVERIFY(!file.readAll().contains("secret"));
}

void SettingsPageTest::withoutAPasswordStoreThePageSaysSo()
{
    QVERIFY(m_screen->item(u"password-forgotten"_s) == nullptr);

    open(BackendStatus::Failed);

    QVERIFY(m_screen->item(u"password-forgotten"_s) != nullptr);
}

void SettingsPageTest::aProxyWithoutAUserNeedsNoPassword_data()
{
    QTest::addColumn<ProxyMode>("mode");
    QTest::newRow("system") << ProxyMode::System;
    QTest::newRow("direct") << ProxyMode::Direct;
    QTest::newRow("manual") << ProxyMode::Manual;
}

void SettingsPageTest::aProxyWithoutAUserNeedsNoPassword()
{
    QFETCH(ProxyMode, mode);
    auto backend = std::make_unique<ao::app::stubs::PasswordStub>();
    PasswordStore passwords(std::move(backend));
    m_settings->proxyMode.set(mode);
    m_settings->proxyAddress.set(u"proxy.lan:8080"_s);
    m_settings->proxyBypass.set(u"localhost"_s);
    int calls = 0;

    ao::app::withProxySettings(*m_settings, passwords, this, [&](const ao::network::ProxySettings &proxy) {
        ++calls;
        QCOMPARE(proxy.mode, mode);
        QCOMPARE(proxy.address, u"proxy.lan:8080"_s);
        QCOMPARE(proxy.bypass, u"localhost"_s);
        QCOMPARE(proxy.login.password, QString());
    });

    QCOMPARE(calls, 1);
}

void SettingsPageTest::aProxyWithAUserWaitsForItsPassword_data()
{
    QTest::addColumn<QString>("stored");
    QTest::newRow("saved") << u"secret"_s;
    QTest::newRow("nothing saved") << QString();
}

void SettingsPageTest::aProxyWithAUserWaitsForItsPassword()
{
    QFETCH(QString, stored);
    auto backend = std::make_unique<ao::app::stubs::PasswordStub>();
    auto *stub = backend.get();
    PasswordStore passwords(std::move(backend));
    m_settings->proxyUser.set(u"nick"_s);
    QList<ao::network::ProxyLogin> logins;

    ao::app::withProxySettings(*m_settings, passwords, this,
                               [&](const ao::network::ProxySettings &proxy) { logins.append(proxy.login); });
    QVERIFY(stub->isWaiting(u"network/proxy/password"_s));
    QVERIFY(logins.isEmpty());

    stub->answer(u"network/proxy/password"_s, stored);

    QCOMPARE(logins.size(), 1);
    QCOMPARE(logins.constFirst().user, u"nick"_s);
    QCOMPARE(logins.constFirst().password, stored);
    // Once is enough, also when the password changes later.
    passwords.set(u"network/proxy/password"_s, u"other"_s);
    QCOMPARE(logins.size(), 1);
}

void SettingsPageTest::nobodyIsCalledWhenTheContextIsGone()
{
    auto backend = std::make_unique<ao::app::stubs::PasswordStub>();
    auto *stub = backend.get();
    PasswordStore passwords(std::move(backend));
    m_settings->proxyUser.set(u"nick"_s);
    auto context = std::make_unique<QObject>();
    int calls = 0;
    ao::app::withProxySettings(*m_settings, passwords, context.get(),
                               [&](const ao::network::ProxySettings &) { ++calls; });

    context.reset();
    stub->answer(u"network/proxy/password"_s, u"secret"_s);

    QCOMPARE(calls, 0);
}

void SettingsPageTest::checkboxesTurnTheirSettingOnAndOff()
{
    Q_EMIT m_screen->actionRequested(written(u"settings.tab(general)"_s));
    m_screen->ensurePolished();
    QVERIFY(m_screen->item(u"proxy-mode"_s) == nullptr);
    QCOMPARE(m_screen->model().texts.value(u"settings.tab.network"_s), QString());
    QVERIFY(!m_settings->discordPresence());
    QVERIFY(m_screen->item(u"discord-server"_s) == nullptr);

    type(u"discord-presence"_s, {});
    m_screen->ensurePolished();
    QVERIFY(m_settings->discordPresence());
    QVERIFY(m_screen->item(u"discord-server"_s) != nullptr);

    type(u"discord-presence"_s, {});
    m_screen->ensurePolished();
    QVERIFY(!m_settings->discordPresence());
    QVERIFY(m_screen->item(u"discord-server"_s) == nullptr);
}

void SettingsPageTest::theSearchFindsSettings()
{
    type(u"settings-search"_s, u"BLIPS spaces"_s);
    m_screen->ensurePolished();
    // From another part than the one that is open.
    QVERIFY(m_screen->item(u"audio-blips-on-spaces"_s) != nullptr);
    QVERIFY(m_screen->item(u"proxy-mode"_s) == nullptr);
    QVERIFY(m_screen->item(u"audio-device"_s) == nullptr);
    Q_EMIT m_screen->actionRequested(written(u"settings.tab(network)"_s));
    m_screen->ensurePolished();
    QVERIFY(m_screen->item(u"proxy-mode"_s) != nullptr);
    QVERIFY(m_screen->item(u"audio-blips-on-spaces"_s) == nullptr);
}

void SettingsPageTest::aMissingDeviceStaysChosen()
{
    m_settings->audioDevice.set(u"gone"_s);
    m_settings->settingsTab.set(u"audio"_s);
    const auto isMissing = [this] {
        const QList<ao::ui::Model::Entry> devices = m_screen->model().lists.value(u"audio.devices"_s);
        return !devices.isEmpty() && devices.constFirst().value(u"id"_s) == u"gone";
    };
    QVERIFY(isMissing());
    QCOMPARE(m_screen->model().texts.value(u"audio.device"_s), u"gone"_s);
    m_settings->audioDevice.set(QString());
    QVERIFY(!isMissing());
}

void SettingsPageTest::foldersCanBeAddedAndRemoved()
{
    m_settings->settingsTab.set(u"assets"_s);
    m_screen->ensurePolished();
    const QString first = m_folder->path();
    const QString second = m_folder->filePath(u"base"_s);
    QVERIFY(QDir().mkpath(second));
    const auto add = [this](const QString &path) {
        Q_EMIT m_screen->valueEdited(u"media.folder"_s, typed(path));
        Q_EMIT m_screen->actionRequested(written(u"media.folder.add"_s));
    };

    add(first);
    // Windows puts a copied path in quotes.
    add(u'"' + QDir::toNativeSeparators(second) + u'"');
    QCOMPARE(m_settings->mediaFolders(), (QStringList{first, second}));
    QCOMPARE(shownIn(m_screen->model(), u"media.folder"_s), QString());

    add(second);
    add(u"base"_s);
    add(m_folder->filePath(u"missing"_s));
    QCOMPARE(m_settings->mediaFolders().size(), 2);

    Q_EMIT m_screen->actionRequested(written(u"media.folder.remove(0)"_s));
    QCOMPARE(m_settings->mediaFolders(), QStringList{second});
    QCOMPARE(m_screen->model().lists.value(u"media.folders"_s).size(), 1);
}

void SettingsPageTest::extraHostsCanBeAddedAndMoved()
{
    ao::app::Media media(*m_settings, *m_passwords, {}, QString());
    new ao::app::ExtraHosts(*m_screen, *m_settings, media);
    m_settings->settingsTab.set(u"assets"_s);
    m_screen->ensurePolished();
    const auto text = [this](const QString &name) { return shownIn(m_screen->model(), name); };
    const auto add = [this](const QString &address) {
        Q_EMIT m_screen->valueEdited(u"media.host"_s, typed(address));
        m_screen->ensurePolished();
        Q_EMIT m_screen->actionRequested(written(u"media.host.add"_s));
        m_screen->ensurePolished();
    };
    const auto hosts = [this](const QString &server) { return m_settings->extraHosts().value(server).toStringList(); };

    // Nothing to add them to.
    add(u"https://a.example"_s);
    QVERIFY(m_settings->extraHosts().isEmpty());

    media.useServer(QUrl(u"https://first.example/base/"_s), u"First"_s);
    media.useServer(QUrl(u"https://second.example/base/"_s), u"Second"_s);
    const QString second = u"https://second.example/base/"_s;
    QCOMPARE(text(u"media.hosts.server"_s), second);
    add(u" https://a.example/files?x=1#y "_s);
    add(u"http://b.example"_s);
    QCOMPARE(hosts(second), (QStringList{u"https://a.example/files/"_s, u"http://b.example/"_s}));
    QCOMPARE(text(u"media.host"_s), QString());
    add(second);
    QCOMPARE(text(u"media.host.problem"_s), u"known"_s);
    add(u"ftp://c.example/"_s);
    QCOMPARE(text(u"media.host.problem"_s), u"address"_s);
    QCOMPARE(hosts(second).size(), 2);

    Q_EMIT m_screen->actionRequested(written(u"media.host.up(1)"_s));
    Q_EMIT m_screen->actionRequested(written(u"media.host.up(0)"_s));
    QCOMPARE(hosts(second), (QStringList{u"http://b.example/"_s, u"https://a.example/files/"_s}));
    Q_EMIT m_screen->valueEdited(u"media.hosts.server"_s, typed(u"https://first.example/base/"_s));
    QVERIFY(m_screen->model().lists.value(u"media.hosts"_s).isEmpty());
    Q_EMIT m_screen->valueEdited(u"media.hosts.server"_s, typed(second));
    Q_EMIT m_screen->actionRequested(written(u"media.host.remove(0)"_s));
    Q_EMIT m_screen->actionRequested(written(u"media.host.remove(0)"_s));
    QVERIFY(m_settings->extraHosts().isEmpty());
}

void SettingsPageTest::theThemeGetsNothingTyped()
{
    typeEverywhere(*m_screen);
    QCOMPARE(readableIn(m_screen->model()), QStringList());
}

void SettingsPageTest::anEmptyThemeWorks()
{
    const QTemporaryDir folder;
    const auto theme = ao::app::stubs::emptyTheme(folder, u"settings"_s);
    QVERIFY2(theme.has_value(), theme.has_value() ? "" : qPrintable(theme.error().message));
    m_window = std::make_unique<QQuickWindow>();
    auto *screen = new Screen(*theme, u"settings"_s, {}, m_window->contentItem());
    new ao::app::SettingsPage(*screen, *m_settings, *m_passwords);
    screen->setSize({800, 600});
    screen->ensurePolished();
    m_window->show();
    screen->forceActiveFocus();
    for (const Qt::Key key : {Qt::Key_Down, Qt::Key_Return, Qt::Key_Escape}) {
        QTest::keyClick(m_window.get(), key);
        screen->ensurePolished();
    }
    (void)m_window->grabWindow();
}

QTEST_MAIN(SettingsPageTest)
#include "tst_settingspage.moc"
