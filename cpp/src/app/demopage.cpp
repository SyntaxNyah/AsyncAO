#include "app/demopage.h"

#include "app/stagevalues.h"
#include "ui/condition.h"

#include <chrono>
#include <utility>

namespace ao::app {

using namespace Qt::StringLiterals;
using std::chrono::milliseconds;
using ui::flag;

namespace {

QString textOf(milliseconds time)
{
    const auto minutes = std::chrono::floor<std::chrono::minutes>(time);
    const auto seconds = std::chrono::floor<std::chrono::seconds>(time - minutes);
    const auto hours = std::chrono::floor<std::chrono::hours>(minutes);
    constexpr int digits = 2;
    constexpr int decimal = 10;
    const QString rest = u"%1:%2"_s.arg((minutes - hours).count(), digits, decimal, QChar(u'0'))
                             .arg(seconds.count(), digits, decimal, QChar(u'0'));
    return hours.count() > 0 ? u"%1:%2"_s.arg(hours.count()).arg(rest) : rest;
}

QString idOf(qsizetype line)
{
    return u"demo-line-%1"_s.arg(line);
}

} // namespace

DemoPage::DemoPage(ui::Screen &screen, std::shared_ptr<DemoPlayer> player, config::Settings &settings,
                   Pictures &pictures)
    : QObject(&screen), m_screen(screen), m_player(std::move(player)), m_settings(settings),
      m_court(screen, m_player->announcements(), m_player->stage(), this), m_clocks(screen, this),
      m_assets(settings.demoAssets())
{
    handleInput();
    connect(&m_screen, &ui::Screen::assetWanted, this,
            [this, &pictures](const QString &name) { pictures.showOfCourtroom(m_screen, name); });
    connect(&m_screen, &ui::Screen::soundWanted, m_player.get(), &DemoPlayer::playSound);
    connect(m_player.get(), &DemoPlayer::changed, this, &DemoPage::show);
    connect(m_player.get(), &DemoPlayer::moved, this, &DemoPage::showPosition);
    connect(m_player.get(), &DemoPlayer::lineChanged, this, &DemoPage::showLine);
    connect(m_player.get(), &DemoPlayer::clocksChanged, this, [this] { m_clocks.setClocks(m_player->clocks()); });
    connect(&m_clocks, &ClockPanel::changed, this, &DemoPage::show);
    connect(&m_player->stage(), &stage::Stage::textChanged, this, &DemoPage::showText);
    m_screen.embed(u"viewport"_s, m_player->viewport());
    m_screen.embed(u"effect"_s, m_player->overChatbox());
    m_screen.embed(u"sticker"_s, m_player->sticker());
    m_screen.embed(u"message"_s, m_text);
    m_clocks.setClocks(m_player->clocks());
    showLine();
    showText();
    m_screen.focus(u"demo-play"_s);
}

DemoPage::~DemoPage() = default;

void DemoPage::handleInput()
{
    m_handlers.onAction(u"demo.play"_s,
                        [this](const QString &) { m_player->isPlaying() ? m_player->pause() : m_player->play(); });
    m_handlers.onAction(u"demo.stop"_s, [this](const QString &) { m_player->stop(); });
    m_handlers.onAction(u"demo.next"_s, [this](const QString &) { m_player->nextMessage(); });
    m_handlers.onAction(u"demo.previous"_s, [this](const QString &) { m_player->previousMessage(); });
    m_handlers.onAction(u"demo.line"_s, [this](const QString &line) { m_player->goToLine(line.toLongLong()); });
    m_handlers.onValue(u"demo.position"_s, [this](const QString &position) {
        m_player->seek(milliseconds(static_cast<qint64>(position.toDouble())));
    });
    m_handlers.onValue(u"demo.skipsPauses"_s,
                       [this](const QString &isOn) { m_settings.demoSkipsPauses.set(ui::isTrue(isOn)); });
    m_handlers.onValue(u"demo.assets"_s, [this](const QString &address) { m_assets = address; });
    m_handlers.onAction(u"demo.assets.use"_s,
                        [this](const QString &) { m_settings.demoAssets.set(m_assets.trimmed()); });
}

void DemoPage::listLines()
{
    for (const DemoLine &line : m_player->lines()) {
        m_lines.append({{u"id"_s, QString::number(m_lines.size())},
                        {u"time"_s, textOf(line.time)},
                        {u"name"_s, line.name},
                        {u"text"_s, line.text},
                        {u"message"_s, flag(line.kind == DemoLine::Kind::Message)},
                        {u"song"_s, flag(line.kind == DemoLine::Kind::Song)},
                        {u"ooc"_s, flag(line.kind == DemoLine::Kind::Ooc)},
                        {u"on"_s, flag(false)}});
    }
}

ui::Model DemoPage::model() const
{
    ui::Model model;
    const DemoPlayer::State state = m_player->state();
    model.texts = {{u"demo.name"_s, m_player->name()},
                   {u"demo.reading"_s, flag(state == DemoPlayer::State::Reading)},
                   {u"demo.unready"_s, flag(state != DemoPlayer::State::Ready)},
                   {u"demo.problem"_s, m_player->problem()},
                   {u"demo.playing"_s, flag(m_player->isPlaying())},
                   {u"demo.position"_s, QString::number(m_player->position().count())},
                   {u"demo.time"_s, textOf(m_player->position())},
                   {u"demo.length"_s, QString::number(m_player->length().count())},
                   {u"demo.length.time"_s, textOf(m_player->length())},
                   {u"demo.skipsPauses"_s, flag(m_settings.demoSkipsPauses())},
                   {u"demo.assets"_s, m_assets},
                   {u"demo.assets.wanted"_s, flag(state == DemoPlayer::State::Ready && !m_player->knowsAssets())}};
    model.texts.insert(stageValues(m_player->stage()));
    model.texts.insert(evidenceValues(m_player->shownEvidence(), m_player->assets()));
    m_court.addTo(model, m_player->courtState());
    m_clocks.addTo(model);
    model.lists.insert(u"demo.lines"_s, m_lines);
    return model;
}

void DemoPage::show()
{
    if (m_lines.isEmpty() && !m_player->lines().isEmpty()) {
        showLine();
        return;
    }
    m_screen.setModel(model());
}

void DemoPage::showLine()
{
    if (m_lines.isEmpty()) {
        listLines();
    }
    const std::optional<qsizetype> line = m_player->line();
    if (m_marked) {
        m_lines[*m_marked].insert(u"on"_s, flag(false));
    }
    m_marked = line;
    if (line) {
        m_lines[*line].insert(u"on"_s, flag(true));
        m_screen.reveal(idOf(*line));
    }
    m_screen.setModel(model());
}

void DemoPage::showPosition()
{
    m_screen.setValue(u"demo.position"_s, QString::number(m_player->position().count()));
    m_screen.setValue(u"demo.time"_s, textOf(m_player->position()));
}

void DemoPage::showText()
{
    const stage::ShownText &shown = m_player->stage().text();
    m_text.show(shown);
    const QHash<QString, QString> values = textValues(shown);
    for (const auto &[name, value] : values.asKeyValueRange()) {
        m_screen.setValue(name, value);
    }
}

} // namespace ao::app

#include "moc_demopage.cpp"
