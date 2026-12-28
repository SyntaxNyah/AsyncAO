// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "courtroomserver.h"
#include "input.h"

#include <QQuickWindow>
#include <QTest>

#include <algorithm>
#include <iterator>

using namespace Qt::StringLiterals;
using ao::app::stubs::CourtroomTest;

// The panel with the commands of the server, and the help while one is written into the OOC chat.
class CommandPartTest : public CourtroomTest
{
    Q_OBJECT

private Q_SLOTS:
    void initTestCase() { loadDefaultTheme(); }
    void cleanup() { leave(); }

    void hintsAreTakenWithTheKeys();
    void hintsAreTakenWithTheMouse();
    void escapeAndTheSettingEndTheHints();
    void tabStillLeavesTheFieldWithoutHints();
    void peopleOfTheOwnAreaComeFirst();
    void aCommandIsFilledInAndRun();
    void secretsDoNotShow();
    void severalValuesArePicked();
    void groupsSearchAndFavorites();
    void groupsHavePicturesAndHeadings();
    void theMouseGivesGroupsMoreRoom();
    void aServerWithoutAListHasNoCommands();

private:
    void enterWithCommands();
    void openPanel();
    void change(const QString &name, const QString &value);
    void act(const QString &action);
    // As if the player had written it.
    void write(const QString &line);
    void press(Qt::Key key);
    [[nodiscard]] QStringList column(const QString &list, const QString &field) const;
    [[nodiscard]] QString lastCommand() const;
};

void CommandPartTest::enterWithCommands()
{
    enter(u"cccc_ic_support#command_packets"_s);
    send(u"PV#1#CID#0#%"_s);
    send(
        uR"(CML#{"name":"ban","aliases":["hammer"],"description":"Keeps a person out.","group":"People",)"
        uR"("section":"Moderators","icon":"hammer","forms":[{"usage":"/ban <id> [reason]","arguments":[{"name":"id","type":"person"},)"
        uR"({"name":"reason","type":"text","optional":true,"rest":true}]}]}#)"
        uR"({"name":"login","group":"Account","icon":"not a name","forms":[{"usage":"/login <password>","arguments":[)"
        uR"({"name":"password","type":"text","secret":true}]}]}#)"
        uR"({"name":"about","description":"Tells the version.","group":"Account","forms":[{"usage":"/about"}]}#)"
        uR"({"name":"pair","group":"People","forms":[{"usage":"/pair <ids>","arguments":[)"
        uR"({"name":"ids","type":"person","separator":","}]},{"usage":"/pair none"}]}#%)"_s);
    QTRY_COMPARE(text(u"commands.any"_s), u"true"_s);
    // The player has number 1.
    send(u"PR#1#0#%"_s);
    send(u"PR#2#0#%"_s);
    send(u"PR#3#0#%"_s);
    send(u"PU#1#3#0#%"_s);
    send(u"PU#2#3#4#%"_s);
    send(u"PU#2#1#Apollo#%"_s);
    send(u"PU#3#3#0#%"_s);
    send(u"PU#3#1#Maya#%"_s);
    QTRY_COMPARE(m_room->players().size(), 3);
    QTRY_COMPARE(m_room->players().constLast().character, u"Maya"_s);
    m_screen->ensurePolished();
}

void CommandPartTest::openPanel()
{
    m_places->put(u"commands"_s, ao::app::PanelPlaces::Place::Tab);
    m_places->choose(u"commands"_s);
    m_screen->ensurePolished();
}

void CommandPartTest::change(const QString &name, const QString &value)
{
    Q_EMIT m_screen->valueEdited(name, typed(value));
    m_screen->ensurePolished();
}

void CommandPartTest::act(const QString &action)
{
    Q_EMIT m_screen->actionRequested(written(action));
    m_screen->ensurePolished();
}

void CommandPartTest::write(const QString &line)
{
    m_places->choose(u"ooc"_s);
    m_screen->ensurePolished();
    m_screen->focus(u"ooc-text"_s);
    change(u"ooc.text"_s, line);
}

