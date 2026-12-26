#include "app/demostage.h"

#include "app/stagevalues.h"

namespace ao::app {

using namespace Qt::StringLiterals;

DemoStage::DemoStage(ui::Screen &screen, DemoPlayer &player, Pictures &pictures, QObject *parent)
    : QObject(parent), m_screen(screen), m_player(player),
      m_court(screen, player.announcements(), player.stage(), this), m_clocks(screen, this, player.time()),
      m_view(screen, player.stage(),
             {.viewport = &player.viewport(),
              .overChatbox = &player.overChatbox(),
              .sticker = &player.sticker(),
              .comment = &player.comment()},
             this, player.time())
{
    connect(&m_screen, &ui::Screen::assetWanted, this,
            [this, &pictures](const QString &name) { pictures.showOfCourtroom(m_screen, name); });
    connect(&m_screen, &ui::Screen::soundWanted, &m_player, &DemoPlayer::playSound);
    connect(&m_player, &DemoPlayer::changed, this, &DemoStage::changed);
    connect(&m_player.stage().comments(), &stage::Comments::changed, this, &DemoStage::changed);
    connect(&m_player, &DemoPlayer::clocksChanged, this, [this] { m_clocks.setClocks(m_player.clocks()); });
    connect(&m_clocks, &ClockPanel::changed, this, &DemoStage::changed);
    m_clocks.setClocks(m_player.clocks());
}

DemoStage::~DemoStage() = default;

void DemoStage::addTo(ui::Model &model) const
{
    model.texts.insert(stageValues(m_player.stage()));
    model.texts.insert(evidenceValues(m_player.shownEvidence(), m_player.assets()));
    m_court.addTo(model, m_player.courtState());
    m_clocks.addTo(model);
}

} // namespace ao::app

#include "moc_demostage.cpp"
