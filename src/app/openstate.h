// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "app/handlers.h"
#include "ui/screen.h"

#include <QObject>
#include <QString>

namespace ao::app {

// Whether something is open that the player picks from. A theme opens and closes that of "shouts" with the action
// "shouts.list", and "shouts.open" says whether it is open.
class OpenState : public QObject
{
    Q_OBJECT

public:
    OpenState(Handlers &handlers, const QString &of, QObject *parent);
    Q_DISABLE_COPY_MOVE(OpenState)
    ~OpenState() override;

    [[nodiscard]] bool isOpen() const { return m_isOpen; }
    void open() { setOpen(true); }
    void close() { setOpen(false); }

    void addTo(ui::Model &model) const;

Q_SIGNALS:
    void changed();

private:
    void setOpen(bool isOpen);

    QString m_of;
    bool m_isOpen = false;
};

} // namespace ao::app