void CommandPartTest::press(Qt::Key key)
{
    QTest::keyClick(m_window.get(), key);
    m_screen->ensurePolished();
}

QStringList CommandPartTest::column(const QString &list, const QString &field) const
{
    const auto entries = m_page->model().lists.value(list);
    QStringList values;
    std::ranges::transform(entries, std::back_inserter(values),
                           [&field](const ao::ui::Model::Entry &entry) { return entry.value(field); });
    return values;
}

QString CommandPartTest::lastCommand() const
{
    for (qsizetype i = m_received->size() - 1; i >= 0; --i) {
        const QString frame = m_received->at(i).constFirst().toString();
        if (frame.startsWith(u"CMD#")) {
            return frame;
        }
    }
    return {};
}

void CommandPartTest::hintsAreTakenWithTheKeys()
{
    enterWithCommands();
    write(u"/"_s);
    QCOMPARE(column(u"ooc.hints"_s, u"text"_s), (QStringList{u"/about"_s, u"/ban"_s, u"/login"_s, u"/pair"_s}));
    press(Qt::Key_Up);
    QCOMPARE(column(u"ooc.hints"_s, u"on"_s).indexOf(u"true"), 0);
    press(Qt::Key_Down);
    QCOMPARE(column(u"ooc.hints"_s, u"on"_s).indexOf(u"true"), 1);

    press(Qt::Key_Tab);
    QCOMPARE(text(u"ooc.text"_s), u"/ban "_s);
    QCOMPARE(m_screen->focusedId(), u"ooc-text"_s);
    QCOMPARE(column(u"ooc.usages"_s, u"text"_s), QStringList{u"/ban <id> [reason]"_s});
    // Whoever writes on goes on at the end of it.
    QTest::keyClick(m_window.get(), '3');
    QCOMPARE(text(u"ooc.text"_s), u"/ban 3"_s);

    change(u"ooc.name"_s, u"Nick"_s);
    m_screen->focus(u"ooc-text"_s);
    press(Qt::Key_Return);
    QTRY_COMPARE(lastCommand(), u"CMD#Nick#ban#3#%"_s);
    QVERIFY(text(u"ooc.usages.any"_s).isEmpty());
}

void CommandPartTest::hintsAreTakenWithTheMouse()
{
    enterWithCommands();
    write(u"/ban "_s);
    click(u"ooc-hint-1"_s);
    m_screen->ensurePolished();
    QCOMPARE(text(u"ooc.text"_s), u"/ban 3 "_s);
    QCOMPARE(m_screen->focusedId(), u"ooc-text"_s);
}

void CommandPartTest::escapeAndTheSettingEndTheHints()
{
    enterWithCommands();
    write(u"/b"_s);
    QCOMPARE(text(u"ooc.hints.any"_s), u"true"_s);
    press(Qt::Key_Escape);
    QVERIFY(text(u"ooc.hints.any"_s).isEmpty());
    // They stay away when somebody comes in.
    send(u"PR#4#0#%"_s);
    QTRY_COMPARE(m_room->players().size(), 4);
    m_screen->ensurePolished();
    QVERIFY(text(u"ooc.hints.any"_s).isEmpty());
    change(u"ooc.text"_s, u"/ba"_s);
    QCOMPARE(text(u"ooc.hints.any"_s), u"true"_s);
    m_settings->commandHints.set(false);
    m_screen->ensurePolished();
    QVERIFY(text(u"ooc.hints.any"_s).isEmpty());
}

void CommandPartTest::tabStillLeavesTheFieldWithoutHints()
{
    enterWithCommands();
    write(u"hello"_s);
    press(Qt::Key_Tab);
    QVERIFY(m_screen->focusedId() != u"ooc-text"_s);
}

