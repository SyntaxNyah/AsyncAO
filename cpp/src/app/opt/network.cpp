#include "app/opt/network.h"

#include <QHash>
#include <QJsonObject>

namespace ao::config {

using namespace Qt::StringLiterals;
using network::ProxyMode;
using network::ProxySettings;

namespace {

const QHash<QString, ProxyMode> &modes()
{
    static const QHash<QString, ProxyMode> names{
        {u"system"_s, ProxyMode::System},
        {u"direct"_s, ProxyMode::Direct},
        {u"manual"_s, ProxyMode::Manual},
    };
    return names;
}

} // namespace

QJsonValue JsonValue<ProxySettings>::write(const ProxySettings &proxy)
{
    return QJsonObject{
        {u"mode"_s, modes().key(proxy.mode)}, {u"address"_s, proxy.address}, {u"bypass"_s, proxy.bypass}};
}

std::optional<ProxySettings> JsonValue<ProxySettings>::read(const QJsonValue &json)
{
    const auto mode = modes().constFind(json[u"mode"].toString());
    if (mode == modes().cend()) {
        return std::nullopt;
    }
    return ProxySettings{.mode = *mode, .address = json[u"address"].toString(), .bypass = json[u"bypass"].toString()};
}

} // namespace ao::config
