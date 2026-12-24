#include "app/courtroompage.h"

#include "ui/condition.h"

#include <QUrl>

#include <utility>

namespace ao::app {

using namespace Qt::StringLiterals;
using ui::flag;

CourtroomPage::CourtroomPage(ui::Screen &screen, std::shared_ptr<Courtroom> courtroom, Pictures &pictures)
    : QObject(&screen), m_screen(screen), m_courtroom(std::move(courtroom)), m_log(*m_courtroom, this),
      m_areas(screen, *m_courtroom, this), m_music(screen, *m_courtroom, this), m_shouts(screen, *m_courtroom, this),
      m_pairing(screen, *m_courtroom, this), m_sound(screen, m_courtroom->settings(), this)
{
    handleInput();
    connect(&m_log, &LogPanel::changed, this, &CourtroomPage::show);
    connect(&m_areas, &AreaPanel::changed, this, &CourtroomPage::show);
    connect(&m_music, &MusicPanel::changed, this, &CourtroomPage::show);
    connect(&m_shouts, &ShoutPanel::changed, this, &CourtroomPage::show);
    connect(&m_pairing, &PairPanel::changed, this, &CourtroomPage::show);
    connect(&m_sound, &SoundPanel::changed, this, &CourtroomPage::show);
    connect(&m_screen, &ui::Screen::assetWanted, this, [this, &pictures](const QString &name) {
        const bool isCharacterIcon = name.endsWith(u"/char_icon");
        const media::Group group = isCharacterIcon ? media::Group::CharacterIcon : media::Group::EmoteButton;
        pictures.show(m_screen, name, QUrl(name), group);
    });
    connect(m_courtroom.get(), &Courtroom::changed, this, &CourtroomPage::show);
    connect(m_courtroom.get(), &Courtroom::oocChanged, this, &CourtroomPage::show);
    connect(&m_courtroom->stage(), &stage::Stage::textChanged, this, &CourtroomPage::showText);
    m_screen.embed(u"viewport"_s, m_courtroom->viewport());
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
    m_handlers.onAction(u"panel"_s, [this](const QString &name) {
        m_panel = name;
        show();
    });
    m_handlers.onAction(u"dock"_s, [this](const QString &name) {
        if (!m_docked.remove(name)) {
            m_docked.insert(name);
        }
        show();
    });
    m_handlers.onAction(u"say"_s, [this](const QString &) { m_courtroom->say(); });
    m_handlers.onAction(u"ooc-say"_s, [this](const QString &) {
        m_screen.focus(m_courtroom->sayOoc() ? u"ooc-text"_s : u"ooc-name"_s);
    });
    m_handlers.onValue(u"say"_s, [this](const QString &text) { m_courtroom->write(text); });
    m_handlers.onValue(u"showname"_s, [this](const QString &name) { m_courtroom->setShowname(name); });
    m_handlers.onValue(u"ooc.text"_s, [this](const QString &text) { m_courtroom->writeOoc(text); });
    m_handlers.onValue(u"ooc.name"_s, [this](const QString &name) { m_courtroom->setOocName(name); });
    m_handlers.onValue(u"preanimation"_s, [this](const QString &isOn) {
        m_courtroom->setPlaysPreanimation(ui::isTrue(isOn));
        m_screen.focus(u"say"_s);
    });
}

ui::Model CourtroomPage::model() const
{
    const stage::ShownText &shown = m_courtroom->stage().text();
    const bool isPlaying = m_courtroom->room().character().has_value();
    const QString &character = m_courtroom->character();
    ui::Model model;
    model.texts = {{u"server"_s, m_courtroom->room().server().name},
                   {u"character"_s, character},
                   {u"playing"_s, flag(isPlaying)},
                   {u"panel"_s, m_panel},
                   {u"panel.%1"_s.arg(m_panel), flag(true)},
                   {u"say"_s, m_courtroom->text()},
                   {u"shownames"_s, flag(m_courtroom->room().features().has(courtroom::feature::shownames))},
                   {u"showname"_s, m_courtroom->showname()},
                   {u"showname.usual"_s, m_courtroom->usualShowname()},
                   {u"preanimation"_s, flag(m_courtroom->playsPreanimation())},
                   {u"ooc.name"_s, m_courtroom->oocName()},
                   {u"ooc.text"_s, m_courtroom->oocText()},
                   {u"chat.shown"_s, flag(shown.isVisible)},
                   {u"chat.name"_s, shown.isVisible ? shown.showname : QString()},
                   {u"chat.finished"_s, flag(shown.isVisible && shown.isFinished)}};
    for (const QString &name : m_docked) {
        model.texts.insert(u"docked.%1"_s.arg(name), flag(true));
    }
    QList<ui::Model::Entry> &emotes = model.lists[u"emotes"_s];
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
    QList<ui::Model::Entry> &lines = model.lists[u"ooc"_s];
    for (const OocLine &line : m_courtroom->oocLines()) {
        lines.append({{u"id"_s, QString::number(line.number)},
                      {u"name"_s, line.name},
                      {u"text"_s, line.text},
                      {u"server"_s, flag(line.isFromServer)}});
    }
    m_log.addTo(model);
    m_areas.addTo(model);
    m_music.addTo(model);
    m_shouts.addTo(model);
    m_pairing.addTo(model);
    m_sound.addTo(model);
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
