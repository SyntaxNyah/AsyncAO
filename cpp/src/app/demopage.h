#pragma once

#include "app/demoexport.h"
#include "app/demoplayer.h"
#include "app/demostage.h"
#include "app/handlers.h"
#include "app/pathdialog.h"
#include "app/pictures.h"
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
    // It belongs to the screen.
    DemoPage(ui::Screen &screen, std::shared_ptr<DemoPlayer> player, std::shared_ptr<DemoExport> video,
             config::Settings &settings, Pictures &pictures, std::shared_ptr<const ui::Theme> theme);
    Q_DISABLE_COPY_MOVE(DemoPage)
    ~DemoPage() override;

    // What the screen shows right now.
    [[nodiscard]] ui::Model model() const;

private:
    void handleInput();
    void handleVideo();
    void exportTo(const QString &file);
    void show();
    void showPosition();
    void showLine();
    void listLines();
    // Of the video while one is made, otherwise of the player.
    [[nodiscard]] std::chrono::milliseconds position() const;
    [[nodiscard]] std::optional<qsizetype> line() const;

    ui::Screen &m_screen;
    std::shared_ptr<DemoPlayer> m_player;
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
    // The page builds its model often, but these only change with the line that plays.
    QList<ui::Model::Entry> m_lines;
    std::optional<qsizetype> m_marked;
    // While the player writes it.
    QString m_assets;
    QString m_videoWidth;
    QString m_videoHeight;
};

} // namespace ao::app
