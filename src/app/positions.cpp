// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/positions.h"

namespace ao::app {

namespace {

QString withoutFormat(const QUrl &url)
{
    const QString address = url.toString();
    return address.first(address.lastIndexOf(u'.'));
}

} // namespace

Positions::Positions(const Room &room, const stage::Stage &stage, media::MediaManager &media)
    : m_room(room), m_stage(stage), m_media(media)
{
    connect(&room, &Room::backgroundChanged, this, &Positions::forget);
    connect(&room, &Room::positionsChanged, this, &Positions::forget);
    connect(&stage, &stage::Stage::backgroundFileChanged, this, &Positions::forget);
}

Positions::~Positions() = default;

void Positions::forget()
{
    ++m_background;
    m_candidates.clear();
    m_missing = 0;
    Q_EMIT changed();
}

void Positions::find()
{
    if (!m_candidates.empty()) {
        return;
    }
    const courtroom::BackgroundFile file = m_stage.backgroundFile();
    const bool isGiven = !m_room.positions().isEmpty();
    const QStringList names = isGiven ? m_room.positions() : file.positions();
    for (const QString &name : names) {
        m_candidates.push_back({.position = {.name = name, .picture = {}}, .isGiven = isGiven});
    }
    if (m_room.assets().isEmpty() || m_room.background().name.isEmpty()) {
        return;
    }
    m_missing = names.size();
    for (std::size_t i = 0; i < m_candidates.size(); ++i) {
        QList<QUrl> pictures;
        const QStringList pictureNames = file.ownPictures(names.at(static_cast<qsizetype>(i)));
        for (const QString &picture : pictureNames) {
            pictures.append(m_room.assets().backgroundPicture(m_room.background().name, picture));
        }
        if (pictures.isEmpty()) {
            --m_missing;
            continue;
        }
        const QUrl first = pictures.takeFirst();
        m_media.get({.name = first, .otherSpellings = pictures, .group = media::Group::Background})
            .then(this, [this, i, background = m_background](const media::MediaResult &found) {
                if (background != m_background) {
                    return;
                }
                --m_missing;
                if (found) {
                    m_candidates.at(i).position.picture = withoutFormat(found->url);
                }
                Q_EMIT changed();
            });
    }
}

QList<Position> Positions::list() const
{
    QList<Position> list;
    for (const Candidate &candidate : m_candidates) {
        if (candidate.isGiven || !candidate.position.picture.isEmpty()) {
            list.append(candidate.position);
        }
    }
    return list;
}

} // namespace ao::app

#include "moc_positions.cpp"
