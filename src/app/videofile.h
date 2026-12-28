// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "config/settings.h"

#include <QAudioBuffer>
#include <QImage>
#include <QObject>
#include <QSize>
#include <QString>
#include <QVideoFrame>

#include <deque>
#include <optional>
#include <vector>

namespace ao::app {

class VideoRecorder;

struct VideoFormat
{
    // Has to be even.
    QSize size;
    int picturesPerSecond = config::Settings::usualVideoRate;
    bool hasSound = true;
};

// Writes pictures and sound to an MP4 file, as fast as they can be packed. The file only gets its name once it is
// complete, so one that was there before stays until then.
class VideoFile : public QObject
{
    Q_OBJECT

public:
    VideoFile(QString path, const VideoFormat &format);
    Q_DISABLE_COPY_MOVE(VideoFile)
    // Leaves nothing behind when it is not complete.
    ~VideoFile() override;

    // Whether this computer can make such files.
    [[nodiscard]] static bool isSupported();

    // There is room for the next one.
    [[nodiscard]] bool wantsPicture() const;
    void addPicture(const QImage &picture);
    // Left and right in turn, at the rate of the mixer. Goes on where the last sound ended. Only for a file with sound.
    void addSound(const std::vector<float> &samples);
    // No more of either comes.
    void finish();

Q_SIGNALS:
    void pictureWanted();
    void finished();
    void failed(const QString &text);

private:
    void sendPicture();
    void sendSound();
    void onEnded();

    QString m_path;
    VideoFormat m_format;
    // Lives on until the file is closed.
    VideoRecorder *m_recorder;
    // Each input asks for one at a time. Sending more loses pictures, although the input says that it took them.
    bool m_isPictureWanted = false;
    bool m_isSoundWanted = false;
    std::optional<QVideoFrame> m_picture;
    std::deque<QAudioBuffer> m_sounds;
    qint64 m_pictures = 0;
    qint64 m_soundFrames = 0;
    bool m_isOver = false;
};

} // namespace ao::app
