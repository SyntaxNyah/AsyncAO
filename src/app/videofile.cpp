// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/videofile.h"

#include "audio/frame.h"

#include <QAudioBufferInput>
#include <QCoreApplication>
#include <QDir>
#include <QFile>
#include <QFileInfo>
#include <QMediaCaptureSession>
#include <QMediaFormat>
#include <QMediaRecorder>
#include <QUrl>
#include <QVideoFrameFormat>
#include <QVideoFrameInput>

#include <algorithm>
#include <chrono>
#include <filesystem>
#include <span>
#include <utility>

namespace ao::app {

using namespace Qt::StringLiterals;

namespace {

constexpr qint64 microseconds = std::chrono::microseconds::period::den;
constexpr int channels = 2;
// Sound that waits for the file; pictures stop until it is less.
constexpr std::size_t mostSounds = 30;

QAudioFormat soundFormat()
{
    QAudioFormat format;
    format.setSampleRate(audio::mixRate);
    format.setChannelCount(channels);
    format.setSampleFormat(QAudioFormat::Float);
    return format;
}

QVideoFrameFormat pictureFormat(const VideoFormat &video)
{
    QVideoFrameFormat format(video.size, QVideoFrameFormat::Format_RGBX8888);
    format.setStreamFrameRate(video.picturesPerSecond);
    return format;
}

QMediaFormat fileFormat()
{
    QMediaFormat format(QMediaFormat::MPEG4);
    format.setVideoCodec(QMediaFormat::VideoCodec::H264);
    format.setAudioCodec(QMediaFormat::AudioCodec::AAC);
    return format;
}

// The name until it is complete: "court.part.mp4" for "court.mp4". Qt goes by the ending.
QString unfinished(const QString &path)
{
    const QFileInfo file(path);
    return file.dir().filePath(file.completeBaseName() + u".part.mp4"_s);
}

} // namespace

// Everything of Qt that writes the file. It closes the file in the background, so it can outlive the VideoFile.
class VideoRecorder : public QObject
{
    Q_OBJECT

public:
    VideoRecorder(const QString &file, const VideoFormat &format, QObject *parent)
        : QObject(parent), m_file(file), pictures(pictureFormat(format)), sounds(soundFormat())
    {
        m_session.setRecorder(&recorder);
        m_session.setVideoFrameInput(&pictures);
        if (format.hasSound) {
            m_session.setAudioBufferInput(&sounds);
        }
        recorder.setMediaFormat(fileFormat());
        recorder.setQuality(QMediaRecorder::HighQuality);
        recorder.setVideoResolution(format.size);
        recorder.setVideoFrameRate(format.picturesPerSecond);
        recorder.setAutoStop(true);
        recorder.setOutputLocation(QUrl::fromLocalFile(file));
    }

    // Closes the file and removes it, and then goes itself.
    void discard()
    {
        const auto remove = [this] {
            QFile::remove(m_file);
            deleteLater();
        };
        if (recorder.recorderState() == QMediaRecorder::StoppedState) {
            remove();
            return;
        }
        connect(&recorder, &QMediaRecorder::recorderStateChanged, this, remove);
        recorder.stop();
    }

    [[nodiscard]] const QString &file() const { return m_file; }

private:
    QString m_file;
    QMediaCaptureSession m_session;

public:
    QVideoFrameInput pictures;
    QAudioBufferInput sounds;
    QMediaRecorder recorder;
};

VideoFile::VideoFile(QString path, const VideoFormat &format)
    : m_path(std::move(path)), m_format(format), m_recorder(new VideoRecorder(unfinished(m_path), format, qApp))
{
    connect(&m_recorder->pictures, &QVideoFrameInput::readyToSendVideoFrame, this, [this] {
        m_isPictureWanted = true;
        sendPicture();
    });
    connect(&m_recorder->sounds, &QAudioBufferInput::readyToSendAudioBuffer, this, [this] {
        m_isSoundWanted = true;
        sendSound();
    });
    connect(&m_recorder->recorder, &QMediaRecorder::errorOccurred, this,
            [this](QMediaRecorder::Error, const QString &text) {
                if (!std::exchange(m_isOver, true)) {
                    Q_EMIT failed(text);
                }
            });
    connect(&m_recorder->recorder, &QMediaRecorder::recorderStateChanged, this,
            [this](QMediaRecorder::RecorderState state) {
                if (state == QMediaRecorder::StoppedState) {
                    onEnded();
                }
            });
    // Queued, as it can fail at once, and nobody listens yet.
    QMetaObject::invokeMethod(&m_recorder->recorder, &QMediaRecorder::record, Qt::QueuedConnection);
}

VideoFile::~VideoFile()
{
    m_recorder->disconnect(this);
    m_recorder->pictures.disconnect(this);
    m_recorder->sounds.disconnect(this);
    m_recorder->recorder.disconnect(this);
    m_recorder->discard();
}

bool VideoFile::isSupported()
{
    return fileFormat().isSupported(QMediaFormat::Encode);
}

bool VideoFile::wantsPicture() const
{
    return m_isPictureWanted && !m_picture && m_sounds.size() < mostSounds && !m_isOver;
}

void VideoFile::addPicture(const QImage &picture)
{
    QVideoFrame frame(picture);
    frame.setStartTime(m_pictures * microseconds / m_format.picturesPerSecond);
    ++m_pictures;
    frame.setEndTime(m_pictures * microseconds / m_format.picturesPerSecond);
    m_picture = frame;
    sendPicture();
}

void VideoFile::addSound(const std::vector<float> &samples)
{
    const auto from = std::as_bytes(std::span(samples));
    QByteArray bytes(std::ssize(from), Qt::Uninitialized);
    std::ranges::copy(from, std::as_writable_bytes(std::span(bytes)).begin());
    m_sounds.emplace_back(bytes, soundFormat(), m_soundFrames * microseconds / audio::mixRate);
    m_soundFrames += static_cast<qint64>(samples.size()) / channels;
    sendSound();
}

void VideoFile::finish()
{
    // An empty one is the end.
    m_picture = QVideoFrame();
    if (m_format.hasSound) {
        m_sounds.emplace_back();
    }
    sendPicture();
    sendSound();
}

void VideoFile::sendPicture()
{
    if (!m_isPictureWanted) {
        return;
    }
    if (!m_picture) {
        Q_EMIT pictureWanted();
        return;
    }
    m_isPictureWanted = false;
    if (m_recorder->pictures.sendVideoFrame(*m_picture)) {
        m_picture.reset();
    }
}

void VideoFile::sendSound()
{
    if (!m_isSoundWanted || m_sounds.empty()) {
        return;
    }
    m_isSoundWanted = false;
    if (m_recorder->sounds.sendAudioBuffer(m_sounds.front())) {
        m_sounds.pop_front();
        // It can have been what the pictures waited for.
        if (wantsPicture()) {
            Q_EMIT pictureWanted();
        }
    }
}

void VideoFile::onEnded()
{
    if (std::exchange(m_isOver, true)) {
        return;
    }
    // Takes the place of a file that is already there.
    std::error_code error;
    std::filesystem::rename(QFile(m_recorder->file()).filesystemFileName(), QFile(m_path).filesystemFileName(), error);
    if (error) {
        Q_EMIT failed(QString::fromLocal8Bit(error.message()));
    } else {
        Q_EMIT finished();
    }
}

} // namespace ao::app

#include "moc_videofile.cpp"
#include "videofile.moc"
