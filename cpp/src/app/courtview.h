#pragma once

#include "app/announcements.h"
#include "courtroom/serverstate.h"
#include "ui/screen.h"
#include "viewport/viewport.h"

#include <QObject>

#include <array>
#include <optional>

namespace ao::app {

// A side has just lost or won health.
struct HealthChange
{
    // Counts all of the courtroom.
    int number = 0;
    int before = 0;
};

struct CourtState
{
    bool recordsTestimony = false;
    // By the numbers of the penalty bars. Nothing until the server has told it.
    std::array<std::optional<int>, 2> health;
    // For a moment after it happened.
    std::array<std::optional<HealthChange>, 2> changes;
};

// Shows the health of both sides and the announcements that everyone sees.
class CourtView : public QObject
{
    Q_OBJECT

public:
    // The announcements and the stage outlive the page.
    CourtView(ui::Screen &screen, const Announcements &announcements, const stage::Stage &stage, QObject *page);
    Q_DISABLE_COPY_MOVE(CourtView)
    ~CourtView() override;

    void addTo(ui::Model &model, const CourtState &state) const;

private:
    void showPictures();

    const Announcements &m_announcements;
    const stage::Stage &m_stage;
    // The background's own ones, over the stage.
    viewport::Viewport m_announcement{nullptr, viewport::Viewport::Ground::Clear, m_stage.time()};
    viewport::Viewport m_testimony{nullptr, viewport::Viewport::Ground::Clear, m_stage.time()};
    int m_shownNumber = 0;
    stage::SpritePointer m_shownTestimony;
};

} // namespace ao::app
