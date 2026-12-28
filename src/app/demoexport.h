// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "app/media.h"
#include "app/pictures.h"
#include "app/videofile.h"
#include "config/settings.h"
#include "demo/demofile.h"
#include "ui/theme.h"

#include <QImage>
#include <QObject>
#include <QSize>
#include <QString>

#include <memory>

namespace ao::app {

// Makes a video of a demo. It plays the demo once more where nobody sees or hears it, as fast as the computer can. Its
// time only goes on once a picture is done and everything that belongs to the next one is there.
class DemoExport : public QObject
{
    Q_OBJECT

public:
    enum class State { Idle, Running, Done, Failed };

    // All but the texts outlive it. The assets are those that DemoPlayer takes.
    DemoExport(QString demo, config::Settings &settings, Media &media, Pictures &pictures, QString assets);
    Q_DISABLE_COPY_MOVE(DemoExport)
    // Stops it.
    ~DemoExport() override;

    // The nearest size that a video can have.
    [[nodiscard]] static QSize possibleSize(const QSize &size);
    // Where the video goes when the player is not asked: beside the demo, and never in the place of another file.
    [[nodiscard]] QString usualFile() const;

    // The theme says on its screen "recording" what is in the video. The script is the demo as the player has changed
    // it; without one, it is as in its file.
    void start(const QString &file, const VideoFormat &format, const std::shared_ptr<const ui::Theme> &theme,
               const demo::Script &script = {});
    // Stops the export and deletes the unfinished video.
    void cancel();

    [[nodiscard]] bool isRunning() const { return m_state == State::Running; }
    [[nodiscard]] State state() const { return m_state; }
    // The file of the last video.
    [[nodiscard]] const QString &file() const { return m_file; }
    // Why it failed.
    [[nodiscard]] const QString &problem() const { return m_problem; }
    // From 0 to 100.
    [[nodiscard]] int percent() const { return m_percent; }
    // Where in the demo it is while it runs, and the place of the line there in DemoPlayer::lines().
    [[nodiscard]] std::chrono::milliseconds position() const;
    [[nodiscard]] std::optional<qsizetype> line() const;

Q_SIGNALS:
    void changed();
    // Some of the pictures, to be shown while the video is made. It has moved on then, too.
    void pictureMade(const QImage &picture);

private:
    class Work;

    void end(State state, const QString &problem = {});

    QString m_demo;
    config::Settings &m_settings;
    Media &m_media;
    Pictures &m_pictures;
    QString m_assets;
    State m_state = State::Idle;
    QString m_file;
    QString m_problem;
    int m_percent = 0;
    std::unique_ptr<Work> m_work;
};

} // namespace ao::app
