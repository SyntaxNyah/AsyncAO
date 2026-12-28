// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "stage/backgroundloader.h"

#include "stage/scaling.h"

#include <QFileInfo>

namespace ao::stage {

void BackgroundLoader::setName(const QString &name)
{
    m_name = name;
    m_file.reset();
}

std::optional<BackgroundView> BackgroundLoader::at(const QString &position) const
{
    if (!m_file) {
        return std::nullopt;
    }
    QList<QUrl> names;
    if (!m_assets.isEmpty() && !m_name.isEmpty()) {
        const QStringList pictures = m_file->pictures(position);
        for (const QString &picture : pictures) {
            names.append(m_assets.backgroundPicture(m_name, picture));
        }
    }
    return BackgroundView{
        .file = *m_file, .position = position, .picture = m_sprites.get(names, media::Group::Background)};
}

bool BackgroundLoader::isReady(BackgroundView &place) const
{
    if (!hasPicture(place.picture)) {
        return place.picture->isDone;
    }
    if (place.desk == nullptr) {
        const QString name = QFileInfo(place.picture->url.path(QUrl::FullyDecoded)).completeBaseName();
        place.desk
            = m_sprites.get({m_assets.backgroundPicture(m_name, place.file.desk(name))}, media::Group::Background);
    }
    return hasPicture(place.desk) || place.desk->isDone;
}

double shiftFor(const BackgroundView &place, const QString &position, QSizeF stage)
{
    const auto origin = place.file.origin(position);
    if (!origin || !hasPicture(place.picture) || stage.width() <= 0) {
        return 0;
    }
    const QSizeF size = place.picture->picture.image(0).size();
    const double fromMiddle = (size.width() / 2) - *origin;
    return fromMiddle * stage.height() / size.height() / stage.width();
}

viewport::Layer layerOf(const BackgroundView &place, const SpritePointer &picture, QSizeF stage,
                        courtroom::PictureScaling usualScaling)
{
    viewport::Layer layer{.picture = picture->picture.playing(0),
                          .fit = fitOf(place.file.isStretched()),
                          .scaling = scalingOf(place.file.scaling(), usualScaling)};
    layer.offset.setX(shiftFor(place, place.position, stage));
    return layer;
}

} // namespace ao::stage
