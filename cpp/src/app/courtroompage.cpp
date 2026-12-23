#include "app/courtroompage.h"

#include "app/action.h"

#include <QUrl>

#include <utility>

namespace ao::app {

using namespace Qt::StringLiterals;

namespace {

QString flag(bool isOn)
{
    return isOn ? u"true"_s : QString();
}

} // namespace

CourtroomPage::CourtroomPage(ui::Screen &screen, std::shared_ptr<Courtroom> courtroom, Pictures &pictures)
    : QObject(&screen), m_screen(screen), m_courtroom(std::move(courtroom))
{
    connect(&m_screen, &ui::Screen::actionRequested, this, &CourtroomPage::run);
    connect(&m_screen, &ui::Screen::valueEdited, this, [this](const QString &name, const QString &value) {
        if (name == u"say") {
            m_courtroom->write(value);
        } else if (name == u"ooc.text") {
            m_courtroom->writeOoc(value);
        } else if (name == u"ooc.name") {
            m_courtroom->setOocName(value);
        }
    });
    connect(&m_screen, &ui::Screen::assetWanted, this, [this, &pictures](const QString &name) {
        pictures.show(m_screen, name, QUrl(name), media::Group::EmoteButton);
    });
    connect(m_courtroom.get(), &Courtroom::changed, this, &CourtroomPage::show);
    connect(m_courtroom.get(), &Courtroom::oocChanged, this, &CourtroomPage::showOoc);
    connect(&m_courtroom->stage(), &stage::Stage::textChanged, this, &CourtroomPage::showText);
    // The size of the letters can depend on that of the window.
    connect(&m_text, &QQuickItem::widthChanged, this, [this] { m_text.setFont(m_screen.fontOf(u"message"_s)); });

    m_screen.embed(u"viewport"_s, m_courtroom->viewport());
    m_screen.embed(u"message"_s, m_text);
    showOoc();
    showText();
    m_screen.focus(u"say"_s);
}

CourtroomPage::~CourtroomPage() = default;

void CourtroomPage::run(const QString &text)
{
    const Action action = parseAction(text);
    if (action.name == u"emote") {
        m_courtroom->chooseEmote(action.argument.toInt() - 1);
        m_screen.focus(u"say"_s);
    } else if (action.name == u"preanimation") {
        m_courtroom->togglePreanimation();
        m_screen.focus(u"say"_s);
    } else if (action.name == u"say") {
        m_courtroom->say();
    } else if (action.name == u"ooc-say") {
        m_screen.focus(m_courtroom->sayOoc() ? u"ooc-text"_s : u"ooc-name"_s);
    }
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
                   {u"say"_s, m_courtroom->text()},
                   {u"preanimation"_s, flag(m_courtroom->playsPreanimation())},
                   {u"ooc.name"_s, m_courtroom->oocName()},
                   {u"ooc.text"_s, m_courtroom->oocText()},
                   {u"chat.shown"_s, flag(shown.isVisible)},
                   {u"chat.name"_s, shown.isVisible ? shown.showname : QString()},
                   {u"chat.finished"_s, flag(shown.isVisible && shown.isFinished)}};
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
    return model;
}

void CourtroomPage::show()
{
    m_screen.setModel(model());
}

void CourtroomPage::showOoc()
{
    show();
    if (!m_courtroom->oocLines().isEmpty()) {
        m_screen.reveal(u"ooc-%1"_s.arg(m_courtroom->oocLines().constLast().number));
    }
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
