// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "stage/sounds.h"

#include "audio/soundfile.h"

#include <QLoggingCategory>
#include <QtConcurrentRun>

#include <algorithm>

namespace ao::stage {

using namespace Qt::StringLiterals;

namespace {

Q_STATIC_LOGGING_CATEGORY(lcSounds, "ao.stage.sounds", QtInfoMsg)

// About three minutes of sound.
constexpr qsizetype mostBytes = qsizetype{64} * 1024 * 1024;

} // namespace

struct Sounds::Decoded
{
    media::MediaFile file;
    // Nothing when there was no file.
    std::expected<audio::SoundPointer, QString> sound;
};

Sounds::Sounds(media::MediaManager &media, QObject *parent) : QObject(parent), m_media(media), m_known(mostBytes)
{
    m_decoders.setObjectName(u"sounds"_s);
}

Sounds::~Sounds()
{
    m_decoders.clear();
    m_decoders.waitForDone();
}

void Sounds::play(const QUrl &name, audio::AudioPlayer &player)
{
    get({name}, media::Group::Sound).then(this, [&player](const audio::SoundPointer &sound) {
        if (sound != nullptr) {
            player.play(audio::Group::Effects, sound);
        }
    });
}

QFuture<audio::SoundPointer> Sounds::get(const QList<QUrl> &names, media::Group group)
{
    if (names.isEmpty() || names.constFirst().isEmpty()) {
        return QtFuture::makeReadyValueFuture(audio::SoundPointer());
    }
    const QUrl &name = names.constFirst();
    if (const audio::SoundPointer *cached = m_known.object(name)) {
        return QtFuture::makeReadyValueFuture(*cached);
    }
    // Some name a sound with its format.
    const QStringList formats = media::everyFormat(group);
    const bool hasFormat
        = std::ranges::any_of(formats, [&name](const QString &format) { return name.path().endsWith(format); });
    ++m_searches;
    return m_media
        .get({.name = name, .otherSpellings = names.sliced(1), .group = hasFormat ? media::Group::Exact : group},
             media::Urgency::Now)
        // Not with the decoders at once: they can be gone when the file is there, which only an object notices.
        .then(this,
              [this](const media::MediaResult &found) {
                  return QtConcurrent::run(&m_decoders, [found] {
                      return found ? Decoded{.file = *found, .sound = audio::decodeSound(found->bytes)}
                                   : Decoded{.file = {}, .sound = audio::SoundPointer()};
                  });
              })
        .unwrap()
        .then(this, [this, name](const Decoded &decoded) { return cacheSound(name, decoded); });
}

audio::SoundPointer Sounds::cacheSound(const QUrl &name, const Decoded &decoded)
{
    --m_searches;
    if (!decoded.sound) {
        qCInfo(lcSounds).noquote() << decoded.file.url.toDisplayString() << decoded.sound.error();
        m_media.reject(decoded.file);
        return nullptr;
    }
    const audio::SoundPointer &sound = *decoded.sound;
    if (sound != nullptr) {
        m_known.insert(name, new audio::SoundPointer(sound),
                       static_cast<qsizetype>(sound->size() * sizeof(audio::Frame)));
    }
    return sound;
}

} // namespace ao::stage

#include "moc_sounds.cpp"
