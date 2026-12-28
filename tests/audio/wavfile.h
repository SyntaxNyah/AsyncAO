// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "audio/frame.h"

#include <QByteArray>
#include <QDataStream>
#include <QIODevice>

// A WAV file with exactly these frames.
inline QByteArray wavFile(const ao::audio::Frames &frames, int rate)
{
    constexpr quint32 frameBytes = 8;
    constexpr quint32 headerBytes = 36;
    constexpr quint32 formatBytes = 16;
    constexpr quint16 floatFormat = 3;
    constexpr quint16 sampleBits = 32;
    const auto dataBytes = static_cast<quint32>(frames.size()) * frameBytes;
    QByteArray file;
    QDataStream out(&file, QIODevice::WriteOnly);
    out.setByteOrder(QDataStream::LittleEndian);
    out.setFloatingPointPrecision(QDataStream::SinglePrecision);
    out.writeRawData("RIFF", 4);
    out << headerBytes + dataBytes;
    out.writeRawData("WAVEfmt ", 8);
    out << formatBytes << floatFormat << quint16{2} << static_cast<quint32>(rate)
        << static_cast<quint32>(rate) * frameBytes << static_cast<quint16>(frameBytes) << sampleBits;
    out.writeRawData("data", 4);
    out << dataBytes;
    for (const ao::audio::Frame &frame : frames) {
        out << frame.left << frame.right;
    }
    return file;
}
