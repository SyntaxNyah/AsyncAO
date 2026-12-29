// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/session.h"

#include "app/demorecord.h"
#include "app/volumes.h"
#include "ui/flag.h"

#include <QLoggingCategory>

#include <utility>

namespace ao::app {

using namespace Qt::StringLiterals;

namespace {

Q_STATIC_LOGGING_CATEGORY(lcSound, "ao.app.sound", QtInfoMsg)

} // namespace

// A screen can hold on to the courtroom for a moment after the session has ended, and the courtroom needs its sound.
struct Session::Stage
{
    Stage(const std::shared_ptr<Room> &room, config::Settings &settings, passwords::PasswordStore &passwords,
          Inventory &inventory, ChatLogs &logs, media::MediaManager &media, audio::AudioPlayer::Device device)
        : player(device), volumes(settings, player), courtroom(room, settings, passwords, inventory, media, player),
          file(ChatLogs::start(room->server().name)), record(logs, *room, courtroom, settings, file),
          demo(logs, *room, settings, file)
    {
    }

    audio::AudioPlayer player;
    Volumes volumes;
    Courtroom courtroom;
    ChatLogFile file;
    ChatRecord record;
    DemoRecord demo;
};

Session::Session(int number, std::shared_ptr<Room> room, config::Settings &settings,
                 passwords::PasswordStore &passwords, Inventory &inventory, ChatLogs &logs, media::MediaManager &media,
                 audio::AudioPlayer::Device device)
    : m_number(number), m_room(std::move(room)),
      m_stage(std::make_shared<Stage>(m_room, settings, passwords, inventory, logs, media, device)),
      m_courtroom(m_stage, &m_stage->courtroom), m_places(std::make_shared<PanelPlaces>())
{
    connect(&m_stage->player, &audio::AudioPlayer::outputFailed, this, [](const QString &problem) {
        if (problem.isEmpty()) {
            qCInfo(lcSound) << "sound is on";
        } else {
            qCWarning(lcSound).noquote() << "no sound:" << problem;
        }
    });
    m_stage->volumes.connectApplicationState();
    connect(m_room.get(), &Room::changed, this, &Session::changed);
    connect(m_room.get(), &Room::entered, this, &Session::changed);
    connect(m_room.get(), &Room::awayChanged, this, &Session::changed);
    const auto useSettings = [this, &settings] { m_room->setReconnects(settings.reconnects()); };
    connect(&settings, &config::Settings::valueChanged, this, useSettings);
    useSettings();
    connect(m_room.get(), &Room::chatMessageReceived, this, [this] {
        if (!m_isInFront) {
            ++m_unread;
            Q_EMIT changed();
        }
    });
}

Session::~Session() = default;

void Session::setInFront(bool isInFront)
{
    if (m_isInFront == isInFront) {
        return;
    }
    m_isInFront = isInFront;
    m_unread = 0;
    updateMuted();
    if (!isInFront) {
        m_panels.reset();
    }
    Q_EMIT changed();
}

void Session::setQuiet(bool isQuiet)
{
    m_isQuiet = isQuiet;
    updateMuted();
}

void Session::updateMuted()
{
    m_stage->volumes.setSilent(!m_isInFront || m_isQuiet);
}

void Session::lose(const QString &reason)
{
    m_lostReason = reason.isEmpty() ? u"The connection was lost."_s : reason;
    Q_EMIT changed();
}

ui::Model::Entry Session::entry() const
{
    constexpr int mostShown = 99;
    const QString unread = m_unread > mostShown ? u"%1+"_s.arg(mostShown) : QString::number(m_unread);
    return {{u"id"_s, QString::number(m_number)},
            {u"name"_s, m_room->server().name},
            {u"character"_s, m_room->worn().isEmpty() ? m_room->characterName() : m_room->worn()},
            {u"unread"_s, m_unread > 0 ? unread : QString()},
            {u"on"_s, ui::flag(m_isInFront)},
            {u"added"_s, ui::flag(!m_room->isFirstPlayer())},
            {u"away"_s, ui::flag(m_room->isAway())},
            {u"lost"_s, ui::flag(isLost())}};
}

} // namespace ao::app

#include "moc_session.cpp"
