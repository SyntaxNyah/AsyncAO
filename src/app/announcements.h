// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "audio/audioplayer.h"
#include "courtroom/assetaddresses.h"
#include "courtroom/inifile.h"
#include "media/mediamanager.h"
#include "stage/sounds.h"
#include "stage/sprites.h"
#include "stage/stage.h"

#include <QObject>
#include <QString>

#include <optional>

namespace ao::app {

// Something large over the stage, like a verdict.
struct ShownAnnouncement
{
    // Counts all of the courtroom.
    int number = 0;
    ao2::RTAnimation animation = ao2::RTAnimation::custom;
    // Only of those a server has for itself.
    QString name;
    // What the server or the background brings for it; null leaves the look to the theme.
    stage::SpritePointer picture;
    // The server or the background also brings a sound for it.
    bool hasSound = false;
};

// What is announced to everyone. A background can bring pictures and sounds for that, as in AO2-Client: its design.ini
// names a folder in "misc".
class Announcements : public QObject
{
    Q_OBJECT

public:
    Announcements(const stage::Stage &stage, stage::Sprites &sprites, stage::Sounds &sounds, media::MediaManager &media,
                  audio::AudioPlayer &player);
    Q_DISABLE_COPY_MOVE(Announcements)
    ~Announcements() override;

    // To be called before Stage::setAssets().
    void setAssets(const courtroom::AssetAddresses &assets) { m_assets = assets; }
    void setTestimony(bool isRecorded);
    // The name is only for those a server has for itself.
    void announce(ao2::RTAnimation animation, const QString &name);

    // The one that shows right now.
    [[nodiscard]] const std::optional<ShownAnnouncement> &current() const { return m_current; }
    // The background's sign that a testimony is being recorded; null while none is, or when it has no such sign.
    [[nodiscard]] stage::SpritePointer testimony() const;
    [[nodiscard]] courtroom::PictureScaling scaling() const;
    // A file that says how things look or sound is not there yet.
    [[nodiscard]] bool isLoading() const { return m_searches > 0; }

Q_SIGNALS:
    void changed();

private:
    void onBackgroundChanged();
    void updateTestimony();
    // To be called once it is known whether there is a picture.
    void show(ShownAnnouncement announcement);
    [[nodiscard]] QString soundOf(ao2::RTAnimation animation, const QString &name) const;

    const stage::Stage &m_stage;
    stage::Sprites &m_sprites;
    stage::Sounds &m_sounds;
    media::MediaManager &m_media;
    audio::AudioPlayer &m_player;

    courtroom::AssetAddresses m_assets;
    bool m_recordsTestimony = false;
    // The background's folder; empty for none.
    QString m_folder;
    courtroom::IniFile m_soundNames;
    courtroom::IniFile m_folderFile;
    stage::SpritePointer m_testimony;

    std::optional<ShownAnnouncement> m_waiting;
    std::optional<ShownAnnouncement> m_current;
    int m_count = 0;
    int m_searches = 0;
    timing::Alarm m_end{m_stage.time(), this};
};

} // namespace ao::app
