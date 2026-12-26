#include "app/emotepreview.h"

#include "ui/condition.h"

#include <algorithm>
#include <array>
#include <chrono>
#include <utility>

namespace ao::app {

using namespace Qt::StringLiterals;
using namespace std::chrono_literals;

namespace {

constexpr auto restTime = 250ms;

} // namespace

constinit const std::array<std::pair<QLatin1StringView, EmotePreview::Kind>, 4> EmotePreview::kinds{
    {{"preanimation"_L1, Kind::Preanimation},
     {"idle"_L1, Kind::Idle},
     {"talking"_L1, Kind::Talking},
     {"after"_L1, Kind::AfterText}}};

std::optional<EmotePreview::Kind> EmotePreview::kindNamed(const QString &name)
{
    const auto kind = std::ranges::find(kinds, name, &std::pair<QLatin1StringView, Kind>::first);
    return kind != kinds.end() ? std::optional(kind->second) : std::nullopt;
}

EmotePreview::EmotePreview(ui::Screen &screen, Courtroom &courtroom, QObject *page)
    : QObject(page), m_courtroom(courtroom), m_handlers(screen, this)
{
    screen.embed(u"emote-preview"_s, m_viewport);
    m_rest.setSingleShot(true);
    m_rest.setInterval(restTime);
    connect(&m_rest, &QTimer::timeout, this, &EmotePreview::look);
    m_handlers.onAction(u"emote.look"_s, [this](const QString &number) {
        if (m_isHeld || !m_courtroom.settings().showsEmotePreview()) {
            return;
        }
        m_wanted = number.toLongLong() - 1;
        if (m_character.isEmpty()) {
            m_rest.start();
        } else {
            look();
        }
    });
    m_handlers.onAction(u"emote.leave"_s, [this](const QString &) {
        if (!m_isHeld) {
            leave();
        }
    });
    m_handlers.onAction(u"emote.hold"_s, [this](const QString &number) { hold(number.toLongLong() - 1); });
    m_handlers.onAction(u"emote.preview.play"_s, [this](const QString &name) {
        if (const auto kind = kindNamed(name); kind && m_isHeld && has(*kind)) {
            play(*kind);
        }
    });
    m_handlers.onAction(u"emote.preview.close"_s, [this](const QString &) { leave(); });
    connect(&m_courtroom, &Courtroom::changed, this, [this] {
        // Its emotes are gone, and the mouse never left them.
        if (!m_character.isEmpty() && m_character != m_courtroom.character()) {
            leave();
        }
    });
    connect(&m_courtroom.sprites(), &stage::Sprites::changed, this, [this](const stage::SpritePointer &sprite) {
        if (sprite == m_sprite) {
            show();
        } else if (sprite == m_afterText) {
            Q_EMIT changed();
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
    play(Kind::Idle);
}

void EmotePreview::hold(qsizetype emote)
{
    if (emote < 0 || emote >= m_courtroom.emotes().size()) {
        return;
    }
    m_rest.stop();
    m_wanted = emote;
    m_isHeld = true;
    m_character = m_courtroom.character();
    m_afterText = picture(Kind::AfterText);
    play(Kind::Idle);
}

void EmotePreview::play(Kind kind)
{
    m_kind = kind;
    m_sprite = picture(kind);
    m_start = m_viewport.now();
    show();
}

stage::SpritePointer EmotePreview::picture(Kind kind) const
{
    const courtroom::Emote &emote = m_courtroom.emotes().at(m_wanted);
    const courtroom::AssetAddresses &assets = m_courtroom.room().assets();
    const auto names = [&] -> QList<QUrl> {
        switch (kind) {
        case Kind::Preanimation:
            return {assets.preanimation(m_character, emote.preanimation)};
        case Kind::Idle:
            break;
        case Kind::Talking:
            return assets.emote(m_character, emote.picture, courtroom::EmotePicture::Talking);
        case Kind::AfterText:
            return assets.emote(m_character, emote.picture, courtroom::EmotePicture::AfterText);
        }
        return assets.emote(m_character, emote.picture, courtroom::EmotePicture::Idle);
    }();
    return m_courtroom.sprites().get(names, media::Group::Sprite);
}

bool EmotePreview::has(Kind kind) const
{
    if (kind == Kind::Preanimation) {
        const QString name = m_courtroom.emotes().at(m_wanted).preanimation;
        return !name.isEmpty() && name != u"-";
    }
    return kind != Kind::AfterText || stage::hasPicture(m_afterText);
}

void EmotePreview::leave()
{
    m_rest.stop();
    if (m_character.isEmpty()) {
        return;
    }
    m_character.clear();
    m_isHeld = false;
    m_sprite.reset();
    m_afterText.reset();
    show();
}

void EmotePreview::show()
{
    if (m_sprite == nullptr) {
        m_viewport.setLayers({});
    } else {
        // Again and again, also what plays only once on the stage.
        m_viewport.setLayers({{.picture = m_sprite->picture.playing(0),
                               .start = m_start,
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
    const bool isHeld = isShown && m_isHeld;
    model.texts.insert(u"emote.preview.held"_s, ui::flag(isHeld));
    for (const auto &[name, kind] : kinds) {
        model.texts.insert(u"emote.preview."_s + name, ui::flag(isHeld && kind == m_kind));
        model.texts.insert(u"emote.preview.can."_s + name, ui::flag(isHeld && has(kind)));
    }
}

} // namespace ao::app

#include "moc_emotepreview.cpp"
