// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include <QString>
#include <QStringList>

#include <array>
#include <compare>
#include <optional>

namespace ao::update {

// MAJOR, MINOR and PATCH.
inline constexpr std::size_t coreParts = 3;

// A semantic version. Build metadata is dropped, because it does not order versions.
struct Version
{
    std::array<quint64, coreParts> core{};
    QStringList prerelease;

    [[nodiscard]] bool isPrerelease() const { return !prerelease.isEmpty(); }
    bool operator==(const Version &) const = default;
};

// MAJOR.MINOR.PATCH with an optional v in front; nothing for any other text.
[[nodiscard]] std::optional<Version> parseVersion(QStringView text);

[[nodiscard]] std::strong_ordering operator<=>(const Version &a, const Version &b);

} // namespace ao::update
