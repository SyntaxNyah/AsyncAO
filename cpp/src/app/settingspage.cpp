#include "app/settingspage.h"

#include "network/serverlist.h"
#include "ui/condition.h"

#include <QAudioDevice>
#include <QDir>
#include <QFileInfo>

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
    m_handlers.onAction(nameOf(m_settings.settingsTab.key()), [this](const QString &tab) {
        m_search.clear();
        m_settings.settingsTab.set(tab);
        show();
    });
    m_handlers.onValue(u"media.folder"_s, [this](const QString &path) {
        m_folder = path;
        show();
    });
    // The dialog can start somewhere else, but what it gives is added like a path that was typed in.
    m_handlers.onAction(u"media.folder.browse"_s, [this](const QString &) { m_folderDialog.open(m_screen.window()); });
    connect(&m_folderDialog, &PathDialog::chosen, this, [this](const QString &folder) {
        m_folder = folder;
        addFolder();
        show();
    });
    handleSearch(m_handlers, m_screen,
                 {.value = u"settings.search"_s, .clear = u"settings.search.clear"_s, .id = u"settings-search"_s},
                 [this](const QString &text) {
                     m_search = text;
                     show();
                 });
    m_handlers.onAction(u"media.folder.add"_s, [this](const QString &) { addFolder(); });
    m_handlers.onAction(u"media.folder.remove"_s, [this](const QString &number) {
        QStringList folders = m_settings.mediaFolders();
        folders.remove(number.toInt());
        m_settings.mediaFolders.set(folders);
    });
    m_handlers.onValue(nameOf(m_settings.proxyAddress.key()),
                       [this](const QString &address) { editProxyAddress(address); });
    m_handlers.onValue(nameOf(proxyPasswordKey()),
                       [this](const QString &password) { m_passwords.set(proxyPasswordKey(), password); });
}

QString SettingsPage::newFolder() const
{
    // As Windows copies it, in quotes.
    const QString path = QDir::cleanPath(QDir::fromNativeSeparators(m_folder.trimmed().remove(u'"')));
    const bool isNew
        = QDir::isAbsolutePath(path) && QFileInfo(path).isDir() && !m_settings.mediaFolders().contains(path);
    return isNew ? path : QString();
}

void SettingsPage::addFolder()
{
    if (const QString path = newFolder(); !path.isEmpty()) {
        m_folder.clear();
        m_settings.mediaFolders.set(m_settings.mediaFolders() + QStringList{path});
    }
}

void SettingsPage::showFolders()
{
    const QStringList folders = m_settings.mediaFolders();
    QList<ui::Model::Entry> entries;
    for (const QString &folder : folders) {
        entries.append({{u"id"_s, QString::number(entries.size())},
                        {u"path"_s, QDir::toNativeSeparators(folder)},
                        {u"missing"_s, ui::flag(!QFileInfo(folder).isDir())}});
    }
    // The screen has other pages with values of their own.
    ui::Model model = m_screen.model();
    model.lists.insert(u"media.folders"_s, entries);
    model.texts.insert(u"media.folders.none"_s, ui::flag(entries.isEmpty()));
    model.texts.insert(u"media.folder"_s, m_folder);
    model.texts.insert(u"media.folder.browsable"_s, ui::flag(PathDialog::isAvailable()));
    model.texts.insert(u"media.folder.unusable"_s, ui::flag(newFolder().isEmpty()));
    m_screen.setModel(model);
}

void SettingsPage::showDevices()
{
    if (m_devices == nullptr) {
        if (m_settings.settingsTab() != u"audio" && m_search.isEmpty()) {
            return;
        }
        m_devices = std::make_unique<QMediaDevices>();
        connect(m_devices.get(), &QMediaDevices::audioOutputsChanged, this, &SettingsPage::show);
    }
    QList<ui::Model::Entry> entries;
    bool isThere = m_settings.audioDevice().isEmpty();
    const QList<QAudioDevice> devices = QMediaDevices::audioOutputs();
    for (const QAudioDevice &device : devices) {
        const QString id = QString::fromUtf8(device.id());
        entries.append(ui::Model::Entry{{u"id"_s, id}, {u"name"_s, device.description()}});
        isThere = isThere || id == m_settings.audioDevice();
    }
    ui::Model model = m_screen.model();
    model.lists.insert(u"audio.devices"_s, entries);
    model.texts.insert(u"audio.device.missing"_s, ui::flag(!isThere));
    m_screen.setModel(model);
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
    m_screen.setValue(u"settings.search"_s, m_search);
    showFolders();
    showDevices();
    const auto showTab = [this](bool isOn) {
        m_screen.setValue(nameOf(m_settings.settingsTab.key()) + nameSeparator + m_shownTab, ui::flag(isOn));
    };
    showTab(false);
    m_shownTab = m_settings.settingsTab();
    showTab(m_search.isEmpty());
    m_screen.setValue(u"network.proxy.problem"_s, problemWith(m_proxyAddress));

    const QString listAddress = m_settings.serverListAddress();
    m_screen.setValue(u"servers.listAddress.wrong"_s,
                      ui::flag(!listAddress.trimmed().isEmpty() && !network::serverListAddress(listAddress).isValid()));

    const bool isStored = m_passwords.storage(proxyPasswordKey()) == passwords::PasswordStore::Storage::Stored;
    m_screen.setValue(nameOf(proxyPasswordKey()), m_passwords.password(proxyPasswordKey()));
    m_screen.setValue(u"network.proxy.password.forgotten"_s, ui::flag(!isStored));
}

} // namespace ao::app

#include "moc_settingspage.cpp"
