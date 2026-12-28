// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "ui/style.h"

#include <QQuickItem>

namespace ao::ui {

// What the program draws itself inside an element of the page. Its looks are those of the element.
class EmbeddedItem : public QQuickItem
{
    Q_OBJECT

public:
    using QQuickItem::QQuickItem;

    // Called before it is shown for the first time, and whenever the style is another one.
    virtual void applyStyle(const ComputedStyle &style) = 0;
};

} // namespace ao::ui
