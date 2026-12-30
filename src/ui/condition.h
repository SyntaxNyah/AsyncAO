// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include <QString>
#include <QStringList>

#include <expected>
#include <functional>

namespace ao::ui {

// An if= attribute, such as "server.can_flip && !(ic.mode == 'shout' || ic.locked)". Nothing at all is true.
class Condition
{
public:
    // The error says what cannot be read.
    [[nodiscard]] static std::expected<Condition, QString> read(const QString &text);

    [[nodiscard]] bool isMet(const std::function<QString(const QString &name)> &valueOf) const;

private:
    QStringList m_pieces;
};

} // namespace ao::ui
