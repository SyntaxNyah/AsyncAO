#include "app/announcements.h"

#include <algorithm>
#include <array>
#include <chrono>
#include <utility>

namespace ao::app {

using namespace Qt::StringLiterals;

namespace {

// For those that do not say themselves how long they are.
constexpr std::chrono::milliseconds usualTime{4000};
constexpr std::chrono::milliseconds longestTime{30000};

// What AO2-Client calls them.
struct Files
{
    ao2::RTAnimation animation;
    QLatin1StringView picture;
    std::array<QLatin1StringView, 2> sounds;
};
constexpr std::array files{
    Files{.animation = ao2::RTAnimation::witness_testimony,
          .picture = "witnesstestimony_bubble"_L1,
          .sounds = {"witness_testimony"_L1, "witnesstestimony"_L1}},
    Files{.animation = ao2::RTAnimation::cross_examination,
          .picture = "crossexamination_bubble"_L1,
          .sounds = {"cross_examination"_L1, "crossexamination"_L1}},
    Files{.animation = ao2::RTAnimation::not_guilty,
          .picture = "notguilty_bubble"_L1,
          .sounds = {"not_guilty"_L1, "notguilty"_L1}},
    Files{.animation = ao2::RTAnimation::guilty, .picture = "guilty_bubble"_L1, .sounds = {"guilty"_L1, ""_L1}},
};
constexpr QLatin1StringView testimonyPicture{"testimony"};

bool hasPicture(const stage::SpritePointer &sprite)
{
    return sprite != nullptr && !sprite->picture.isEmpty();
}

} // namespace

Announcements::Announcements(const stage::Stage &stage, stage::Sprites &sprites, stage::Sounds &sounds,
                             media::MediaManager &media, audio::Player &player)
    : m_stage(stage), m_sprites(sprites), m_sounds(sounds), m_media(media), m_player(player)
{
    connect(&stage, &stage::Stage::backgroundFileChanged, this, &Announcements::followBackground);
    connect(&sprites, &stage::Sprites::changed, this, [this](const stage::SpritePointer &sprite) {
        if (m_waiting && sprite == m_waiting->picture && sprite->isDone) {
            show(*std::exchange(m_waiting, std::nullopt));
        } else if (sprite == m_testimony && sprite->isDone) {
            Q_EMIT changed();
        }
    });
    connect(&m_end, &timing::Alarm::rang, this, [this] {
        m_current.reset();
        Q_EMIT changed();
    });
}

Announcements::~Announcements() = default;

void Announcements::followBackground()
{
    const QString folder = m_assets.isEmpty() ? QString() : m_stage.backgroundFile().folder();
    if (folder == m_folder) {
        return;
    }
    m_folder = folder;
    m_soundNames = {};
    m_folderFile = {};
    m_testimony.reset();
    followTestimony();
    if (folder.isEmpty()) {
        return;
    }
    const auto readInto = [this, folder](courtroom::IniFile &file, const QString &name) {
        ++m_searches;
        m_media.get({.name = m_assets.shared(folder, name), .otherSpellings = {}, .group = media::Group::Exact})
            .then(this, [this, folder, &file](const media::MediaResult &found) {
                --m_searches;
                if (found && folder == m_folder) {
                    file = courtroom::IniFile(found->bytes);
                }
            });
    };
    readInto(m_soundNames, u"courtroom_sounds.ini"_s);
    readInto(m_folderFile, u"config.ini"_s);
    // So that a verdict does not have to wait for its picture. Decoded, all of them would take a lot of memory.
    for (const Files &each : files) {
        (void)m_media.get(
            {.name = m_assets.shared(folder, each.picture), .otherSpellings = {}, .group = media::Group::Picture});
    }
}

void Announcements::setTestimony(bool isRecorded)
{
    m_recordsTestimony = isRecorded;
    followTestimony();
}

void Announcements::followTestimony()
{
    const bool isWanted = m_recordsTestimony && !m_folder.isEmpty();
    if (isWanted == (m_testimony != nullptr)) {
        return;
    }
    m_testimony
        = isWanted ? m_sprites.get({m_assets.shared(m_folder, testimonyPicture)}, media::Group::Picture) : nullptr;
    Q_EMIT changed();
}

stage::SpritePointer Announcements::testimony() const
{
    return hasPicture(m_testimony) && m_testimony->isDone ? m_testimony : nullptr;
}

courtroom::PictureScaling Announcements::scaling() const
{
    return courtroom::pictureScaling(m_folderFile.value(QString(), u"scaling"_s));
}

QString Announcements::soundOf(ao2::RTAnimation animation, const QString &name) const
{
    if (animation == ao2::RTAnimation::custom) {
        return name;
    }
    const auto *const known = std::ranges::find(files, animation, &Files::animation);
    if (known == files.end()) {
        return {};
    }
    const QString first = m_soundNames.value(QString(), known->sounds.front());
    return first.isEmpty() ? m_soundNames.value(QString(), known->sounds.back()) : first;
}

void Announcements::announce(ao2::RTAnimation animation, const QString &name)
{
    Announcement next{.number = ++m_count, .animation = animation, .name = name, .picture = nullptr, .hasSound = false};
    m_waiting.reset();
    QList<QUrl> pictures;
    const auto *const known = std::ranges::find(files, animation, &Files::animation);
    const QString picture = known != files.end() ? QString(known->picture) : name;
    if (!m_folder.isEmpty() && !picture.isEmpty()) {
        pictures.append(m_assets.shared(m_folder, picture));
    }
    if (animation == ao2::RTAnimation::custom && !picture.isEmpty() && !m_assets.isEmpty()) {
        pictures.append(m_assets.shared(u"default"_s, picture));
        pictures.append(m_assets.unsorted(picture));
    }
    if (!pictures.isEmpty()) {
        next.picture = m_sprites.get(pictures, media::Group::Picture);
        if (!next.picture->isDone) {
            m_waiting = next;
            return;
        }
    }
    show(next);
}

void Announcements::show(Announcement announcement)
{
    std::chrono::milliseconds time = usualTime;
    if (!hasPicture(announcement.picture)) {
        announcement.picture.reset();
    } else if (announcement.picture->picture.size() > 1) {
        time = std::min(std::chrono::ceil<std::chrono::milliseconds>(announcement.picture->picture.length()),
                        longestTime);
    }
    if (const QString sound = soundOf(announcement.animation, announcement.name); !sound.isEmpty()) {
        announcement.hasSound = true;
        m_sounds.get({m_assets.sound(sound)}, media::Group::Sound).then(this, [this](const audio::SoundPointer &found) {
            if (found != nullptr) {
                m_player.play(audio::Group::Effects, found);
            }
        });
    }
    m_current = std::move(announcement);
    m_end.start(time);
    Q_EMIT changed();
}

} // namespace ao::app

#include "moc_announcements.cpp"
