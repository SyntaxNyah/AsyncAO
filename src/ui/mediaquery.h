// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include <QSizeF>
#include <QString>

#include <functional>
#include <initializer_list>
#include <optional>
#include <vector>

namespace ao::ui {

// What a @media rule can ask about.
struct MediaEnvironment
{
    QSizeF viewport;
    bool isDark = false;
    bool prefersReducedMotion = false;
    bool operator==(const MediaEnvironment &) const = default;
};

// The condition of a @media or @supports rule: questions joined with "not", "and" and "or".
struct MediaQuery
{
    enum class Kind {
        Never,
        Always,
        Not,
        All,
        Any,
        // Questions about the environment, each a number to compare.
        Width,
        Height,
        Landscape,
        Dark,
        ReducedMotion,
    };
    enum class Comparison {
        Less,
        LessOrEqual,
        Equal,
        GreaterOrEqual,
        Greater,
    };

    Kind kind = Kind::Always;
    Comparison comparison = Comparison::Equal;
    double value = 0;
    std::vector<MediaQuery> parts;

    [[nodiscard]] bool matches(const MediaEnvironment &environment) const;
    [[nodiscard]] bool asksFor(std::initializer_list<Kind> kinds) const;
};

// The list after "@media"; without one that can be read, nothing.
[[nodiscard]] std::optional<MediaQuery> readMediaQuery(const QString &text);

// The condition of a @container rule, which can only ask about sizes.
[[nodiscard]] std::optional<MediaQuery> readContainerQuery(const QString &text);

// The condition after "@supports", given what a question in brackets or "selector()" says.
[[nodiscard]] std::optional<bool> readSupports(const QString &text,
                                               const std::function<bool(const QString &question)> &isSupported);

} // namespace ao::ui
