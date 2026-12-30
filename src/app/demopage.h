// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "app/demoeditor.h"
#include "app/demoexport.h"
#include "app/demoplayer.h"
#include "app/demostage.h"
#include "app/handlers.h"
#include "app/pathdialog.h"
#include "app/pictures.h"
#include "app/searchtext.h"
#include "app/videopreview.h"
#include "config/settings.h"
#include "ui/screen.h"

#include <QObject>

#include <chrono>
#include <memory>

namespace ao::app {

// The screen on which a demo plays: the stage, what was said, the controls of a player, and those to make a video.
class DemoPage : public QObject
{
    Q_OBJECT

public:
    // A theme that has it can ask whether something that is not saved may go.
    static constexpr QLatin1StringView discardAction{"demo.edit.discard"};

    // The screen is its parent and deletes it.
    DemoPage(ui::Screen &screen, std::shared_ptr<DemoPlayer> player, std::shared_ptr<DemoEditor> editor,
             std::shared_ptr<DemoExport> video, config::Settings &settings, Pictures &pictures,
             std::shared_ptr<const ui::Theme> theme);
    Q_DISABLE_COPY_MOVE(DemoPage)
    ~DemoPage() override;

    // What the screen shows right now.
    [[nodiscard]] ui::Model model() const;

private:
    void handleInput();
    void handleEditing();
    void handleVideo();
    void addEditing(ui::Model &model) const;
    void exportTo(const QString &file);
    void show();
    void showPosition();
    void showLine();
    // Lists the lines that the search finds.
    void listLines();
    void listAgain();
    // Of the video while one is made, otherwise of the player.
    [[nodiscard]] std::chrono::milliseconds position() const;
    [[nodiscard]] std::optional<qsizetype> line() const;

    ui::Screen &m_screen;
    std::shared_ptr<DemoPlayer> m_player;
    std::shared_ptr<DemoEditor> m_editor;
    std::shared_ptr<DemoExport> m_video;
    // What the video looks like.
    std::shared_ptr<const ui::Theme> m_theme;
    config::Settings &m_settings;
    Handlers m_handlers{m_screen, this};
    // What still works while a video is made.
    Handlers m_videoHandlers{m_screen, this};
    DemoStage m_stage;
    VideoPreview m_preview;
    PathDialog m_videoDialog{this, PathDialog::Kind::NewFile, tr("Videos (*.mp4)")};
    PathDialog m_demoDialog{this, PathDialog::Kind::NewFile, tr("Demos (*.demo)")};
    SearchText m_search{m_handlers, m_screen, QStringLiteral("demo"), this};
    // The page builds its model often, but these only change with the line that plays, the search and the demo.
    QList<ui::Model::Entry> m_lines;
    // The places of those lines in the demo; nothing before they are listed.
    std::optional<QList<qsizetype>> m_found;
    // Of the demo, and its place among those that were found.
    std::optional<qsizetype> m_shownLine;
    std::optional<qsizetype> m_marked;
    // While the player writes it.
    QString m_assets;
    QString m_videoWidth;
    QString m_videoHeight;
};

} // namespace ao::app
