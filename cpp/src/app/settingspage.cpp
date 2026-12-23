#include "app/settingspage.h"

namespace ao::app {

using namespace Qt::StringLiterals;

namespace {

constexpr QChar keySeparator = u'/';
constexpr QChar nameSeparator = u'.';

QString nameOf(QString key)
{
    return key.replace(keySeparator, nameSeparator);
}

QString keyOf(QString name)
{
    return name.replace(nameSeparator, keySeparator);
}

// Why no server can be reached with these settings; empty when nothing is wrong. The system's own proxy only shows
// itself when connecting.
QString proxyProblem(const network::ProxySettings &proxy)
{
    if (proxy.mode != network::ProxyMode::Manual) {
        return {};
    }
    const auto result = network::manualProxy(proxy.address);
    return result ? QString() : result.error();
}

} // namespace

ui::Model settingsModel(const config::Settings &settings)
{
    ui::Model model;
    const QStringList keys = settings.keys();
    for (const QString &key : keys) {
        model.texts.insert(nameOf(key), settings.value(key).toString());
    }
    model.texts.insert(u"network.proxy.problem"_s, proxyProblem(settings.proxy()));
    return model;
}

void connectToSettings(ui::Screen &screen, config::Settings &settings)
{
    QObject::connect(&screen, &ui::Screen::valueEdited, &settings,
                     [&settings](const QString &name, const QString &value) { settings.setValue(keyOf(name), value); });
    QObject::connect(&settings, &config::Settings::valueChanged, &screen,
                     [&screen, &settings] { screen.setModel(settingsModel(settings)); });
}

} // namespace ao::app
