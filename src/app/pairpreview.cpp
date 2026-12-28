// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/pairpreview.h"

#include "courtroom/characterfile.h"
#include "stage/figurelayer.h"

#include <algorithm>
#include <utility>

namespace ao::app {

using namespace Qt::StringLiterals;
namespace feature = courtroom::feature;

namespace {

constexpr double wholeStage = 100;
// The partner is seen through, because only the player can be moved.
constexpr int partnerOpacity = 45;

QPointF shareOf(ao2::Offset offset)
{
    return {offset.x / wholeStage, offset.y / wholeStage};
}

} // namespace

PairPreview::PairPreview(ui::Screen &screen, Courtroom &courtroom, QObject *panel)
    : QObject(panel), m_courtroom(courtroom)
{
    screen.embed(u"pairing-preview"_s, m_viewport);
    screen.embed(u"pairing-place"_s, m_input);
    connect(&m_input, &PlaceInput::dragStarted, this, [this] { m_start = m_courtroom.pairing().offset; });
    connect(&m_input, &PlaceInput::dragged, this, [this](QPointF distance) {
        move({.x = m_start.x + qRound(distance.x() * wholeStage), .y = m_start.y + qRound(distance.y() * wholeStage)});
    });
    connect(&m_input, &PlaceInput::nudged, this, [this](QPoint step) {
        const ao2::Offset offset = m_courtroom.pairing().offset;
        move({.x = offset.x + step.x(), .y = offset.y + step.y()});
    });
    connect(&m_courtroom, &Courtroom::changed, this, &PairPreview::show);
    connect(&m_courtroom.room(), &Room::pairGroupChanged, this, &PairPreview::show);
    connect(&m_courtroom.room(), &Room::playersChanged, this, &PairPreview::show);
    connect(&m_courtroom.stage(), &stage::Stage::sceneryChanged, this, &PairPreview::show);
    connect(&m_courtroom.stage(), &stage::Stage::began, this, &PairPreview::show);
    // Nothing is loaded for it before the theme shows it.
    connect(&m_viewport, &QQuickItem::windowChanged, this, &PairPreview::show);
    connect(&m_courtroom.sprites(), &stage::Sprites::changed, this, [this](const stage::SpritePointer &sprite) {
        if (sprite == m_own || m_ghosts.contains(sprite)) {
            show();
        }
    });
    show();
}

PairPreview::~PairPreview() = default;

void PairPreview::move(ao2::Offset offset)
{
    const courtroom::ServerFeatures &features = m_courtroom.room().features();
    if (!features.has(feature::shownames)) {
        return;
    }
    if (!features.has(feature::verticalOffsets)) {
        offset.y = m_courtroom.pairing().offset.y;
    }
    m_courtroom.setOffset(offset);
}

stage::SpritePointer PairPreview::pictureOf(const QString &character, const QString &emote)
{
    return m_courtroom.sprites().get(m_courtroom.room().assets().emote(character, emote, courtroom::EmotePicture::Idle),
                                     media::Group::Sprite);
}

QString PairPreview::firstEmoteOf(const QString &character)
{
    if (const auto found = m_firstEmotes.constFind(character); found != m_firstEmotes.cend()) {
        return *found;
    }
    if (m_courtroom.room().assets().isEmpty()) {
        return {};
    }
    m_firstEmotes.insert(character, {});
    m_courtroom.media()
        .get({.name = m_courtroom.room().assets().characterFile(character)}, media::Urgency::Now)
        .then(this, [this, character](const media::MediaResult &found) {
            if (const auto asked = m_firstEmotes.find(character); asked != m_firstEmotes.end() && found) {
                *asked = courtroom::CharacterFile(found->bytes).emotes().value(0).picture;
                show();
            }
        });
    return {};
}

std::optional<viewport::Layer> PairPreview::ghostOf(const PairFigure &figure)
{
    SeenFigure seen = m_courtroom.lastSeen(figure.character).value_or(SeenFigure());
    if (seen.emote.isEmpty()) {
        seen.folder = m_courtroom.room().characters().value(figure.character);
        seen.emote = firstEmoteOf(seen.folder);
    }
    if (seen.emote.isEmpty()) {
        return std::nullopt;
    }
    const stage::SpritePointer sprite = pictureOf(seen.folder, seen.emote);
    m_ghosts.append(sprite);
    look::Look look = seen.look;
    look.opacity = look.opacity * partnerOpacity / look::Look::usual;
    return viewport::Layer{
        .picture = sprite->picture, .offset = shareOf(figure.offset), .isMirrored = figure.isFlipped, .look = look};
}

void PairPreview::show()
{
    m_own.reset();
    m_ghosts.clear();
    if (m_viewport.window() == nullptr) {
        m_viewport.setLayers({});
        return;
    }
    const Pairing &pairing = m_courtroom.pairing();
    const QList<PairFigure> others = m_courtroom.pairFigures();
    m_firstEmotes.removeIf([&](const auto &entry) {
        return std::ranges::none_of(others, [&](const PairFigure &figure) {
            return m_courtroom.room().characters().value(figure.character) == entry.key();
        });
    });
    QList<viewport::Layer> figures;
    qsizetype behind = 0;
    for (const PairFigure &figure : others) {
        if (const auto ghost = ghostOf(figure)) {
            figures.append(*ghost);
            behind += figure.isInFront ? 0 : 1;
        }
    }
    if (const QList<courtroom::Emote> &emotes = m_courtroom.emotes(); !emotes.isEmpty()) {
        const QString &emote = emotes.at(m_courtroom.emote()).picture;
        m_own = pictureOf(m_courtroom.character(), emote);
        viewport::Layer ownLayer = stage::figureLayer(m_own->picture, m_courtroom.characterFile(), emote,
                                                      m_courtroom.stage().usualScaling());
        ownLayer.offset = shareOf(pairing.offset);
        ownLayer.isMirrored = pairing.isFlipped;
        ownLayer.look = m_courtroom.look();
        figures.insert(behind, ownLayer);
    }
    QList<viewport::Layer> layers = m_courtroom.stage().background() + figures + m_courtroom.stage().desk();
    for (viewport::Layer &layer : layers) {
        // The stage counts from another moment.
        layer.start = {};
    }
    m_viewport.setLayers(layers);
}

} // namespace ao::app

#include "moc_pairpreview.cpp"
