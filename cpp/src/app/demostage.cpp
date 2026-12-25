#include "app/demostage.h"

#include "app/stagevalues.h"

namespace ao::app {

using namespace Qt::StringLiterals;

DemoStage::DemoStage(ui::Screen &screen, DemoPlayer &player, Pictures &pictures, QObject *parent)
    : QObject(parent), m_screen(screen), m_player(player),
      m_court(screen, player.announcements(), player.stage(), this), m_clocks(screen, this, player.time()),
      m_text(nullptr, player.time())
{
    connect(&m_screen, &ui::Screen::assetWanted, this,
            [this, &pictures](const QString &name) { pictures.showOfCourtroom(m_screen, name); });
    connect(&m_screen, &ui::Screen::soundWanted, &m_player, &DemoPlayer::playSound);
    connect(&m_player, &DemoPlayer::changed, this, &DemoStage::changed);
    connect(&m_player, &DemoPlayer::clocksChanged, this, [this] { m_clocks.setClocks(m_player.clocks()); });
    connect(&m_clocks, &ClockPanel::changed, this, &DemoStage::changed);
    connect(&m_player.stage(), &stage::Stage::textChanged, this, &DemoStage::showText);
    m_screen.embed(u"viewport"_s, m_player.viewport());
    m_screen.embed(u"effect"_s, m_player.overChatbox());
    m_screen.embed(u"sticker"_s, m_player.sticker());
    m_screen.embed(u"message"_s, m_text);
    m_clocks.setClocks(m_player.clocks());
    showText();
}

DemoStage::~DemoStage() = default;

void DemoStage::addTo(ui::Model &model) const
{
    model.texts.insert(stageValues(m_player.stage()));
    model.texts.insert(evidenceValues(m_player.shownEvidence(), m_player.assets()));
    m_court.addTo(model, m_player.courtState());
    m_clocks.addTo(model);
}

void DemoStage::showText()
{
    const stage::ShownText &shown = m_player.stage().text();
    m_text.show(shown);
    const QHash<QString, QString> values = textValues(shown);
    for (const auto &[name, value] : values.asKeyValueRange()) {
        m_screen.setValue(name, value);
    }
}

} // namespace ao::app

#include "moc_demostage.cpp"
