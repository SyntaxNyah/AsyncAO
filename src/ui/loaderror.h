// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include <QString>

namespace ao::ui {

struct LoadError
{
    QString file;
    int line = 0;
    QString message;
};

} // namespace ao::ui
