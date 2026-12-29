// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "stage/sprites.h"

#include <QFutureWatcher>
#include <QLoggingCategory>

#include <utility>
#include <variant>

namespace ao::stage {

using namespace Qt::StringLiterals;

namespace {

Q_STATIC_LOGGING_CATEGORY(lcSprites, "ao.stage.sprites", QtInfoMsg)

// A large character needs about 100 MB for 40 frames.
constexpr qsizetype mostBytes = qsizetype{512} * 1024 * 1024;

qsizetype bytesOf(const images::Animation &picture)
{
    // Frames that look the same share their image.
    qsizetype bytes = 0;
    qint64 last = 0;
    for (qsizetype frame = 0; frame < picture.size(); ++frame) {
        if (std::exchange(last, picture.image(frame).cacheKey()) != picture.image(frame).cacheKey()) {
            bytes += picture.image(frame).sizeInBytes();
        }
    }
    return bytes;
}

} // namespace

struct Sprites::Loading
{
    media::MediaKey key;
    std::shared_ptr<Sprite> sprite = std::make_shared<Sprite>();
};

Sprites::Sprites(media::MediaManager &media, QObject *parent) : QObject(parent), m_media(media), m_known(mostBytes)
{
    m_decoders.setObjectName(u"sprites"_s);
}

Sprites::~Sprites()
{
    m_decoders.clear();
    m_decoders.waitForDone();
}

SpritePointer Sprites::get(const QList<QUrl> &names, media::Group group)
{
    if (names.isEmpty() || names.constFirst().isEmpty()) {
        return std::make_shared<const Sprite>(Sprite{.picture = {}, .url = {}, .isDone = true});
    }
    const QUrl &name = names.constFirst();
    if (const SpritePointer *cached = m_known.object(name)) {
        return *cached;
    }
    if (const auto loading = m_loading.value(name)) {
        return loading->sprite;
    }
    auto loading = std::make_shared<Loading>();
    loading->key = {.name = name, .otherSpellings = names.sliced(1), .group = group};
    m_loading.insert(name, loading);
    find(loading);
    return loading->sprite;
}

void Sprites::setMissingPicture(const images::Animation &picture)
{
    m_missingPicture = picture;
    Q_EMIT missingPictureChanged();
}

images::Animation Sprites::shown(const SpritePointer &picture, const SpritePointer &other) const
{
    if (hasPicture(picture)) {
        return picture->picture;
    }
    // As in AO2-Client (animationlayer.cpp), also when only the talking picture is missing.
    if (isMissing(picture) && !m_missingPicture.isEmpty()) {
        return m_missingPicture;
    }
    if (hasPicture(other)) {
        return other->picture;
    }
    return picture == nullptr && isMissing(other) ? m_missingPicture : images::Animation();
}

void Sprites::find(const std::shared_ptr<Loading> &loading)
{
    m_media.get(loading->key, media::Urgency::Now).then(this, [this, loading](const media::MediaResult &found) {
        if (found) {
            decode(loading, *found);
        } else {
            finish(loading);
        }
    });
}

void Sprites::decode(const std::shared_ptr<Loading> &loading, const media::MediaFile &file)
{
    auto *watcher = new QFutureWatcher<images::Decoded>(this);
    connect(watcher, &QFutureWatcher<images::Decoded>::resultReadyAt, this,
            [this, watcher, loading](int index) { onDecoded(loading, watcher->resultAt(index)); });
    connect(watcher, &QFutureWatcher<images::Decoded>::finished, this, [this, watcher, loading, file] {
        watcher->deleteLater();
        if (loading->sprite->picture.isEmpty()) {
            // Another format or place can have a good one. This one is not offered again, so it comes to an end.
            m_media.reject(file);
            find(loading);
        } else {
            finish(loading);
        }
    });
    loading->sprite->url = file.url;
    watcher->setFuture(images::decode(m_decoders, file.bytes));
}

void Sprites::onDecoded(const std::shared_ptr<Loading> &loading, const images::Decoded &result)
{
    Sprite &sprite = *loading->sprite;
    if (!result) {
        qCInfo(lcSprites).noquote() << sprite.url.toDisplayString() << result.error();
        return;
    }
    if (const auto *frame = std::get_if<images::Frame>(&*result)) {
        sprite.picture.append(*frame);
        Q_EMIT changed(loading->sprite);
    } else {
        sprite.picture.finish(std::get<images::End>(*result).plays);
    }
}

void Sprites::finish(const std::shared_ptr<Loading> &loading)
{
    loading->sprite->isDone = true;
    m_loading.remove(loading->key.name);
    // The manager knows what is nowhere, and for how long.
    if (!loading->sprite->picture.isEmpty()) {
        m_known.insert(loading->key.name, new SpritePointer(loading->sprite), bytesOf(loading->sprite->picture));
    }
    Q_EMIT changed(loading->sprite);
}

} // namespace ao::stage

#include "moc_sprites.cpp"
