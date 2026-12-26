#include "app/pairpreview.h"

#include "courtroom/characterfile.h"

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
    connect(&m_input, &PlaceInput::taken, this, [this] { m_start = m_courtroom.pairing().offset; });
    connect(&m_input, &PlaceInput::pulled, this, [this](QPointF way) {
        move({.x = m_start.x + qRound(way.x() * wholeStage), .y = m_start.y + qRound(way.y() * wholeStage)});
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
        if (sprite == m_own || sprite == m_partner) {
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

void PairPreview::askForPartner(const QString &character)
{
    if (character == m_asked) {
        return;
    }
    m_asked = character;
    m_firstEmote.clear();
    if (m_courtroom.room().assets().isEmpty()) {
        return;
    }
    m_courtroom.media()
        .get({.name = m_courtroom.room().assets().characterFile(character)}, media::Urgency::Now)
        .then(this, [this, character](const media::MediaResult &found) {
            if (character != m_asked || !found) {
                return;
            }
            m_firstEmote = courtroom::CharacterFile(found->bytes).emotes().value(0).picture;
            show();
        });
}

void PairPreview::show()
{
    m_own.reset();
    m_partner.reset();
    if (m_viewport.window() == nullptr) {
        m_viewport.setLayers({});
        return;
    }
    const Pairing &pairing = m_courtroom.pairing();
    QList<viewport::Layer> figures;
    if (const auto character = m_courtroom.partner(); character && character != m_courtroom.room().character()) {
        SeenFigure partner = m_courtroom.lastSeen(*character).value_or(SeenFigure());
        if (partner.emote.isEmpty()) {
            const QString name = m_courtroom.room().characters().value(*character);
            askForPartner(name);
            partner.folder = name;
            partner.emote = m_firstEmote;
        }
        if (!partner.emote.isEmpty()) {
            m_partner = pictureOf(partner.folder, partner.emote);
            look::Look look = partner.look;
            look.opacity = look.opacity * partnerOpacity / look::Look::usual;
            figures.append({.picture = m_partner->picture,
                            .offset = shareOf(partner.offset),
                            .isMirrored = partner.isFlipped,
                            .look = look});
        }
    }
    if (const QList<courtroom::Emote> &emotes = m_courtroom.emotes(); !emotes.isEmpty()) {
        m_own = pictureOf(m_courtroom.character(), emotes.at(m_courtroom.emote()).picture);
        const viewport::Layer own{.picture = m_own->picture,
                                  .offset = shareOf(pairing.offset),
                                  .isMirrored = pairing.isFlipped,
                                  .look = m_courtroom.look()};
        figures.insert(pairing.isSpeakerInFront ? figures.size() : 0, own);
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
