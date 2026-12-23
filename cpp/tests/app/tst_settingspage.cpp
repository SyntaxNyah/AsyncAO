#include "app/settingspage.h"
#include "ui/theme.h"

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

public:
    static void initMain() { qputenv("QT_QPA_PLATFORM", "offscreen"); }

private Q_SLOTS:
    void init();
    void cleanup();

    void onlyAManualProxyHasAnAddress();
    void editingChangesTheSettings();
    void anUnusableAddressIsNotSaved_data();
    void anUnusableAddressIsNotSaved();
    void thePasswordOnlyGoesToThePasswordStore();
    void withoutAPasswordStoreThePageSaysSo();

private:
    void open(BackendStatus passwordStatus);
    void type(const QString &id, const QString &text);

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
    const auto theme = ao::ui::loadTheme(u":/themes/settings"_s);
    QVERIFY2(theme.has_value(), theme.has_value() ? "" : qPrintable(theme.error().message));

    constexpr QSize windowSize(900, 600);
    m_window = std::make_unique<QQuickWindow>();
    m_window->resize(windowSize);
    m_screen = new Screen(*theme, u"settings"_s, {}, m_window->contentItem());
    m_screen->setSize(windowSize);
    new ao::app::SettingsPage(*m_screen, *m_settings, *m_passwords);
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

void SettingsPageTest::onlyAManualProxyHasAnAddress()
{
    QVERIFY(m_screen->item(u"proxy-address"_s) != nullptr);

    Q_EMIT m_screen->valueEdited(u"network.proxy.mode"_s, u"Direct"_s);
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

QTEST_MAIN(SettingsPageTest)
#include "tst_settingspage.moc"
