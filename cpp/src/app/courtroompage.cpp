#include "app/courtroompage.h"

#include "app/chatboxvalues.h"
#include "ui/condition.h"

#include <algorithm>
#include <iterator>
#include <utility>

namespace ao::app {

using namespace Qt::StringLiterals;
using ui::flag;

CourtroomPage::CourtroomPage(ui::Screen &screen, std::shared_ptr<Courtroom> courtroom,
                             std::shared_ptr<PanelPlaces> places, Pictures &pictures)
    : QObject(&screen), m_screen(screen), m_courtroom(std::move(courtroom)), m_places(std::move(places)),
      m_panels(screen, *m_courtroom, this), m_shouts(screen, *m_courtroom, this), m_effects(screen, *m_courtroom, this),
      m_position(screen, *m_courtroom, this), m_writing(screen, *m_courtroom, this),
      m_clocks(screen, m_courtroom->room(), this)
{
    handleInput();
    connect(&m_panels, &Panels::changed, this, &CourtroomPage::show);
    connect(&m_shouts, &ShoutPanel::changed, this, &CourtroomPage::show);
    connect(&m_effects, &EffectPanel::changed, this, &CourtroomPage::show);
    connect(&m_position, &PositionPanel::changed, this, &CourtroomPage::show);
    connect(&m_writing, &WritingPanel::changed, this, &CourtroomPage::show);
    connect(&m_clocks, &ClockPanel::changed, this, &CourtroomPage::show);
    connect(m_courtroom.get(), &Courtroom::noticesChanged, this, &CourtroomPage::show);
    connect(&m_screen, &ui::Screen::assetWanted, this,
            [this, &pictures](const QString &name) { pictures.showOfCourtroom(m_screen, name); });
    connect(&m_screen, &ui::Screen::soundWanted, m_courtroom.get(), &Courtroom::playSound);
    connect(m_courtroom.get(), &Courtroom::changed, this, &CourtroomPage::show);
    connect(m_places.get(), &PanelPlaces::changed, this, &CourtroomPage::show);
    connect(&m_courtroom->stage(), &stage::Stage::textChanged, this, &CourtroomPage::showText);
    connect(&m_courtroom->stage(), &stage::Stage::began, this, &CourtroomPage::show);
    connect(&m_courtroom->stage(), &stage::Stage::effectsChanged, this, &CourtroomPage::show);
    m_screen.embed(u"viewport"_s, m_courtroom->viewport());
    m_screen.embed(u"effect"_s, m_courtroom->overChatbox());
    m_screen.embed(u"sticker"_s, m_courtroom->sticker());
    m_screen.embed(u"message"_s, m_text);
    show();
    showText();
    m_screen.focus(u"say"_s);
}

CourtroomPage::~CourtroomPage() = default;

void CourtroomPage::handleInput()
{
    m_handlers.onAction(u"emote"_s, [this](const QString &number) {
        m_courtroom->chooseEmote(number.toInt() - 1);
        m_screen.focus(u"say"_s);
    });
    m_places->handleActions(m_handlers);
    // From the stage to the panel.
    m_handlers.onAction(u"emote.use"_s, [this](const QString &which) {
        const auto emotes = m_courtroom->emotes();
        const auto named = std::ranges::find_if(emotes, [&which](const courtroom::Emote &emote) {
            return emote.name.compare(which.trimmed(), Qt::CaseInsensitive) == 0;
        });
        const qsizetype emote = named != emotes.end() ? std::distance(emotes.begin(), named) : which.toInt() - 1;
        if (emote >= 0 && emote < emotes.size()) {
            m_courtroom->chooseEmote(emote);
            // Choosing the same one again would turn it around.
            m_courtroom->setPlaysPreanimation(emotes.at(emote).wantsPreanimation());
        }
    });
    m_handlers.onAction(u"emote.next"_s, [this](const QString &) {
        if (const qsizetype count = m_courtroom->emotes().size(); count > 0) {
            m_courtroom->chooseEmote((m_courtroom->emote() + 1) % count);
        }
    });
    m_handlers.onAction(u"evidence.open"_s, [this](const QString &id) {
        m_courtroom->evidence().setOwn(false);
        m_courtroom->evidence().choose(id.toLongLong());
        m_courtroom->evidence().open();
        m_places->show(u"evidence"_s);
    });
    m_handlers.onAction(u"say"_s, [this](const QString &text) {
        if (text.isEmpty()) {
            m_courtroom->say();
        } else {
            m_courtroom->say(text);
        }
    });
    m_handlers.onAction(u"notice.close"_s, [this](const QString &) { m_courtroom->closeNotice(); });
    m_handlers.onValue(u"say"_s, [this](const QString &text) { m_courtroom->write(text); });
    connect(&m_screen, &ui::Screen::textSelected, this, [this](const QString &name, qsizetype start, qsizetype length) {
        if (name == u"say") {
            m_courtroom->select(start, length);
        }
    });
    m_handlers.onValue(u"showname"_s, [this](const QString &name) { m_courtroom->setShowname(name); });
    m_handlers.onValue(u"preanimation"_s, [this](const QString &isOn) {
        m_courtroom->setPlaysPreanimation(ui::isTrue(isOn));
        m_screen.focus(u"say"_s);
    });
}

ui::Model CourtroomPage::model() const
{
    const stage::ShownText &shown = m_courtroom->stage().text();
    const int flashes = m_courtroom->stage().flashes();
    const bool isPlaying = m_courtroom->room().character().has_value();
    const QString &character = m_courtroom->character();
    const QString panel = m_places->open(m_screen.droppedWith(u"log"_s));
    ui::Model model;
    model.texts = {{u"server"_s, m_courtroom->room().server().name},
                   {u"character"_s, character},
                   {u"playing"_s, flag(isPlaying)},
                   {u"panel"_s, panel},
                   {u"panel.%1"_s.arg(panel), flag(true)},
                   {u"say"_s, m_courtroom->text()},
                   {u"shownames"_s, flag(m_courtroom->room().features().has(courtroom::feature::shownames))},
                   {u"showname"_s, m_courtroom->showname()},
                   {u"showname.usual"_s, m_courtroom->usualShowname()},
                   {u"preanimation"_s, flag(m_courtroom->playsPreanimation())},
                   {u"chat.shown"_s, flag(shown.isVisible)},
                   {u"chat.name"_s, shown.isVisible ? shown.showname : QString()},
                   {u"chat.shaking"_s, flag(m_courtroom->stage().isShaking())},
                   {u"effect"_s, flag(m_courtroom->stage().hasEffectOverChatbox())},
                   {u"sticker"_s, flag(m_courtroom->stage().hasSticker())},
                   {u"flash"_s, flashes > 0 ? QString::number(flashes) : QString()},
                   {u"chat.finished"_s, flag(shown.isVisible && shown.isFinished)}};
    model.texts.insert(chatboxValues(shown.chatbox));
    if (!m_courtroom->notices().isEmpty()) {
        model.texts.insert(u"notice"_s, m_courtroom->notices().constFirst());
    }
    m_places->addTo(model);
    if (const auto &evidence = m_courtroom->shownEvidence()) {
        model.texts.insert(
            {{u"shown.evidence"_s, QString::number(evidence->index)},
             {u"shown.name"_s, evidence->item.name},
             {u"shown.picture"_s, m_courtroom->room().assets().evidence(evidence->item.image).toString()},
             {u"shown.left"_s, flag(evidence->isOnTheLeft)},
             {u"shown.again"_s, flag(evidence->isAgain)}});
    }
    QList<ui::Model::Entry> emotes;
    qsizetype number = 0;
    for (const courtroom::Emote &emote : m_courtroom->emotes()) {
        ++number;
        const courtroom::AssetAddresses &assets = m_courtroom->room().assets();
        emotes.append({{u"id"_s, QString::number(number)},
                       {u"name"_s, emote.name},
                       {u"icon"_s, assets.emoteButton(character, number, false).toString()},
                       {u"icon.on"_s, assets.emoteButton(character, number, true).toString()},
                       {u"on"_s, flag(number - 1 == m_courtroom->emote())}});
    }
    model.lists.insert(u"emotes"_s, emotes);
    m_panels.addTo(model);
    m_shouts.addTo(model);
    m_effects.addTo(model);
    m_position.addTo(model);
    m_writing.addTo(model);
    m_clocks.addTo(model);
    return model;
}

void CourtroomPage::show()
{
    m_screen.setModel(model());
}

void CourtroomPage::showText()
{
    const stage::ShownText &shown = m_courtroom->stage().text();
    m_text.show(shown);
    m_screen.setValue(u"chat.shown"_s, flag(shown.isVisible));
    m_screen.setValue(u"chat.name"_s, shown.isVisible ? shown.showname : QString());
    m_screen.setValue(u"chat.finished"_s, flag(shown.isVisible && shown.isFinished));
}

} // namespace ao::app

#include "moc_courtroompage.cpp"
