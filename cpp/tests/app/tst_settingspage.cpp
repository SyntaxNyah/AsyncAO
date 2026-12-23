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
using ao::ui::Screen;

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
    void anUnusableAddressIsPointedOut();

private:
    std::unique_ptr<QTemporaryDir> m_folder;
    std::unique_ptr<Settings> m_settings;
    std::unique_ptr<QQuickWindow> m_window;
    // Belongs to the window.
    Screen *m_screen = nullptr;
};

void SettingsPageTest::init()
{
    m_folder = std::make_unique<QTemporaryDir>();
    m_settings = std::make_unique<Settings>(m_folder->filePath(u"settings.json"_s));
    const auto theme = ao::ui::loadTheme(u":/themes/settings"_s);
    QVERIFY2(theme.has_value(), theme.has_value() ? "" : qPrintable(theme.error().message));

    constexpr QSize windowSize(900, 600);
    m_window = std::make_unique<QQuickWindow>();
    m_window->resize(windowSize);
    m_screen = new Screen(*theme, u"settings"_s, ao::app::settingsModel(*m_settings), m_window->contentItem());
    m_screen->setSize(windowSize);
    ao::app::connectToSettings(*m_screen, *m_settings);
    m_window->show();
    m_window->requestActivate();
    QVERIFY(QTest::qWaitForWindowActive(m_window.get()));
    m_screen->ensurePolished();
}

void SettingsPageTest::cleanup()
{
    m_window.reset();
    m_settings.reset();
}

void SettingsPageTest::onlyAManualProxyHasAnAddress()
{
    QVERIFY(m_screen->item(u"proxy-address"_s) == nullptr);

    Q_EMIT m_screen->valueEdited(u"network.proxy.mode"_s, u"Manual"_s);
    m_screen->ensurePolished();
    QVERIFY(m_screen->item(u"proxy-address"_s) != nullptr);

    m_settings->proxyMode.set(ProxyMode::Direct);
    m_screen->ensurePolished();
    QVERIFY(m_screen->item(u"proxy-address"_s) == nullptr);
}

void SettingsPageTest::editingChangesTheSettings()
{
    m_settings->proxyMode.set(ProxyMode::Manual);
    m_screen->ensurePolished();
    (void)m_window->grabWindow();
    const auto *address = m_screen->item(u"proxy-address"_s);
    QTest::mouseClick(m_window.get(), Qt::LeftButton, {},
                      address->mapToScene(address->boundingRect().center()).toPoint());

    const QString typed = u"proxy.lan:8080"_s;
    for (const QChar letter : typed) {
        QTest::keyClick(m_window.get(), letter.toLatin1());
        m_screen->ensurePolished();
    }

    QCOMPARE(m_settings->proxyAddress(), typed);
}

void SettingsPageTest::anUnusableAddressIsPointedOut()
{
    m_settings->proxyMode.set(ProxyMode::Manual);
    m_settings->proxyAddress.set(u"ftp://proxy.lan"_s);
    m_screen->ensurePolished();
    QVERIFY(m_screen->item(u"proxy-problem"_s) != nullptr);

    m_settings->proxyAddress.set(u"proxy.lan:8080"_s);
    m_screen->ensurePolished();
    QVERIFY(m_screen->item(u"proxy-problem"_s) == nullptr);
}

QTEST_MAIN(SettingsPageTest)
#include "tst_settingspage.moc"
