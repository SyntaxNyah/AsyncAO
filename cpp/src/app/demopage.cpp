#include "app/demopage.h"

#include "app/stagevalues.h"
#include "ui/condition.h"
#include "values/search.h"

#include <QDir>
#include <QTime>

#include <algorithm>
#include <chrono>
#include <utility>

namespace ao::app {

using namespace Qt::StringLiterals;
using std::chrono::milliseconds;
using ui::flag;

namespace {

constexpr const auto &videoRates = config::Settings::videoRates;
QString textOf(milliseconds time)
{
    const auto hours = std::chrono::floor<std::chrono::hours>(time);
    const QString rest = QTime::fromMSecsSinceStartOfDay(static_cast<int>((time - hours).count())).toString(u"mm:ss"_s);
    return hours.count() > 0 ? u"%1:%2"_s.arg(hours.count()).arg(rest) : rest;
}

QString idOf(qsizetype line)
{
    return u"demo-line-%1"_s.arg(line);
}

} // namespace

DemoPage::DemoPage(ui::Screen &screen, std::shared_ptr<DemoPlayer> player, std::shared_ptr<DemoEditor> editor,
                   std::shared_ptr<DemoExport> video, config::Settings &settings, Pictures &pictures,
                   std::shared_ptr<const ui::Theme> theme)
    : QObject(&screen), m_screen(screen), m_player(std::move(player)), m_editor(std::move(editor)),
      m_video(std::move(video)), m_theme(std::move(theme)), m_settings(settings),
      m_stage(screen, *m_player, pictures, this), m_assets(settings.demoAssets()),
      m_videoWidth(QString::number(settings.videoWidth())), m_videoHeight(QString::number(settings.videoHeight()))
{
    handleInput();
    handleEditing();
    handleVideo();
    connect(&m_stage, &DemoStage::changed, this, &DemoPage::show);
    connect(m_player.get(), &DemoPlayer::moved, this, &DemoPage::showPosition);
    connect(m_player.get(), &DemoPlayer::lineChanged, this, &DemoPage::showLine);
    connect(m_player.get(), &DemoPlayer::linesChanged, this, &DemoPage::listAgain);
    // It can have begun or ended, which marks another line.
    connect(m_video.get(), &DemoExport::changed, this, &DemoPage::showLine);
    showLine();
    m_screen.focus(u"demo-play"_s);
}

DemoPage::~DemoPage() = default;

void DemoPage::handleInput()
{
    m_handlers.lockWhile([this] { return m_video->isRunning(); });
    m_handlers.onAction(u"demo.play"_s, [this](const QString &) {
        m_editor->apply();
        m_player->isPlaying() ? m_player->pause() : m_player->play();
    });
    m_handlers.onAction(u"demo.stop"_s, [this](const QString &) { m_player->stop(); });
    m_handlers.onAction(u"demo.next"_s, [this](const QString &) { m_player->nextMessage(); });
    m_handlers.onAction(u"demo.previous"_s, [this](const QString &) { m_player->previousMessage(); });
    m_handlers.onAction(u"demo.line"_s, [this](const QString &line) { m_player->goToLine(line.toLongLong()); });
    handleSearch(m_handlers, m_screen,
                 {.value = u"demo.search"_s, .clear = u"demo.search.clear"_s, .id = u"demo-search"_s},
                 [this](const QString &text) {
                     m_searchText = text;
                     listAgain();
                 });
    m_handlers.onValue(u"demo.position"_s, [this](const QString &position) {
        m_player->seek(milliseconds(static_cast<qint64>(position.toDouble())));
    });
    m_handlers.onValue(u"demo.skipsPauses"_s,
                       [this](const QString &isOn) { m_settings.demoSkipsPauses.set(ui::isTrue(isOn)); });
    m_handlers.onValue(u"demo.assets"_s, [this](const QString &address) { m_assets = address; });
    m_handlers.onAction(u"demo.assets.use"_s,
                        [this](const QString &) { m_settings.demoAssets.set(m_assets.trimmed()); });
}

void DemoPage::handleEditing()
{
    connect(m_editor.get(), &DemoEditor::changed, this, &DemoPage::show);
    m_handlers.onAction(u"demo.edit"_s, [this](const QString &) { m_editor->setOpen(!m_editor->isOpen()); });
    m_handlers.onValue(u"demo.edit.name"_s, [this](const QString &name) { m_editor->setName(name); });
    m_handlers.onValue(u"demo.edit.text"_s, [this](const QString &text) { m_editor->setText(text); });
    m_handlers.onValue(u"demo.edit.pause"_s, [this](const QString &seconds) { m_editor->setPause(seconds); });
    m_handlers.onAction(u"demo.edit.apply"_s, [this](const QString &) { m_editor->apply(); });
    m_handlers.onAction(u"demo.edit.up"_s, [this](const QString &) { m_editor->move(-1); });
    m_handlers.onAction(u"demo.edit.down"_s, [this](const QString &) { m_editor->move(1); });
    m_handlers.onAction(u"demo.edit.delete"_s, [this](const QString &) { m_editor->remove(); });
    m_handlers.onAction(u"demo.edit.delete.earlier"_s, [this](const QString &) { m_editor->removeEarlier(); });
    m_handlers.onAction(u"demo.edit.delete.later"_s, [this](const QString &) { m_editor->removeLater(); });
    m_handlers.onAction(u"demo.edit.delete.ooc"_s, [this](const QString &) { m_editor->removeOoc(); });
    m_handlers.onAction(u"demo.edit.rename"_s, [this](const QString &) { m_editor->renameEverywhere(); });
    m_handlers.onAction(u"demo.edit.undo"_s, [this](const QString &) { m_editor->undo(); });
    m_handlers.onAction(u"demo.edit.redo"_s, [this](const QString &) { m_editor->redo(); });
    m_handlers.onAction(u"demo.edit.save"_s, [this](const QString &) {
        if (m_player->state() != DemoPlayer::State::Ready) {
            return;
        }
        if (PathDialog::isAvailable()) {
            m_demoDialog.open(m_screen.window(), m_editor->usualFile());
        } else {
            m_editor->save(m_editor->usualFile());
        }
    });
    connect(&m_demoDialog, &PathDialog::chosen, m_editor.get(), &DemoEditor::save);
    m_handlers.onAction(u"demo.edit.stay"_s, [this](const QString &) { m_editor->stay(); });
    m_handlers.onAction(discardAction, [this](const QString &) { m_editor->discard(); });
}

void DemoPage::addEditing(ui::Model &model) const
{
    const DemoEditor::Form form = m_editor->form().value_or(DemoEditor::Form());
    const bool isUnsaved = m_editor->isUnsaved();
    model.texts.insert({{u"demo.edit.on"_s, flag(m_editor->isOpen())},
                        {u"demo.edit.line"_s, flag(m_editor->form().has_value())},
                        {u"demo.edit.name"_s, form.words.name},
                        {u"demo.edit.text"_s, form.words.text.value_or(QString())},
                        {u"demo.edit.text.any"_s, flag(form.words.text.has_value())},
                        {u"demo.edit.pause"_s, form.pause},
                        {u"demo.edit.pause.wrong"_s, flag(!m_editor->isPausePossible())},
                        {u"demo.edit.first"_s, flag(!m_editor->canMove(-1))},
                        {u"demo.edit.last"_s, flag(!m_editor->canMove(1))},
                        {u"demo.edit.only"_s, flag(!m_editor->canRemove())},
                        {u"demo.edit.ooc.none"_s, flag(!m_editor->canRemoveOoc())},
                        {u"demo.edit.name.same"_s, flag(!m_editor->isNameChanged())},
                        {u"demo.edit.undo.none"_s, flag(!m_editor->canUndo())},
                        {u"demo.edit.redo.none"_s, flag(!m_editor->canRedo())},
                        {u"demo.edit.unsaved"_s, flag(isUnsaved)},
                        {u"demo.edit.leaving"_s, flag(m_editor->isLeaving())},
                        {u"demo.edit.file"_s, isUnsaved ? QString() : QDir::toNativeSeparators(m_editor->savedFile())},
                        {u"demo.edit.problem"_s, m_editor->problem()}});
}

void DemoPage::handleVideo()
{
    m_handlers.onValue(u"demo.video.width"_s, [this](const QString &width) { m_videoWidth = width; });
    m_handlers.onValue(u"demo.video.height"_s, [this](const QString &height) { m_videoHeight = height; });
    m_handlers.onValue(u"demo.video.rate"_s, [this](const QString &place) {
        const auto last = static_cast<int>(videoRates.size()) - 1;
        m_settings.videoRate.set(videoRates.at(static_cast<std::size_t>(std::clamp(place.toInt(), 0, last))));
        show();
    });
    m_handlers.onValue(u"demo.video.sound"_s, [this](const QString &value) {
        m_settings.videoHasSound.set(ui::isTrue(value));
        show();
    });
    m_handlers.onAction(u"demo.video.start"_s, [this](const QString &) {
        if (m_player->state() != DemoPlayer::State::Ready) {
            return;
        }
        m_editor->apply();
        // The two would share the computer, and the player would not get to see much.
        m_player->pause();
        if (PathDialog::isAvailable()) {
            m_videoDialog.open(m_screen.window(), m_video->usualFile());
        } else {
            exportTo(m_video->usualFile());
        }
    });
    m_videoHandlers.onAction(u"demo.video.cancel"_s, [this](const QString &) { m_video->cancel(); });
    connect(&m_videoDialog, &PathDialog::chosen, this, &DemoPage::exportTo);
    connect(m_video.get(), &DemoExport::pictureMade, &m_preview, &VideoPreview::show);
    connect(m_video.get(), &DemoExport::pictureMade, this, [this] {
        if (line() != m_shownLine) {
            showLine();
        } else {
            showPosition();
        }
    });
    connect(m_video.get(), &DemoExport::changed, this, [this] {
        if (!m_video->isRunning()) {
            m_preview.show({});
        }
    });
    m_screen.embed(u"demo-video-picture"_s, m_preview);
}

void DemoPage::exportTo(const QString &file)
{
    // Without a number in the field, the size stays as it was.
    const auto lengthOf = [](const QString &text, int before) {
        bool isNumber = false;
        const int length = text.trimmed().toInt(&isNumber);
        return isNumber ? length : before;
    };
    const QSize size = DemoExport::possibleSize(
        {lengthOf(m_videoWidth, m_settings.videoWidth()), lengthOf(m_videoHeight, m_settings.videoHeight())});
    m_settings.videoWidth.set(size.width());
    m_settings.videoHeight.set(size.height());
    m_videoWidth = QString::number(size.width());
    m_videoHeight = QString::number(size.height());
    m_video->start(file,
                   {.size = size, .picturesPerSecond = m_settings.videoRate(), .hasSound = m_settings.videoHasSound()},
                   m_theme, m_player->script());
}

void DemoPage::listLines()
{
    const values::Search search(m_searchText);
    m_lines.clear();
    m_marked.reset();
    m_found.emplace();
    const QList<DemoLine> &lines = m_player->lines();
    for (qsizetype i = 0; i < lines.size(); ++i) {
        const DemoLine &line = lines.at(i);
        if (!search.isEmpty() && !search.finds(line.name + u' ' + line.text)) {
            continue;
        }
        m_found->append(i);
        m_lines.append({{u"id"_s, QString::number(i)},
                        {u"time"_s, textOf(line.time)},
                        {u"name"_s, line.name},
                        {u"text"_s, line.text},
                        {u"message"_s, flag(line.kind == DemoLine::Kind::Message)},
                        {u"song"_s, flag(line.kind == DemoLine::Kind::Song)},
                        {u"ooc"_s, flag(line.kind == DemoLine::Kind::Ooc)},
                        {u"on"_s, flag(false)}});
    }
}

void DemoPage::listAgain()
{
    m_found.reset();
    showLine();
}

ui::Model DemoPage::model() const
{
    ui::Model model;
    const DemoPlayer::State state = m_player->state();
    model.texts = {{u"demo.name"_s, m_player->name()},
                   {u"demo.reading"_s, flag(state == DemoPlayer::State::Reading)},
                   {u"demo.unready"_s, flag(state != DemoPlayer::State::Ready || m_video->isRunning())},
                   {u"demo.problem"_s, m_player->problem()},
                   {u"demo.playing"_s, flag(m_player->isPlaying())},
                   {u"demo.position"_s, QString::number(position().count())},
                   {u"demo.time"_s, textOf(position())},
                   {u"demo.length"_s, QString::number(m_player->length().count())},
                   {u"demo.length.time"_s, textOf(m_player->length())},
                   {u"demo.skipsPauses"_s, flag(m_settings.demoSkipsPauses())},
                   {u"demo.search"_s, m_searchText},
                   {u"demo.search.nothing"_s, flag(!m_searchText.isEmpty() && m_lines.isEmpty())},
                   {u"demo.assets"_s, m_assets},
                   {u"demo.assets.wanted"_s, flag(state == DemoPlayer::State::Ready && !m_player->knowsAssets())}};
    const DemoExport::State video = m_video->state();
    const auto rate = std::ranges::find(videoRates, m_settings.videoRate());
    QList<ui::Model::Entry> rates;
    for (const int each : videoRates) {
        rates.append({{u"rate"_s, QString::number(each)}, {u"on"_s, flag(each == *rate)}});
    }
    model.lists.insert(u"demo.video.rates"_s, rates);
    model.texts.insert({{u"demo.video.width"_s, m_videoWidth},
                        {u"demo.video.height"_s, m_videoHeight},
                        {u"demo.video.rate"_s, QString::number(rate - videoRates.begin())},
                        {u"demo.video.rate.last"_s, QString::number(videoRates.size() - 1)},
                        {u"demo.video.sound"_s, flag(m_settings.videoHasSound())},
                        {u"demo.video.running"_s, flag(m_video->isRunning())},
                        {u"demo.video.percent"_s, QString::number(m_video->percent())},
                        {u"demo.video.done"_s, flag(video == DemoExport::State::Done)},
                        {u"demo.video.file"_s, QDir::toNativeSeparators(m_video->file())},
                        {u"demo.video.problem"_s, m_video->problem()}});
    addEditing(model);
    m_stage.addTo(model);
    model.lists.insert(u"demo.lines"_s, m_lines);
    return model;
}

void DemoPage::show()
{
    if (!m_found && !m_player->lines().isEmpty()) {
        showLine();
        return;
    }
    m_screen.setModel(model());
}

void DemoPage::showLine()
{
    if (!m_found && !m_player->lines().isEmpty()) {
        listLines();
    }
    m_shownLine = line();
    if (m_marked) {
        m_lines[*m_marked].insert(u"on"_s, flag(false));
    }
    m_marked.reset();
    if (m_shownLine && m_found) {
        const auto place = std::ranges::lower_bound(*m_found, *m_shownLine);
        // The search may leave it out.
        if (place != m_found->end() && *place == *m_shownLine) {
            m_marked = place - m_found->begin();
            m_lines[*m_marked].insert(u"on"_s, flag(true));
            m_screen.reveal(idOf(*m_shownLine));
        }
    }
    m_screen.setModel(model());
}

milliseconds DemoPage::position() const
{
    return m_video->isRunning() ? m_video->position() : m_player->position();
}

std::optional<qsizetype> DemoPage::line() const
{
    return m_video->isRunning() ? m_video->line() : m_player->line();
}

void DemoPage::showPosition()
{
    m_screen.setValue(u"demo.position"_s, QString::number(position().count()));
    m_screen.setValue(u"demo.time"_s, textOf(position()));
}

} // namespace ao::app

#include "moc_demopage.cpp"
