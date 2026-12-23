#include "app/settingspage.h"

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

QString keyOf(QString name)
{
    return name.replace(nameSeparator, keySeparator);
}

// Why no server can be reached through this address; empty when nothing is wrong.
QString problemWith(const QString &proxyAddress)
{
    const auto proxy = network::manualProxy(proxyAddress, {});
    return proxy ? QString() : proxy.error();
}

} // namespace

SettingsPage::SettingsPage(ui::Screen &screen, config::Settings &settings, passwords::PasswordStore &passwords)
    : QObject(&screen), m_screen(screen), m_settings(settings), m_passwords(passwords),
      m_proxyAddress(settings.proxyAddress())
{
    connect(&m_screen, &ui::Screen::valueEdited, this, &SettingsPage::edit);
    connect(&m_settings, &config::Settings::valueChanged, this, &SettingsPage::show);
    connect(&m_passwords, &passwords::PasswordStore::changed, this, &SettingsPage::show);
    m_passwords.read(proxyPasswordKey());
    show();
}

void SettingsPage::edit(const QString &name, const QString &value)
{
    const QString key = keyOf(name);
    if (key == proxyPasswordKey()) {
        m_passwords.set(key, value);
    } else if (key == m_settings.proxyAddress.key()) {
        editProxyAddress(value);
    } else {
        m_settings.setValue(key, value);
    }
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
    m_screen.setValue(u"network.proxy.problem"_s, problemWith(m_proxyAddress));

    const bool isStored = m_passwords.storage(proxyPasswordKey()) == passwords::PasswordStore::Storage::Stored;
    m_screen.setValue(nameOf(proxyPasswordKey()), m_passwords.password(proxyPasswordKey()));
    m_screen.setValue(u"network.proxy.password.forgotten"_s, isStored ? QString() : u"true"_s);
}

} // namespace ao::app

#include "moc_settingspage.cpp"
