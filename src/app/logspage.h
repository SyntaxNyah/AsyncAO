// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "app/chatlogs.h"
#include "app/handlers.h"
#include "app/pathdialog.h"
#include "app/searchtext.h"
#include "ui/screen.h"
#include "values/search.h"

#include <QObject>

#include <optional>

namespace ao::app {

// The servers with the visits to them, and what was said there.
class LogsPage : public QObject
{
    Q_OBJECT

public:
    LogsPage(ui::Screen &screen, ChatLogs &logs);
    Q_DISABLE_COPY_MOVE(LogsPage)
    ~LogsPage() override;

Q_SIGNALS:
    void folderWanted(const QString &path);
    void demoWanted(const QString &path);

private:
    // Whether what was said shows: of the chosen visit, or what the search finds.
    [[nodiscard]] bool isOpen() const;
    void read();
    // From the first page on.
    void listLines();
    [[nodiscard]] qsizetype pages() const;
    void show();
    [[nodiscard]] QList<ChatLogFile> chosen() const;

    ui::Screen &m_screen;
    ChatLogs &m_logs;
    Handlers m_handlers{m_screen, this};
    PathDialog m_demoDialog{this, PathDialog::Kind::File, tr("Demos (*.demo)")};
    QList<ChatLogFile> m_files;
    QStringList m_servers;
    // Empty while none is open.
    QString m_server;
    std::optional<ChatLogFile> m_file;
    // Counts what was asked for, because the player can choose something else before it is there.
    int m_request = 0;
    bool m_isReading = true;
    // The lines of what is open have been asked for.
    bool m_isRead = false;
    QList<SavedLine> m_lines;
    SearchText m_search{m_handlers, m_screen, QStringLiteral("logs"), this};
    // Places of the lines that the search finds.
    QList<qsizetype> m_found;
    qsizetype m_page = 0;
};

} // namespace ao::app
