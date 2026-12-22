#pragma once

#include <QLatin1StringView>

#include <algorithm>
#include <array>
#include <string_view>

namespace ao::config {

// One setting: its name in the settings file, and what it is as long as the player has not changed it.
template<typename T> class Setting
{
public:
    using Default = T (*)();

    explicit constexpr Setting(
        QLatin1StringView name, Default makeDefault = [] { return T(); })
        : m_name(name), m_makeDefault(makeDefault)
    {
    }

    [[nodiscard]] constexpr QLatin1StringView name() const { return m_name; }
    [[nodiscard]] T defaultValue() const { return m_makeDefault(); }

private:
    // The names are literals, so they are always there.
    QLatin1StringView m_name;
    Default m_makeDefault;
};

// For a static_assert: two settings with one name would overwrite each other.
template<typename... T> [[nodiscard]] consteval bool haveDifferentNames(const Setting<T> &...settings)
{
    std::array names{std::string_view(settings.name().data(), static_cast<std::size_t>(settings.name().size()))...};
    std::ranges::sort(names);
    return std::ranges::adjacent_find(names) == names.end();
}

} // namespace ao::config
