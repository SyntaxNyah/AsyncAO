// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "images/animation.h"
#include "images/decoder.h"
#include "media/mediamanager.h"

#include <QCache>
#include <QHash>
#include <QList>
#include <QObject>
#include <QThreadPool>
#include <QUrl>

#include <memory>

namespace ao::stage {

struct Sprite
{
    // Grows while it is being decoded.
    images::Animation picture;
    // Which of its names it was found by, with the format.
    QUrl url;
    // Everything of it is there. Without a picture it is nowhere.
    bool isDone = false;
};
using SpritePointer = std::shared_ptr<const Sprite>;

// Whether there is already something of it to show.
[[nodiscard]] inline bool hasPicture(const SpritePointer &sprite)
{
    return sprite != nullptr && !sprite->picture.isEmpty();
}

// Whether the search for it has ended without a picture.
[[nodiscard]] inline bool isMissing(const SpritePointer &sprite)
{
    return sprite != nullptr && sprite->isDone && sprite->picture.isEmpty();
}

// Finds and decodes the pictures of the stage. Those used last stay decoded, up to a limit.
class Sprites : public QObject
{
    Q_OBJECT

public:
    explicit Sprites(media::MediaManager &media, QObject *parent = nullptr);
    Q_DISABLE_COPY_MOVE(Sprites)
    ~Sprites() override;

    // A picture that has one of these names, the best one first. It is filled as it comes; changed() tells of it.
    [[nodiscard]] SpritePointer get(const QList<QUrl> &names, media::Group group);
    // What the theme shows for a character whose picture is missing; empty for nothing.
    void setMissingPicture(const images::Animation &picture);
    // What shows of a character: the picture, the other one until it has come, or the one for a missing file. A null
    // picture is one that nobody has asked for.
    [[nodiscard]] images::Animation shown(const SpritePointer &picture, const SpritePointer &other) const;
    // Something that was asked for is not there yet.
    [[nodiscard]] bool isLoading() const { return !m_loading.isEmpty(); }

Q_SIGNALS:
    void changed(const ao::stage::SpritePointer &sprite);
    void missingPictureChanged();

private:
    struct Loading;

    void find(const std::shared_ptr<Loading> &loading);
    void decode(const std::shared_ptr<Loading> &loading, const media::MediaFile &file);
    void onDecoded(const std::shared_ptr<Loading> &loading, const images::Decoded &result);
    void finish(const std::shared_ptr<Loading> &loading);

    media::MediaManager &m_media;
    images::Animation m_missingPicture;
    QThreadPool m_decoders;
    QCache<QUrl, SpritePointer> m_known;
    QHash<QUrl, std::shared_ptr<Loading>> m_loading;
};

} // namespace ao::stage
