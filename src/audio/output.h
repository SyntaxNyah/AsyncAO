// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "audio/silence.h"

#include <QAudioDevice>
#include <QByteArray>
#include <QObject>
#include <QTimer>

#include <memory>

class QAudioSink;
class QMediaDevices;

namespace ao::audio {

class Mixer;

// Plays the mixer on an audio device. Lives on a thread of its own, because opening a device takes a while.
class Output : public QObject
{
    Q_OBJECT

public:
    explicit Output(std::shared_ptr<Mixer> mixer);
    Q_DISABLE_COPY_MOVE(Output)
    ~Output() override;

public Q_SLOTS:
    // Empty for the one the system uses, also when that changes. One that is not there is replaced by that until it is
    // back.
    void setDevice(const QByteArray &id);

Q_SIGNALS:
    void devicesChanged(const QList<QAudioDevice> &devices);
    // Empty once it works again.
    void failed(const QString &text);

private:
    void open();
    void checkState();
    void onDevicesChanged();
    void giveUp(const QString &text);
    [[nodiscard]] QAudioDevice wantedDevice() const;

    std::shared_ptr<Mixer> m_mixer;
    QByteArray m_wanted;
    std::unique_ptr<QMediaDevices> m_devices;
    QAudioDevice m_device;
    std::unique_ptr<QAudioSink> m_sink;
    // Tries again after a failure.
    QTimer m_retry;
    // While nothing can be heard.
    Silence m_silence;
};

} // namespace ao::audio
