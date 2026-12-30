// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "audio/soundfile.h"

#include "audio/soundreader.h"

#include <QEventLoop>

#include <algorithm>
#include <atomic>
#include <cstddef>
#include <memory>
#include <utility>

namespace ao::audio {
namespace {

constexpr std::size_t mostFrames = std::size_t{mixRate} * 120;

} // namespace

std::expected<SoundPointer, QString> decodeSound(const QByteArray &file)
{
    SoundReader reader(std::make_shared<media::GrowingFile>(file), std::make_shared<std::atomic<bool>>(false), {});
    Frames sound;
    QString error;
    QEventLoop loop;
    QObject::connect(&reader, &SoundReader::failed, &loop, [&error, &loop](const QString &text) {
        error = text;
        loop.quit();
    });
    QObject::connect(&reader, &SoundReader::ready, &loop, [&reader, &sound, &loop] {
        for (Frames piece = reader.read(); !piece.empty() && sound.size() < mostFrames; piece = reader.read()) {
            sound.insert(sound.end(), piece.begin(), piece.end());
        }
        if (reader.isAtEnd() || sound.size() >= mostFrames) {
            loop.quit();
        }
    });
    reader.start();
    loop.exec();

    if (!error.isEmpty()) {
        return std::unexpected(error);
    }
    sound.resize(std::min(sound.size(), mostFrames));
    return std::make_shared<const Frames>(std::move(sound));
}

} // namespace ao::audio
