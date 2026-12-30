// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/pictures.h"

#include "images/decoder.h"

#include <QFutureWatcher>
#include <QLoggingCategory>

#include <algorithm>
#include <variant>

namespace ao::app {

using namespace Qt::StringLiterals;

namespace {

Q_STATIC_LOGGING_CATEGORY(lcPictures, "ao.app.pictures", QtInfoMsg)

// About 4000 character icons.
constexpr qsizetype mostBytes = qsizetype{64} * 1024 * 1024;

// Twice what is downloaded from a server at once, so that the next one is always ready.
constexpr int mostSearches = 32;

// Backgrounds fill a whole screen, and are only shown small here.
constexpr QSize largestBackground(480, 270);

} // namespace

Pictures::Pictures(media::MediaManager &media) : m_media(media), m_known(mostBytes)
{
    m_decoders.setObjectName(u"pictures"_s);
}

Pictures::~Pictures()
{
    m_decoders.clear();
    m_decoders.waitForDone();
}

void Pictures::show(ui::Screen &screen, const QString &name, const QUrl &address, media::Group group)
{
    if (const QImage *cached = m_known.object(address)) {
        screen.setAsset(name, *cached);
        return;
    }
    QList<Waiting> &waiting = m_waiting[address];
    waiting.append({.screen = &screen, .name = name});
    if (waiting.size() > 1) {
        return;
    }
    if (m_together == 0) {
        // A page asks for everything it needs at once.
        QMetaObject::invokeMethod(this, &Pictures::findNext, Qt::QueuedConnection);
    }
    m_queue.insert(m_together, {.address = address, .group = group});
    ++m_together;
}

void Pictures::showOfCourtroom(ui::Screen &screen, const QString &name, const QString &address)
{
    const media::Group group = address.endsWith(u"/char_icon")           ? media::Group::CharacterIcon
        : address.contains(u"/background/")                              ? media::Group::Background
        : address.contains(u"/evidence/") || address.contains(u"/misc/") ? media::Group::Exact
                                                                         : media::Group::EmoteButton;
    show(screen, name, QUrl(address), group);
}

bool Pictures::isLoading(const ui::Screen &screen) const
{
    return std::ranges::any_of(m_waiting, [&screen](const QList<Waiting> &waiting) {
        return std::ranges::any_of(waiting,
                                   [&screen](const Waiting &waitingScreen) { return waitingScreen.screen == &screen; });
    });
}

void Pictures::findNext()
{
    m_together = 0;
    while (m_searches < mostSearches && !m_queue.isEmpty()) {
        const Wanted next = m_queue.takeFirst();
        ++m_searches;
        find(next.address, next.group);
    }
}

void Pictures::find(const QUrl &address, media::Group group)
{
    m_media.get({.name = address, .otherSpellings = {}, .group = group})
        .then(this, [this, address, group](const media::MediaResult &found) {
            if (found) {
                decode(address, group, *found);
            } else {
                finish(address, {});
            }
        });
}

void Pictures::decode(const QUrl &address, media::Group group, const media::MediaFile &file)
{
    const QFuture<images::Decoded> decoded = images::decode(m_decoders, file.bytes);
    auto *watcher = new QFutureWatcher<images::Decoded>(this);
    // The first frame is all there is to show, so the others are not waited for.
    connect(watcher, &QFutureWatcher<images::Decoded>::resultReadyAt, this,
            [this, watcher, address, group, file](int index) {
                if (index != 0) {
                    return;
                }
                const images::Decoded first = watcher->resultAt(0);
                watcher->disconnect(this);
                watcher->cancel();
                watcher->deleteLater();
                const auto *frame = first ? std::get_if<images::Frame>(&*first) : nullptr;
                if (frame != nullptr && group == media::Group::Background) {
                    QtFuture::makeReadyValueFuture(frame->image)
                        .then(&m_decoders,
                              [](const QImage &image) {
                                  return image.scaled(image.size()
                                                          .scaled(largestBackground, Qt::KeepAspectRatioByExpanding)
                                                          .boundedTo(image.size()),
                                                      Qt::IgnoreAspectRatio, Qt::SmoothTransformation);
                              })
                        .then(this, [this, address](const QImage &image) { finish(address, image); });
                    return;
                }
                if (frame != nullptr) {
                    finish(address, frame->image);
                    return;
                }
                qCInfo(lcPictures).noquote()
                    << file.url.toDisplayString() << "is no picture" << (first ? QString() : first.error());
                // Another format or place can have a good one. This one is not offered again, so it comes to an end.
                m_media.reject(file);
                find(address, group);
            });
    watcher->setFuture(decoded);
}

void Pictures::finish(const QUrl &address, const QImage &picture)
{
    if (!picture.isNull()) {
        m_known.insert(address, new QImage(picture), picture.sizeInBytes());
    }
    const QList<Waiting> waiting = m_waiting.take(address);
    for (const Waiting &waitingScreen : waiting) {
        if (waitingScreen.screen != nullptr) {
            waitingScreen.screen->setAsset(waitingScreen.name, picture);
        }
    }
    --m_searches;
    if (m_together == 0) {
        findNext();
    }
}

} // namespace ao::app

#include "moc_pictures.cpp"
