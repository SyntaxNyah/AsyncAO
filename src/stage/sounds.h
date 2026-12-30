// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "audio/audioplayer.h"
#include "audio/frame.h"
#include "media/mediamanager.h"

#include <QCache>
#include <QFuture>
#include <QList>
#include <QObject>
#include <QThreadPool>
#include <QUrl>

namespace ao::stage {

// Finds and decodes short sounds. Those used last stay decoded, up to a limit.
class Sounds : public QObject
{
    Q_OBJECT

public:
    explicit Sounds(media::MediaManager &media, QObject *parent = nullptr);
    Q_DISABLE_COPY_MOVE(Sounds)
    ~Sounds() override;

    // A sound that has one of these names, the best one first. Null when there is none.
    [[nodiscard]] QFuture<audio::SoundPointer> get(const QList<QUrl> &names, media::Group group);
    // As soon as it is there, as an effect. The player outlives this.
    void play(const QUrl &name, audio::AudioPlayer &player);
    // Something that was asked for is not there yet.
    [[nodiscard]] bool isLoading() const { return m_searches > 0; }

private:
    struct Decoded;

    audio::SoundPointer cacheSound(const QUrl &name, const Decoded &decoded);

    media::MediaManager &m_media;
    QThreadPool m_decoders;
    QCache<QUrl, audio::SoundPointer> m_known;
    int m_searches = 0;
};

} // namespace ao::stage
