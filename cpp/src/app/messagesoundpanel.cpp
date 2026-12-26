#include "app/messagesoundpanel.h"

#include "ui/condition.h"

#include <algorithm>

namespace ao::app {

using namespace Qt::StringLiterals;
using ui::flag;

MessageSoundPanel::MessageSoundPanel(ui::Screen &screen, Courtroom &courtroom, QObject *page)
    : QObject(page), m_screen(screen), m_courtroom(courtroom)
{
    connect(&m_courtroom.messageSound(), &MessageSound::changed, this, &MessageSoundPanel::changed);
    m_handlers.onAction(u"sounds.list"_s, [this](const QString &) {
        m_isOpen = !m_isOpen;
        m_text.clear();
        Q_EMIT changed();
        if (m_isOpen) {
            m_screen.focus(u"sounds-text"_s);
        }
    });
    handleSearch(m_handlers, m_screen, {.value = u"sounds.text"_s, .clear = u"sounds.clear"_s, .id = u"sounds-text"_s},
                 [this](const QString &text) {
                     m_text = text;
                     Q_EMIT changed();
                 });
    m_handlers.onAction(u"sounds.usual"_s, [this](const QString &) { choose(std::nullopt); });
    m_handlers.onAction(u"sounds.silent"_s, [this](const QString &) { choose(QString()); });
    m_handlers.onAction(u"sounds.pick"_s, [this](const QString &sound) { choose(sound); });
    m_handlers.onAction(u"sounds.play"_s, [this](const QString &sound) { m_courtroom.playSound(sound); });
    m_handlers.onAction(u"sounds.play-text"_s, [this](const QString &) { m_courtroom.playSound(m_text.trimmed()); });
    m_handlers.onAction(u"sounds.pick-text"_s, [this](const QString &) {
        if (const QString sound = m_text.trimmed(); !sound.isEmpty()) {
            choose(sound);
        }
    });
    m_handlers.onValue(u"sounds.always"_s, [this](const QString &isOn) {
        m_courtroom.settings().soundWithoutPreanimation.set(ui::isTrue(isOn));
        Q_EMIT changed();
    });
}

MessageSoundPanel::~MessageSoundPanel() = default;

void MessageSoundPanel::choose(const std::optional<QString> &sound)
{
    m_isOpen = false;
    m_courtroom.messageSound().choose(sound);
    m_screen.focus(u"say"_s);
}

QList<ui::Model::Entry> MessageSoundPanel::found() const
{
    QList<ui::Model::Entry> entries;
    const QString search = m_text.trimmed();
    const auto &chosen = m_courtroom.messageSound().chosen();
    const QList<courtroom::ListedSound> sounds = m_courtroom.messageSound().list();
    for (const courtroom::ListedSound &sound : sounds) {
        if (sound.title.contains(search, Qt::CaseInsensitive) || sound.sound.contains(search, Qt::CaseInsensitive)) {
            entries.append({{u"id"_s, QString::number(entries.size() + 1)},
                            {u"sound"_s, sound.sound},
                            {u"title"_s, sound.title},
                            {u"on"_s, flag(chosen == sound.sound)}});
        }
    }
    return entries;
}

void MessageSoundPanel::addTo(ui::Model &model) const
{
    const auto &chosen = m_courtroom.messageSound().chosen();
    model.texts.insert(u"sounds.off"_s, flag(!m_courtroom.room().character()));
    model.texts.insert(u"sounds.open"_s, flag(m_isOpen));
    model.texts.insert(u"sounds.changed"_s, flag(chosen.has_value()));
    model.texts.insert(u"sounds.usual"_s, flag(!chosen));
    model.texts.insert(u"sounds.silenced"_s, flag(chosen == QString()));
    model.texts.insert(u"sounds.text"_s, m_text);
    model.texts.insert(u"sounds.always"_s, flag(m_courtroom.settings().soundWithoutPreanimation()));
    const QList<courtroom::ListedSound> sounds = m_courtroom.messageSound().list();
    const auto known = std::ranges::find(sounds, chosen.value_or(QString()), &courtroom::ListedSound::sound);
    model.texts.insert(u"sounds.chosen"_s, known != sounds.end() ? known->title : chosen.value_or(QString()));
    // A server can have thousands.
    model.lists.insert(u"sounds.list"_s, m_isOpen ? found() : QList<ui::Model::Entry>());
}

} // namespace ao::app

#include "moc_messagesoundpanel.cpp"
