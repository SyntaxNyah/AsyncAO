// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/evidencepictures.h"

#include <QCollator>
#include <QJsonArray>
#include <QJsonDocument>
#include <QSet>

#include <algorithm>
#include <array>

namespace ao::app {

using namespace Qt::StringLiterals;

namespace {

bool isPicture(const QString &name)
{
    constexpr std::array formats{u".png", u".webp", u".gif", u".apng", u".jpg", u".jpeg"};
    return std::ranges::any_of(formats,
                               [&name](const auto *format) { return name.endsWith(format, Qt::CaseInsensitive); });
}

} // namespace

EvidencePictures::EvidencePictures(const Room &room, media::MediaManager &media) : m_room(room), m_media(media) { }

EvidencePictures::~EvidencePictures() = default;

void EvidencePictures::find()
{
    if (m_isSearching || m_room.assets().isEmpty()) {
        return;
    }
    m_isSearching = true;
    m_media.list(m_room.assets().evidenceFolder()).then(this, [this](const media::FolderList &found) {
        if (found.ofServer.isEmpty()) {
            readList(found.own);
        } else {
            finish(found.ofServer, found.own);
        }
    });
    Q_EMIT changed();
}

// For servers that do not show their folders, as webAO reads it (fetchLists.ts).
void EvidencePictures::readList(const QStringList &own)
{
    m_media.get({.name = m_room.assets().evidenceList()}).then(this, [this, own](const media::MediaResult &found) {
        QStringList names;
        const QJsonArray listed = found ? QJsonDocument::fromJson(found->bytes).array() : QJsonArray();
        for (const auto &name : listed) {
            names.append(name.toString());
        }
        finish(names, own);
    });
}

void EvidencePictures::finish(const QStringList &ofServer, const QStringList &own)
{
    m_isSearching = false;
    m_list.clear();
    QSet<QString> known;
    const auto add = [this, &known](const QStringList &names, bool isOnlyOwn) {
        for (const QString &name : names) {
            const QString lower = name.toLower();
            if (isPicture(name) && !known.contains(lower)) {
                known.insert(lower);
                m_list.append({.name = name, .isOnlyOwn = isOnlyOwn});
            }
        }
    };
    add(ofServer, false);
    QStringList used;
    for (const auto &item : m_room.evidence()) {
        used.append(item.image);
    }
    add(used, false);
    // A server that tells nothing can still have them.
    add(own, !ofServer.isEmpty());
    // The system's own language can be "C", which does not sort by numbers.
    QCollator order(QLocale::English);
    order.setNumericMode(true);
    order.setCaseSensitivity(Qt::CaseInsensitive);
    std::ranges::stable_sort(
        m_list, [&order](const Picture &a, const Picture &b) { return order.compare(a.name, b.name) < 0; });
    Q_EMIT changed();
}

} // namespace ao::app

#include "moc_evidencepictures.cpp"
