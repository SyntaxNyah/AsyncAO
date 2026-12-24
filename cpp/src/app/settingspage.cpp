#include "app/settingspage.h"

#include "ui/condition.h"

#include <memory>

namespace ao::app {

using namespace Qt::StringLiterals;

namespace {

constexpr QChar keySeparator = u'/';
constexpr QChar nameSeparator = u'.';

QString proxyPasswordKey()
{
    return u"network/proxy/password"_s;
}

QString nameOf(QString key)
{
    return key.replace(keySeparator, nameSeparator);
}

network::ProxySettings proxySettingsNow(const config::Settings &settings, const passwords::PasswordStore &passwords)
{
    return {.mode = settings.proxyMode(),
            .address = settings.proxyAddress(),
            .bypass = settings.proxyBypass(),
            .login = {.user = settings.proxyUser(), .password = passwords.password(proxyPasswordKey())}};
}

// Its checkbox gives "true" or nothing.
bool isYesOrNo(const config::Settings &settings, const QString &key)
{
    return settings.value(key).typeId() == QMetaType::Bool;
}

// Why no server can be reached through this address; empty when nothing is wrong.
QString problemWith(const QString &proxyAddress)
{
    const auto proxy = network::manualProxy(proxyAddress, {});
    return proxy ? QString() : proxy.error();
}

} // namespace

void withProxySettings(config::Settings &settings, passwords::PasswordStore &passwords, QObject *context,
                       const std::function<void(const network::ProxySettings &)> &use)
{
    passwords.read(proxyPasswordKey());
    const bool needsPassword = settings.proxyMode() == network::ProxyMode::Manual && !settings.proxyUser().isEmpty();
    if (!needsPassword || passwords.isKnown(proxyPasswordKey())) {
        use(proxySettingsNow(settings, passwords));
        return;
    }
    const auto connection = std::make_shared<QMetaObject::Connection>();
    *connection = QObject::connect(&passwords, &passwords::PasswordStore::changed, context,
                                   [&settings, &passwords, use, connection] {
                                       if (passwords.isKnown(proxyPasswordKey())) {
                                           QObject::disconnect(*connection);
                                           use(proxySettingsNow(settings, passwords));
                                       }
                                   });
}

SettingsPage::SettingsPage(ui::Screen &screen, config::Settings &settings, passwords::PasswordStore &passwords)
    : QObject(&screen), m_screen(screen), m_settings(settings), m_passwords(passwords),
      m_proxyAddress(settings.proxyAddress())
{
    handleValues();
    connect(&m_settings, &config::Settings::valueChanged, this, &SettingsPage::show);
    connect(&m_passwords, &passwords::PasswordStore::changed, this, &SettingsPage::show);
    m_passwords.read(proxyPasswordKey());
    show();
}

void SettingsPage::handleValues()
{
    const QStringList keys = m_settings.keys();
    for (const QString &key : keys) {
        m_handlers.onValue(nameOf(key), [this, key, isCheckbox = isYesOrNo(m_settings, key)](const QString &value) {
            m_settings.setValue(key, isCheckbox ? QVariant(ui::isTrue(value)) : QVariant(value));
        });
    }
    m_handlers.onAction(nameOf(m_settings.settingsTab.key()),
                        [this](const QString &tab) { m_settings.settingsTab.set(tab); });
    m_handlers.onValue(nameOf(m_settings.proxyAddress.key()),
                       [this](const QString &address) { editProxyAddress(address); });
    m_handlers.onValue(nameOf(proxyPasswordKey()),
                       [this](const QString &password) { m_passwords.set(proxyPasswordKey(), password); });
}

void SettingsPage::editProxyAddress(const QString &address)
{
    m_proxyAddress = address;
    // What cannot be used is not saved, because a login typed into it would be saved as well.
    m_settings.proxyAddress.set(problemWith(address).isEmpty() ? address : QString());
    show();
}

void SettingsPage::show()
{
    const QStringList keys = m_settings.keys();
    for (const QString &key : keys) {
        m_screen.setValue(nameOf(key), m_settings.value(key).toString());
    }
    m_screen.setValue(nameOf(m_settings.proxyAddress.key()), m_proxyAddress);
    const auto showTab = [this](bool isOn) {
        m_screen.setValue(nameOf(m_settings.settingsTab.key()) + nameSeparator + m_shownTab, ui::flag(isOn));
    };
    showTab(false);
    m_shownTab = m_settings.settingsTab();
    showTab(true);
    m_screen.setValue(u"network.proxy.problem"_s, problemWith(m_proxyAddress));

    const bool isStored = m_passwords.storage(proxyPasswordKey()) == passwords::PasswordStore::Storage::Stored;
    m_screen.setValue(nameOf(proxyPasswordKey()), m_passwords.password(proxyPasswordKey()));
    m_screen.setValue(u"network.proxy.password.forgotten"_s, ui::flag(!isStored));
}

} // namespace ao::app

#include "moc_settingspage.cpp"
