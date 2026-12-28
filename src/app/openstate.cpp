// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/openstate.h"

#include "ui/flag.h"

namespace ao::app {

using namespace Qt::StringLiterals;

OpenState::OpenState(Handlers &handlers, const QString &of, QObject *parent) : QObject(parent), m_of(of)
{
    handlers.onAction(of + u".list"_s, [this](const QString &) { setOpen(!m_isOpen); });
}

OpenState::~OpenState() = default;

void OpenState::setOpen(bool isOpen)
{
    if (isOpen != m_isOpen) {
        m_isOpen = isOpen;
        Q_EMIT changed();
    }
}

void OpenState::addTo(ui::Model &model) const
{
    model.texts.insert(m_of + u".open"_s, ui::flag(m_isOpen));
}

} // namespace ao::app

#include "moc_openstate.cpp"
