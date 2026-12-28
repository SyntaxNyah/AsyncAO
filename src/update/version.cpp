// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "update/version.h"

#include <algorithm>

namespace ao::update {

namespace {

constexpr qsizetype longestVersion = 128;

bool isDigits(QStringView text)
{
    return !text.isEmpty() && std::ranges::all_of(text, [](QChar c) { return c >= u'0' && c <= u'9'; });
}

bool isIdentifier(QStringView text)
{
    return !text.isEmpty() && std::ranges::all_of(text, [](QChar c) {
        return c == u'-' || (c >= u'0' && c <= u'9') || (c >= u'a' && c <= u'z') || (c >= u'A' && c <= u'Z');
    });
}

bool areIdentifiers(QStringView text)
{
    return std::ranges::all_of(text.split(u'.'), isIdentifier);
}

QStringView withoutLeadingZeros(QStringView digits)
{
    while (digits.size() > 1 && digits.front() == u'0') {
        digits = digits.sliced(1);
    }
    return digits;
}

// Numbers are below words and compare by value, however long they are.
std::strong_ordering compareIdentifiers(QStringView a, QStringView b)
{
    const bool aIsNumber = isDigits(a);
    const bool bIsNumber = isDigits(b);
    if (aIsNumber != bIsNumber) {
        return aIsNumber ? std::strong_ordering::less : std::strong_ordering::greater;
    }
    if (aIsNumber) {
        a = withoutLeadingZeros(a);
        b = withoutLeadingZeros(b);
        if (a.size() != b.size()) {
            return a.size() <=> b.size();
        }
    }
    return a.compare(b) <=> 0;
}

} // namespace

std::optional<Version> parseVersion(QStringView text)
{
    if (text.size() > longestVersion) {
        return std::nullopt;
    }
    if (text.startsWith(u'v') || text.startsWith(u'V')) {
        text = text.sliced(1);
    }
    if (const qsizetype plus = text.indexOf(u'+'); plus >= 0) {
        if (!areIdentifiers(text.sliced(plus + 1))) {
            return std::nullopt;
        }
        text = text.first(plus);
    }
    Version version;
    if (const qsizetype dash = text.indexOf(u'-'); dash >= 0) {
        const QStringView prerelease = text.sliced(dash + 1);
        if (!areIdentifiers(prerelease)) {
            return std::nullopt;
        }
        const QList<QStringView> identifiers = prerelease.split(u'.');
        for (const QStringView identifier : identifiers) {
            version.prerelease.append(identifier.toString());
        }
        text = text.first(dash);
    }
    const QList<QStringView> parts = text.split(u'.');
    if (parts.size() != std::ssize(version.core)) {
        return std::nullopt;
    }
    for (std::size_t i = 0; i < version.core.size(); ++i) {
        const QStringView part = parts.at(static_cast<qsizetype>(i));
        bool fits = false;
        version.core.at(i) = part.toULongLong(&fits);
        if (!isDigits(part) || !fits) {
            return std::nullopt;
        }
    }
    return version;
}

std::strong_ordering operator<=>(const Version &a, const Version &b)
{
    if (const auto core = a.core <=> b.core; core != 0) {
        return core;
    }
    // A pre-release comes before the release it leads up to.
    if (a.prerelease.isEmpty() || b.prerelease.isEmpty()) {
        return a.prerelease.isEmpty() <=> b.prerelease.isEmpty();
    }
    const qsizetype shared = std::min(a.prerelease.size(), b.prerelease.size());
    for (qsizetype i = 0; i < shared; ++i) {
        if (const auto order = compareIdentifiers(a.prerelease.at(i), b.prerelease.at(i)); order != 0) {
            return order;
        }
    }
    return a.prerelease.size() <=> b.prerelease.size();
}

} // namespace ao::update
