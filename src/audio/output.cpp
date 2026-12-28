// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "audio/output.h"

#include "audio/frame.h"
#include "audio/mixer.h"
#include "audio/soundfile.h"

#include <QAudioFormat>
#include <QAudioSink>
#include <QMediaDevices>

#include <chrono>
#include <span>
#include <utility>

namespace ao::audio {
namespace {

constexpr std::chrono::seconds retryTime{2};
// As short as the system allows it, for sounds that belong to what is on the screen.
constexpr int periodFrames = 256;

QAudioFormat mixFormat()
{
    QAudioFormat format;
    format.setSampleRate(mixRate);
    format.setChannelCount(2);
    format.setSampleFormat(QAudioFormat::Float);
    return format;
}

// Qt loads its decoders with the first file, which takes about 0.1 s; here no sound waits for it.
void loadDecoders()
{
    // A WAV file with one frame of silence.
    const QByteArray file = QByteArray::fromHex("524946462800000057415645666d742010000000010002008"
                                                "0bb000000ee020004001000646174610400000000000000");
    [[maybe_unused]] const auto decoded = decodeSound(file);
}

} // namespace

Output::Output(std::shared_ptr<Mixer> mixer) : m_mixer(std::move(mixer)), m_retry(this), m_silence(m_mixer, this)
{
    m_retry.setSingleShot(true);
    m_retry.setInterval(retryTime);
    connect(&m_retry, &QTimer::timeout, this, &Output::open);
}

Output::~Output() = default;

void Output::setDevice(const QByteArray &id)
{
    m_wanted = id;
    const bool isFirst = !m_devices;
    if (isFirst) {
        m_devices = std::make_unique<QMediaDevices>();
        connect(m_devices.get(), &QMediaDevices::audioOutputsChanged, this, [this] {
            Q_EMIT devicesChanged(QMediaDevices::audioOutputs());
            onDevicesChanged();
        });
        Q_EMIT devicesChanged(QMediaDevices::audioOutputs());
    }
    onDevicesChanged();
    if (isFirst) {
        loadDecoders();
    }
}

void Output::onDevicesChanged()
{
    // By id, as a device is also another one when it becomes the system's default.
    if (!m_sink || wantedDevice().id() != m_device.id()) {
        open();
    }
}

void Output::giveUp(const QString &text)
{
    m_sink.reset();
    m_silence.start();
    Q_EMIT failed(text);
}

QAudioDevice Output::wantedDevice() const
{
    const QList<QAudioDevice> devices = QMediaDevices::audioOutputs();
    for (const QAudioDevice &device : devices) {
        if (!m_wanted.isEmpty() && device.id() == m_wanted) {
            return device;
        }
    }
    return QMediaDevices::defaultAudioOutput();
}

void Output::open()
{
    m_retry.stop();
    m_sink.reset();
    m_device = wantedDevice();
    if (m_device.isNull()) {
        // devicesChanged() comes when there is one.
        giveUp(tr("There is no audio device."));
        return;
    }
    m_sink = std::make_unique<QAudioSink>(m_device, mixFormat());
    m_sink->setNativePeriodFrameCount(periodFrames);
    // Queued: the sink is not deleted while it says so.
    connect(m_sink.get(), &QAudioSink::stateChanged, this, &Output::checkState, Qt::QueuedConnection);
    m_silence.stop();
    m_mixer->restartClock();
    m_sink->start([mixer = m_mixer](QSpan<float> samples) { mixer->mix(samples, Clock::now()); });
    checkState();
}

void Output::checkState()
{
    if (!m_sink) {
        return;
    }
    if (m_sink->error() == QtAudio::NoError) {
        if (m_sink->state() == QtAudio::ActiveState) {
            Q_EMIT failed({});
        }
        return;
    }
    giveUp(tr("%1 cannot be used.").arg(m_device.description()));
    m_retry.start();
}

} // namespace ao::audio

#include "moc_output.cpp"
