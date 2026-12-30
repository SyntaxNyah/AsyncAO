// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "audio/decoder.h"

#include <QAudioBuffer>
#include <QIODevice>
#include <QSpan>

#include <utility>

namespace ao::audio {
namespace {

template<typename Sample> Frames framesOf(const QAudioBuffer &buffer)
{
    const QAudioFormat format = buffer.format();
    const QSpan<const Sample> samples(buffer.constData<Sample>(), buffer.sampleCount());
    const qsizetype channels = format.channelCount();
    const qsizetype right = channels > 1 ? 1 : 0;
    Frames frames;
    frames.reserve(static_cast<std::size_t>(buffer.frameCount()));
    for (qsizetype i = 0; i + channels <= samples.size(); i += channels) {
        frames.push_back(
            {format.normalizedSampleValue(&samples[i]), format.normalizedSampleValue(&samples[i + right])});
    }
    return frames;
}

} // namespace

Decoder::Decoder(std::unique_ptr<QIODevice> file) : m_file(std::move(file))
{
    m_decoder.setSourceDevice(m_file.get());
    connect(&m_decoder, &QAudioDecoder::bufferReady, this, &Decoder::ready);
    connect(&m_decoder, &QAudioDecoder::finished, this, [this] {
        m_isFinished = true;
        Q_EMIT ready();
    });
    connect(&m_decoder, qOverload<QAudioDecoder::Error>(&QAudioDecoder::error), this,
            [this] { Q_EMIT failed(m_decoder.errorString()); });
}

Decoder::~Decoder()
{
    // It reports its end while it is destroyed.
    m_decoder.disconnect(this);
}

void Decoder::start()
{
    m_decoder.start();
}

bool Decoder::isAtEnd() const
{
    return m_isFinished && !m_decoder.bufferAvailable();
}

Frames Decoder::read()
{
    if (!m_decoder.bufferAvailable()) {
        return {};
    }
    const QAudioBuffer buffer = m_decoder.read();
    const QAudioFormat format = buffer.format();
    if (!buffer.isValid() || format.channelCount() < 1) {
        return {};
    }
    m_rate = format.sampleRate();
    m_channels = format.channelCount();
    switch (format.sampleFormat()) {
    case QAudioFormat::UInt8:
        return framesOf<quint8>(buffer);
    case QAudioFormat::Int16:
        return framesOf<qint16>(buffer);
    case QAudioFormat::Int32:
        return framesOf<qint32>(buffer);
    case QAudioFormat::Float:
        return framesOf<float>(buffer);
    case QAudioFormat::Unknown:
    case QAudioFormat::NSampleFormats:
        break;
    }
    return {};
}

} // namespace ao::audio

#include "moc_decoder.cpp"
