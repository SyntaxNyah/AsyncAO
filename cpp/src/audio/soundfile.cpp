#include "audio/soundfile.h"

#include "audio/decoder.h"
#include "audio/resampler.h"

#include <QBuffer>
#include <QCoreApplication>
#include <QEventLoop>
#include <QTimer>

#include <algorithm>
#include <cstddef>
#include <memory>
#include <optional>
#include <utility>

namespace ao::audio {
namespace {

constexpr std::size_t mostFrames = std::size_t{mixRate} * 120;

} // namespace

std::expected<SoundPointer, QString> decodeSound(const QByteArray &file)
{
    auto buffer = std::make_unique<QBuffer>();
    buffer->setData(file);
    buffer->open(QIODevice::ReadOnly);
    Decoder decoder(std::move(buffer));

    Frames sound;
    std::optional<Resampler> resampler;
    QString error;
    QEventLoop loop;
    QObject::connect(&decoder, &Decoder::failed, &loop, [&error, &loop](const QString &text) {
        error = text;
        loop.quit();
    });
    QObject::connect(&decoder, &Decoder::ready, &loop, [&] {
        while (true) {
            const Frames frames = decoder.read();
            if (frames.empty()) {
                break;
            }
            if (!resampler) {
                if (decoder.rate() < Resampler::lowestRate || decoder.rate() > Resampler::highestRate) {
                    error = QCoreApplication::translate("Sound", "The sample rate is not supported.");
                    loop.quit();
                    return;
                }
                resampler.emplace(decoder.rate());
            }
            const Frames converted = resampler->convert(frames);
            sound.insert(sound.end(), converted.begin(), converted.end());
        }
        if (decoder.isAtEnd() || sound.size() >= mostFrames) {
            loop.quit();
        }
    });
    // From inside the loop, so that an end that comes at once still ends it.
    QTimer::singleShot(0, &decoder, &Decoder::start);
    loop.exec();

    if (!error.isEmpty()) {
        return std::unexpected(error);
    }
    if (resampler) {
        const Frames rest = resampler->finish();
        sound.insert(sound.end(), rest.begin(), rest.end());
    }
    if (sound.empty()) {
        return std::unexpected(QCoreApplication::translate("Sound", "There is no sound in it."));
    }
    sound.resize(std::min(sound.size(), mostFrames));
    return std::make_shared<const Frames>(std::move(sound));
}

} // namespace ao::audio