void CommandPartTest::peopleOfTheOwnAreaComeFirst()
{
    enterWithCommands();
    write(u"/ban "_s);
    QCOMPARE(column(u"ooc.hints"_s, u"text"_s), (QStringList{u"1"_s, u"3"_s, u"2"_s}));
    QCOMPARE(column(u"ooc.hints"_s, u"detail"_s).at(1), u"Maya"_s);
}

void CommandPartTest::aCommandIsFilledInAndRun()
{
    enterWithCommands();
    openPanel();
    change(u"ooc.name"_s, u"Nick"_s);
    act(u"command.open(ban)"_s);
    QCOMPARE(m_screen->focusedId(), u"command-value-0"_s);
    QCOMPARE(text(u"command.line"_s), u"/ban <id>"_s);
    QCOMPARE(text(u"command.missing"_s), u"id"_s);
    act(u"command.run"_s);
    QVERIFY(text(u"command.sent"_s).isEmpty());

    act(u"command.pick(0.1)"_s);
    QCOMPARE(text(u"command.value.0"_s), u"3"_s);
    // The others stay there to pick.
    QCOMPARE(column(u"command.values.0"_s, u"text"_s).size(), 3);
    change(u"command.value.1"_s, u"being rude"_s);
    QCOMPARE(text(u"command.line"_s), u"/ban 3 being rude"_s);
    send(u"CT#Server#An older line#1#%"_s);
    QTRY_COMPARE(m_courtroom->oocLines().size(), 1);
    act(u"command.run"_s);
    QTRY_COMPARE(lastCommand(), u"CMD#Nick#ban#3#being#rude#%"_s);
    QCOMPARE(text(u"command.sent.line"_s), u"/ban 3 being rude"_s);

    send(u"CT#Server#Banned.#1#%"_s);
    send(u"CT#Maya#What?#0#%"_s);
    QTRY_COMPARE(m_courtroom->oocLines().size(), 3);
    m_screen->ensurePolished();
    QCOMPARE(column(u"command.answers"_s, u"text"_s), QStringList{u"Banned."_s});

    act(u"command.reset"_s);
    QCOMPARE(text(u"command.line"_s), u"/ban <id>"_s);
    act(u"command.open(ban)"_s);
    QVERIFY(column(u"command.arguments"_s, u"id"_s).isEmpty());
    // One without arguments runs at once.
    act(u"command.run(about)"_s);
    QTRY_COMPARE(lastCommand(), u"CMD#Nick#about#%"_s);
}

void CommandPartTest::secretsDoNotShow()
{
    enterWithCommands();
    openPanel();
    change(u"ooc.name"_s, u"Nick"_s);
    act(u"command.open(login)"_s);
    change(u"command.value.0"_s, u"swordfish"_s);
    QCOMPARE(text(u"command.line"_s), u"/login ••••"_s);
    act(u"command.run"_s);
    QTRY_COMPARE(lastCommand(), u"CMD#Nick#login#swordfish#%"_s);
    QCOMPARE(text(u"command.sent.line"_s), u"/login ••••"_s);
}

void CommandPartTest::severalValuesArePicked()
{
    enterWithCommands();
    openPanel();
    act(u"command.open(pair)"_s);
    QCOMPARE(column(u"command.forms"_s, u"usage"_s), (QStringList{u"/pair <ids>"_s, u"/pair none"_s}));
    act(u"command.pick(0.1)"_s);
    act(u"command.pick(0.2)"_s);
    QCOMPARE(text(u"command.value.0"_s), u"3,2"_s);
    QCOMPARE(column(u"command.values.0"_s, u"on"_s), (QStringList{QString(), u"true"_s, u"true"_s}));
    act(u"command.pick(0.1)"_s);
    QCOMPARE(text(u"command.value.0"_s), u"2"_s);
    act(u"command.form(1)"_s);
    QCOMPARE(text(u"command.line"_s), u"/pair"_s);
    act(u"command.form(9)"_s);
    act(u"command.pick(7.7)"_s);
}

