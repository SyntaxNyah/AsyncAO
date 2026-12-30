// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/demoexport.h"

#include "app/demoplayer.h"
#include "app/demostage.h"
#include "app/offscreenwindow.h"
#include "app/videofile.h"
#include "audio/mixer.h"
#include "timing/timesource.h"
#include "ui/screen.h"
#include "values/savefile.h"

#include <QDir>
#include <QElapsedTimer>
#include <QFileInfo>
#include <QTimer>

#include <algorithm>
#include <utility>
#include <vector>

namespace ao::app {

using namespace Qt::StringLiterals;
using namespace std::chrono_literals;
using std::chrono::milliseconds;

namespace {

constexpr QLatin1StringView screenName("recording");
static_assert(std::ranges::all_of(config::Settings::videoRates, [](int rate) { return audio::mixRate % rate == 0; }));
// The scene is as high as in a window of usual size, so that texts are as large in it as the player knows them.
constexpr double sceneHeight = 640;
// How often it looks whether the files have come.
constexpr milliseconds loadTime{5};
constexpr int whole = 100;
// Between two pictures that are shown. All of them would only slow it down.
constexpr milliseconds shownTime{40};

} // namespace

class DemoExport::Work : public QObject
{
    Q_OBJECT

public:
    Work(const DemoExport &owner, const VideoFormat &format, const std::shared_ptr<const ui::Theme> &theme,
         const demo::Script &script)
        : m_player(owner.m_demo, owner.m_settings, owner.m_media, owner.m_assets, audio::AudioPlayer::Device::None,
                   m_time, script),
          m_window(format.size, format.size.height() / sceneHeight), m_pictures(owner.m_pictures),
          m_screen(theme, screenName, {}, m_window.contentItem(), m_time),
          m_stage(m_screen, m_player, m_pictures, this), m_format(format), m_video(owner.m_file, format),
          m_sound(2 * static_cast<std::size_t>(audio::mixRate / format.picturesPerSecond))
    {
        m_player.setRecorded();
        m_screen.setSize(m_window.contentItem()->size());
        connect(&m_stage, &DemoStage::changed, this, &Work::show);
        show();
        m_next.setSingleShot(true);
        connect(&m_next, &QTimer::timeout, this, &Work::goOn);
        connect(&m_video, &VideoFile::pictureWanted, this, [this] {
            if (!m_next.isActive()) {
                m_next.start(0ms);
            }
        });
        // Queued, as this goes with it.
        connect(&m_video, &VideoFile::finished, this, &Work::finished, Qt::QueuedConnection);
        connect(&m_video, &VideoFile::failed, this, &Work::failed, Qt::QueuedConnection);
    }
    Q_DISABLE_COPY_MOVE(Work)
    ~Work() override = default;

    [[nodiscard]] bool canDraw() const { return m_window.isValid(); }
    [[nodiscard]] const DemoPlayer &player() const { return m_player; }

Q_SIGNALS:
    void moved(int percent);
    void pictureMade(const QImage &picture);
    void finished();
    void failed(const QString &text);

private:
    void show()
    {
        ui::Model model;
        m_stage.addTo(model);
        m_screen.setModel(model);
    }

    [[nodiscard]] bool isLoading() const
    {
        return m_player.state() == DemoPlayer::State::Reading || m_player.isLoading() || m_pictures.isLoading(m_screen);
    }

    [[nodiscard]] timing::Clock::time_point timeOf(qint64 picture) const
    {
        return timing::Clock::time_point(timing::Clock::duration(1s) * picture / m_format.picturesPerSecond);
    }

    // The next picture, once everything for it is there.
    void goOn()
    {
        if (m_isOver || !m_video.wantsPicture()) {
            return;
        }
        if (m_player.state() == DemoPlayer::State::Failed) {
            m_isOver = true;
            Q_EMIT failed(m_player.problem());
            return;
        }
        if (isLoading()) {
            m_isSettled = false;
            m_next.start(loadTime);
            return;
        }
        if (!m_isSettled) {
            // What has come is taken first by everyone who waited for it.
            m_isSettled = true;
            m_next.start(0ms);
            return;
        }
        m_isSettled = false;
        if (!m_hasBegun) {
            m_hasBegun = true;
            m_player.play();
            m_next.start(0ms);
            return;
        }
        record();
    }

