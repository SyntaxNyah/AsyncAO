// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/emotepreview.h"

#include "stage/figurelayer.h"
#include "ui/flag.h"
#include "values/convert.h"

#include <QQuickWindow>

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
    : CourtroomPart(screen, courtroom, page)
{
    screen.embed(u"emote-preview"_s, m_viewport);
    m_rest.setSingleShot(true);
    m_rest.setInterval(restTime);
    connect(&m_rest, &QTimer::timeout, this, [this] { setHovered(m_restingOn); });
    m_handlers.onPreview({u"emotes"_s}, [this](const std::optional<QString> &emote) {
        const std::optional<int> number = emote ? values::numberIn(*emote) : std::nullopt;
        if (!number) {
            setHovered(std::nullopt);
            return;
        }
        if (m_courtroom.lookedAtEmote() || !m_courtroom.settings().showsEmotePreview()) {
            return;
        }
        if (m_hovered) {
            setHovered(*number - 1);
        } else {
            m_restingOn = *number - 1;
            m_rest.start();
        }
    });
    m_handlers.onNumber(u"emote.hold"_s, {{u"emotes"_s}}, [this](int number) {
        // Also when it is the same one, so that it begins again.
        m_character.clear();
        m_courtroom.lookAtEmote(number - 1);
        updatePreview();
    });
    m_handlers.onAction(u"emote.preview.play"_s, [this](const QString &name) {
        if (const auto kind = kindNamed(name); kind && m_isHeld && has(*kind)) {
            play(*kind);
        }
    });
    m_handlers.onAction(u"emote.preview.close"_s, [this](const QString &) { m_courtroom.lookAtEmote(std::nullopt); });
    connect(&m_courtroom, &Courtroom::changed, this, [this] {
        // Its emotes are gone, and the mouse never left them.
        if (m_character != m_courtroom.character()) {
            m_hovered.reset();
        }
        updatePreview();
        showPicture();
    });
    connect(&m_viewport, &QQuickItem::windowChanged, this, [this](QQuickWindow *window) {
        // It also leaves its window when the whole page goes, which must not show anything any more.
        if (window == nullptr) {
            return;
        }
        updatePreview();
        // Closed with its window, it does not come up somewhere else.
        connect(window, &QWindow::visibleChanged, this, [this, window](bool isVisible) {
            if (!isVisible && m_viewport.window() == window) {
                m_courtroom.lookAtEmote(std::nullopt);
            }
        });
    });
    connect(&m_courtroom.sprites(), &stage::Sprites::changed, this, [this](const stage::SpritePointer &sprite) {
        if (sprite == m_sprite) {
            show();
        } else if (sprite == m_afterText) {
            Q_EMIT changed();
        }
    });
    updatePreview();
}

void EmotePreview::setHovered(std::optional<qsizetype> emote)
{
    m_rest.stop();
    if (m_hovered != emote) {
        m_hovered = emote;
        updatePreview();
    }
}

void EmotePreview::updatePreview()
{
    const std::optional<qsizetype> held = m_courtroom.lookedAtEmote();
    if (held) {
        m_hovered.reset();
    }
    const qsizetype wanted = held.value_or(m_hovered.value_or(m_courtroom.emote()));
    const bool isHeld = held || !m_hovered;
    // The chosen one is only loaded where it is seen.
    const bool isWanted = isLookedAt() || m_viewport.window() != nullptr;
    if (!isWanted || wanted < 0 || wanted >= m_courtroom.emotes().size()) {
        if (!m_character.isEmpty()) {
            m_character.clear();
            m_isHeld = false;
            m_sprite.reset();
            m_afterText.reset();
            show();
        }
        return;
    }
    if (m_character == m_courtroom.character() && m_wanted == wanted && m_isHeld == isHeld) {
        return;
    }
    const bool goesOn = m_isHeld && isHeld;
    m_wanted = wanted;
    m_isHeld = isHeld;
    m_character = m_courtroom.character();
    if (isHeld) {
        m_afterText = picture(Kind::AfterText);
    }
    play(goesOn && has(m_kind) ? m_kind : Kind::Idle);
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

void EmotePreview::show()
{
    showPicture();
    Q_EMIT changed();
}

void EmotePreview::showPicture()
{
    if (m_sprite == nullptr) {
        m_viewport.setLayers({});
    } else {
        const courtroom::Emote emote = m_courtroom.emotes().value(m_wanted);
        // Again and again, also what plays only once on the stage.
        viewport::Layer layer = stage::figureLayer(m_sprite->picture.playing(0), m_courtroom.characterFile(),
                                                   m_kind == Kind::Preanimation ? emote.preanimation : emote.picture,
                                                   m_courtroom.stage().usualScaling());
        layer.start = m_start;
        layer.isMirrored = m_courtroom.pairing().isFlipped;
        layer.look = m_courtroom.look();
        m_viewport.setLayers({layer});
    }
}

void EmotePreview::addTo(ui::Model &model) const
{
    const QList<courtroom::Emote> &emotes = m_courtroom.emotes();
    const bool isShown = m_sprite != nullptr && m_wanted < emotes.size();
    model.texts.insert(u"emote.preview"_s, ui::flag(isShown && isLookedAt()));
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
