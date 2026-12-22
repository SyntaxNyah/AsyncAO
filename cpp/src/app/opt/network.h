#pragma once

#include "config/jsonvalue.h"
#include "config/setting.h"
#include "network/proxy.h"

namespace ao::config {

template<> struct JsonValue<network::ProxySettings>
{
    [[nodiscard]] static QJsonValue write(const network::ProxySettings &proxy);
    [[nodiscard]] static std::optional<network::ProxySettings> read(const QJsonValue &json);
};

} // namespace ao::config

// All settings, one header for each tab of the settings page.
namespace ao::opt {

inline constexpr config::Setting<network::ProxySettings> networkProxy{QLatin1StringView("network.proxy")};

} // namespace ao::opt