    void record()
    {
        if (m_picture > 0 && m_format.hasSound) {
            m_player.mixer().mix(m_sound, timeOf(m_picture - 1));
            m_video.addSound(m_sound);
        }
        if (!m_player.isPlaying()) {
            m_isOver = true;
            m_video.finish();
            return;
        }
        const QImage picture = m_window.draw();
        if (picture.isNull()) {
            m_isOver = true;
            Q_EMIT failed(tr("The graphics card gave no picture."));
            return;
        }
        ++m_picture;
        // What happens until the next picture; its files are waited for before that is drawn.
        m_time.moveTo(timeOf(m_picture));
        const milliseconds length = std::max(m_player.length(), 1ms);
        Q_EMIT moved(static_cast<int>(m_player.position() * whole / length));
        if (!m_sinceShown.isValid() || m_sinceShown.durationElapsed() >= shownTime) {
            m_sinceShown.start();
            Q_EMIT pictureMade(picture);
        }
        // Last, as it can ask for the next one.
        m_video.addPicture(picture);
    }

    // The last ones go first, and everything goes by the time.
    timing::SteppedTime m_time;
    DemoPlayer m_player;
    OffscreenWindow m_window;
    Pictures &m_pictures;
    ui::Screen m_screen;
    DemoStage m_stage;
    VideoFormat m_format;
    VideoFile m_video;
    QTimer m_next{this};
    // Of one picture.
    std::vector<float> m_sound;
    QElapsedTimer m_sinceShown;
    // How many are done.
    qint64 m_picture = 0;
    bool m_hasBegun = false;
    bool m_isSettled = false;
    bool m_isOver = false;
};

DemoExport::DemoExport(QString demo, config::Settings &settings, Media &media, Pictures &pictures, QString assets)
    : m_demo(std::move(demo)), m_settings(settings), m_media(media), m_pictures(pictures), m_assets(std::move(assets))
{
}

DemoExport::~DemoExport() = default;

milliseconds DemoExport::position() const
{
    return m_work != nullptr ? m_work->player().position() : 0ms;
}

std::optional<qsizetype> DemoExport::line() const
{
    return m_work != nullptr ? m_work->player().line() : std::nullopt;
}

QSize DemoExport::possibleSize(const QSize &size)
{
    const auto possible = [](int length) {
        // H.264 halves the colours both ways.
        return std::clamp(length, config::Settings::smallestVideo, config::Settings::largestVideo) / 2 * 2;
    };
    return {possible(size.width()), possible(size.height())};
}

QString DemoExport::usualFile() const
{
    const QFileInfo demo(m_demo);
    return values::unusedFile(demo.dir().filePath(demo.completeBaseName()), u".mp4"_s);
}

void DemoExport::start(const QString &file, const VideoFormat &format, const std::shared_ptr<const ui::Theme> &theme,
                       const demo::Script &script)
{
    if (m_state == State::Running) {
        return;
    }
    m_file = file;
    m_percent = 0;
    if (theme->screen(screenName) == nullptr) {
        end(State::Failed, tr("The theme has no screen \"%1\".").arg(screenName));
        return;
    }
    if (!VideoFile::isSupported()) {
        end(State::Failed, tr("This computer cannot make MP4 files with H.264 and AAC."));
        return;
    }
    m_work = std::make_unique<Work>(*this, format, theme, script);
    if (!m_work->canDraw()) {
        end(State::Failed, tr("Videos cannot be made without a graphics card."));
        return;
    }
    connect(m_work.get(), &Work::moved, this, [this](int percent) {
        if (std::exchange(m_percent, percent) != percent) {
            Q_EMIT changed();
        }
    });
    connect(m_work.get(), &Work::pictureMade, this, &DemoExport::pictureMade);
    connect(m_work.get(), &Work::finished, this, [this] { end(State::Done); }, Qt::QueuedConnection);
    connect(
        m_work.get(), &Work::failed, this, [this](const QString &text) { end(State::Failed, text); },
        Qt::QueuedConnection);
    m_state = State::Running;
    m_problem.clear();
    Q_EMIT changed();
}

void DemoExport::cancel()
{
    if (m_state == State::Running) {
        end(State::Idle);
    }
}

void DemoExport::end(State state, const QString &problem)
{
    m_work.reset();
    m_state = state;
    m_problem = problem;
    Q_EMIT changed();
}

} // namespace ao::app

#include "demoexport.moc"
#include "moc_demoexport.cpp"