void CommandPartTest::groupsSearchAndFavorites()
{
    enterWithCommands();
    openPanel();
    QCOMPARE(column(u"commands.groups"_s, u"title"_s), (QStringList{u"Favorites"_s, u"People"_s, u"Account"_s}));
    QCOMPARE(column(u"commands"_s, u"id"_s), (QStringList{u"ban"_s, u"pair"_s}));
    act(u"commands.group(1)"_s);
    QCOMPARE(column(u"commands"_s, u"id"_s), (QStringList{u"about"_s, u"login"_s}));
    change(u"commands.search"_s, u"hammer"_s);
    QCOMPARE(column(u"commands"_s, u"id"_s), QStringList{u"ban"_s});
    change(u"commands.search"_s, u"nothing like it"_s);
    QCOMPARE(text(u"commands.unfound"_s), u"true"_s);
    act(u"commands.search.clear"_s);
    act(u"commands.group(-1)"_s);
    QCOMPARE(text(u"commands.unstarred"_s), u"true"_s);
    act(u"command.star(login)"_s);
    QCOMPARE(column(u"commands"_s, u"id"_s), QStringList{u"login"_s});
    QCOMPARE(m_settings->favoriteCommands(), QStringList{u"login"_s});
    act(u"command.star(login)"_s);
    QVERIFY(m_settings->favoriteCommands().isEmpty());
}

void CommandPartTest::groupsHavePicturesAndHeadings()
{
    enterWithCommands();
    openPanel();
    QCOMPARE(column(u"commands.groups"_s, u"icon"_s), (QStringList{QString(), u"hammer"_s, QString()}));
    QCOMPARE(column(u"commands.groups"_s, u"color"_s), (QStringList{u"0"_s, u"1"_s, u"2"_s}));
    QCOMPARE(column(u"commands"_s, u"group"_s), (QStringList{u"People"_s, QString()}));
    QCOMPARE(column(u"commands"_s, u"count"_s), (QStringList{u"2"_s, QString()}));
    // Both groups have some that match, and each keeps its own together.
    change(u"commands.search"_s, u"a"_s);
    QCOMPARE(column(u"commands"_s, u"id"_s), (QStringList{u"ban"_s, u"pair"_s, u"about"_s}));
    QCOMPARE(column(u"commands"_s, u"group"_s), (QStringList{u"People"_s, QString(), u"Account"_s}));
    QCOMPARE(column(u"commands"_s, u"last"_s), (QStringList{QString(), u"true"_s, u"true"_s}));
}

void CommandPartTest::theMouseGivesGroupsMoreRoom()
{
    enterWithCommands();
    openPanel();
    QHash<QString, QString> sizes;
    connect(m_screen, &ao::ui::Screen::variableEdited, this, [&](const QString &name, const QString &size) {
        sizes.insert(name, size);
        m_screen->setVariables(sizes);
    });
    (void)m_window->grabWindow();
    const auto *grip = m_screen->item(u"size-commands"_s);
    const double before = grip->parentItem()->width();
    constexpr QPoint way(40, 0);
    const QPoint hold = grip->mapToScene(grip->boundingRect().center()).toPoint();
    QTest::mousePress(m_window.get(), Qt::LeftButton, {}, hold);
    QTest::mouseMove(m_window.get(), hold + way);
    QTest::mouseRelease(m_window.get(), Qt::LeftButton, {}, hold + way);
    m_screen->ensurePolished();
    QVERIFY(sizes.contains(u"--commands-width"_s));
    QCOMPARE(grip->parentItem()->width(), before + way.x());
}

void CommandPartTest::aServerWithoutAListHasNoCommands()
{
    enter();
    QVERIFY(m_screen->item(u"open-commands"_s) == nullptr);
    write(u"/"_s);
    QVERIFY(text(u"ooc.hints.any"_s).isEmpty());
    openPanel();
    QVERIFY(column(u"commands"_s, u"id"_s).isEmpty());
}

QTEST_MAIN(CommandPartTest)
#include "tst_commandpart.moc"
