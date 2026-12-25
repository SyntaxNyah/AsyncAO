#include "app/emotepreview.h"

#include "ui/condition.h"

#include <chrono>

namespace ao::app {

using namespace Qt::StringLiterals;
using namespace std::chrono_literals;

namespace {

constexpr auto restTime = 250ms;

} // namespace

EmotePreview::EmotePreview(ui::Screen &screen, Courtroom &courtroom, QObject *page)
    : QObject(page), m_courtroom(courtroom), m_handlers(screen, this)
{
    screen.embed(u"emote-preview"_s, m_viewport);
    m_rest.setSingleShot(true);
    m_rest.setInterval(restTime);
    connect(&m_rest, &QTimer::timeout, this, &EmotePreview::look);
    m_handlers.onAction(u"emote.look"_s, [this](const QString &number) {
        if (!m_courtroom.settings().showsEmotePreview()) {
            return;
        }
        m_wanted = number.toLongLong() - 1;
        if (m_character.isEmpty()) {
            m_rest.start();
        } else {
            look();
        }
    });
    m_handlers.onAction(u"emote.leave"_s, [this](const QString &) { leave(); });
    connect(&m_courtroom, &Courtroom::changed, this, [this] {
        // Its emotes are gone, and the mouse never left them.
        if (!m_character.isEmpty() && m_character != m_courtroom.character()) {
            leave();
        }
    });
    connect(&m_courtroom.sprites(), &stage::Sprites::changed, this, [this](const stage::SpritePointer &sprite) {
        if (sprite == m_sprite) {
            show();
        }
    });
}

EmotePreview::~EmotePreview() = default;

void EmotePreview::look()
{
    const QList<courtroom::Emote> &emotes = m_courtroom.emotes();
    if (m_wanted < 0 || m_wanted >= emotes.size()) {
        leave();
        return;
    }
    m_character = m_courtroom.character();
    m_sprite = m_courtroom.sprites().get(
        m_courtroom.room().assets().emote(m_character, emotes.at(m_wanted).picture, courtroom::EmotePicture::Idle),
        media::Group::Sprite);
    show();
}

void EmotePreview::leave()
{
    m_rest.stop();
    if (m_character.isEmpty()) {
        return;
    }
    m_character.clear();
    m_sprite.reset();
    show();
}

void EmotePreview::show()
{
    if (m_sprite == nullptr) {
        m_viewport.setLayers({});
    } else {
        m_viewport.setLayers({{.picture = m_sprite->picture,
                               .isMirrored = m_courtroom.pairing().isFlipped,
                               .look = m_courtroom.look()}});
    }
    Q_EMIT changed();
}

void EmotePreview::addTo(ui::Model &model) const
{
    const QList<courtroom::Emote> &emotes = m_courtroom.emotes();
    const bool isShown = m_sprite != nullptr && m_wanted < emotes.size();
    model.texts.insert(u"emote.preview"_s, ui::flag(isShown));
    model.texts.insert(u"emote.preview.name"_s, isShown ? emotes.at(m_wanted).name : QString());
    model.texts.insert(u"emote.preview.missing"_s,
                       ui::flag(isShown && m_sprite->isDone && m_sprite->picture.isEmpty()));
}

} // namespace ao::app

#include "moc_emotepreview.cpp"
