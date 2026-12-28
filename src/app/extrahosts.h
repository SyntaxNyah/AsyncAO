// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "app/handlers.h"
#include "app/media.h"
#include "config/settings.h"
#include "ui/screen.h"

#include <QObject>
#include <QString>
#include <QStringList>
#include <QUrl>

namespace ao::app {

// The part of the settings with the player's own addresses for the files of a server: other places that have a copy
// of them, asked in this order for what the server itself lacks.
class ExtraHosts : public QObject
{
    Q_OBJECT

public:
    // The screen is its parent and deletes it.
    ExtraHosts(ui::Screen &screen, config::Settings &settings, Media &media);

    // As the address of a folder, or empty where it is none on the web.
    [[nodiscard]] static QUrl cleaned(const QString &address);

private:
    void add();
    void set(const QStringList &hosts);
    void show();
    // The address of the server's files whose hosts show; empty while no server is known.
    [[nodiscard]] QString server() const;
    [[nodiscard]] QStringList hosts() const;
    // Why the typed address cannot be added: "address", "known" or "full"; empty when it can.
    [[nodiscard]] QString problem() const;

    ui::Screen &m_screen;
    Handlers m_handlers{m_screen, this};
    config::Settings &m_settings;
    Media &m_media;
    QString m_chosen;
    QString m_typed;
};

} // namespace ao::app
