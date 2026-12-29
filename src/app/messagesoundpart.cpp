// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/messagesoundpart.h"

#include "ui/flag.h"

#include <algorithm>

namespace ao::app {

using namespace Qt::StringLiterals;
using ui::flag;

MessageSoundPart::MessageSoundPart(ui::Screen &screen, Courtroom &courtroom, QObject *page)
    : CourtroomPart(screen, courtroom, page)
{
    connect(&m_courtroom.messageSound(), &MessageSoundChoice::changed, this, &MessageSoundPart::changed);
    connect(&m_list, &OpenState::changed, this, [this] {
        m_search.clear();
        Q_EMIT changed();
        if (m_list.isOpen()) {
            m_search.focus();
        }
    });
    connect(&m_search, &SearchText::changed, this, &MessageSoundPart::changed);
    m_handlers.onAction(u"sounds.usual"_s, [this](const QString &) { choose(std::nullopt); });
    m_handlers.onAction(u"sounds.silent"_s, [this](const QString &) { choose(QString()); });
    m_handlers.onAction(u"sounds.pick"_s, {{u"sounds.list"_s, u"sound"_s}},
                        [this](const QString &sound) { choose(sound); });
    m_handlers.onAction(u"sounds.play"_s, {{u"sounds.list"_s, u"sound"_s}},
                        [this](const QString &sound) { m_courtroom.playSound(sound); });
    m_handlers.onAction(u"sounds.play-text"_s,
                        [this](const QString &) { m_courtroom.playSound(m_search.text().trimmed()); });
    m_handlers.onAction(u"sounds.pick-text"_s, [this](const QString &) {
        if (const QString sound = m_search.text().trimmed(); !sound.isEmpty()) {
            choose(sound);
        }
    });
    // In the order of the menu: the emote's own, none, the list.
    onStep(u"sounds"_s, [this](int step) {
        if (!m_courtroom.room().character()) {
            return;
        }
        QList<std::optional<QString>> choices{std::nullopt, QString()};
        const QList<courtroom::ListedSound> sounds = m_courtroom.messageSound().list();
        for (const courtroom::ListedSound &sound : sounds) {
            choices.append(sound.sound);
        }
        const qsizetype place = std::max(choices.indexOf(m_courtroom.messageSound().chosen()), qsizetype(0));
        m_courtroom.messageSound().choose(choices.at(stepFrom(place, step, choices.size())));
    });
    m_handlers.onValue(u"sounds.always"_s, [this](const QString &isOn) {
        m_courtroom.settings().soundWithoutPreanimation.set(ui::isTrue(isOn));
        Q_EMIT changed();
    });
}

void MessageSoundPart::choose(const std::optional<QString> &sound)
{
    m_list.close();
    m_courtroom.messageSound().choose(sound);
    goOnWriting();
}

QList<ui::Model::Entry> MessageSoundPart::found() const
{
    QList<ui::Model::Entry> entries;
    const auto &chosen = m_courtroom.messageSound().chosen();
    const QList<courtroom::ListedSound> sounds = m_courtroom.messageSound().list();
    for (const courtroom::ListedSound &sound : sounds) {
        if (m_search.finds(sound.title + u' ' + sound.sound)) {
            entries.append({{u"id"_s, QString::number(entries.size() + 1)},
                            {u"sound"_s, sound.sound},
                            {u"title"_s, sound.title},
                            {u"on"_s, flag(chosen == sound.sound)}});
        }
    }
    return entries;
}

void MessageSoundPart::addTo(ui::Model &model) const
{
    const auto &chosen = m_courtroom.messageSound().chosen();
    model.texts.insert(u"sounds.off"_s, flag(!m_courtroom.room().character()));
    m_list.addTo(model);
    model.texts.insert(u"sounds.changed"_s, flag(chosen.has_value()));
    model.texts.insert(u"sounds.usual"_s, flag(!chosen));
    model.texts.insert(u"sounds.silenced"_s, flag(chosen == QString()));
    m_search.addTo(model);
    model.texts.insert(u"sounds.always"_s, flag(m_courtroom.settings().soundWithoutPreanimation()));
    const QList<courtroom::ListedSound> sounds = m_courtroom.messageSound().list();
    const auto chosenSound = std::ranges::find(sounds, chosen.value_or(QString()), &courtroom::ListedSound::sound);
    model.texts.insert(u"sounds.chosen"_s,
                       chosenSound != sounds.end() ? chosenSound->title : chosen.value_or(QString()));
    // A server can have thousands.
    model.lists.insert(u"sounds.list"_s, m_list.isOpen() ? found() : QList<ui::Model::Entry>());
}

} // namespace ao::app

#include "moc_messagesoundpart.cpp"
