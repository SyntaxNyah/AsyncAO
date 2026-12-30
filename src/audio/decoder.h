// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "audio/frame.h"

#include <QAudioDecoder>
#include <QObject>

#include <memory>

namespace ao::audio {

// Reads a sound file from its beginning. Qt calls its decoder a technology preview, so nothing else knows it.
// The file is read on the thread this lives on, which therefore waits when the file is not there yet.
class Decoder : public QObject
{
    Q_OBJECT

public:
    explicit Decoder(std::unique_ptr<QIODevice> file);
    Q_DISABLE_COPY_MOVE(Decoder)
    ~Decoder() override;

    void start();
    // The next frames, at the file's own rate; none when there are none yet. Decoding goes on only as they are read.
    [[nodiscard]] Frames read();
    // 0 before the first frames were read.
    [[nodiscard]] int rate() const { return m_rate; }
    [[nodiscard]] int channels() const { return m_channels; }
    [[nodiscard]] bool isAtEnd() const;

Q_SIGNALS:
    // There is something to read, or the end was reached.
    void ready();
    void failed(const QString &text);

private:
    // Destroyed after the decoder that reads it.
    const std::unique_ptr<QIODevice> m_file;
    QAudioDecoder m_decoder;
    int m_rate = 0;
    int m_channels = 0;
    bool m_isFinished = false;
};

} // namespace ao::audio
