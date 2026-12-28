// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "courtroomserver.h"
#include "input.h"

#include <QTest>

#include <algorithm>
#include <iterator>

using namespace Qt::StringLiterals;
using ao::app::stubs::CourtroomTest;

// The panel with the settings of the server.
class ServerSettingsPartTest : public CourtroomTest
{
    Q_OBJECT

private Q_SLOTS:
    void initTestCase() { loadDefaultTheme(); }
    void cleanup() { leave(); }

    void groupsAreListedByPage();
    void switchesCountAtOnce();
    void whatIsWrittenWaitsToBeSaved();
    void wrongValuesAreNotSaved();
    void theServerSaysWhyNot();
    void secretsDoNotShow();
    void theSearchFindsEverywhere();
    void draftsOfAnAreaStayThere();
    void aServerWithoutSettingsHasNoButton();

private:
    void enterWithSettings();
    // The settings of the server, with these values.
    void sendServer(const QString &isOpen, const QString &most);
    void change(const QString &name, const QString &value);
    void act(const QString &action);
    [[nodiscard]] QStringList column(const QString &list, const QString &field) const;
    // Of the first setting that shows with this name.
    [[nodiscard]] QString field(const QString &setting, const QString &name) const;
    [[nodiscard]] QStringList commands() const;
};

void ServerSettingsPartTest::sendServer(const QString &isOpen, const QString &most)
{
    send(
        uR"(STL#server#{"name":"open","title":"Open","type":"yes_no","value":"%1","description":"Lets people in.","group":"Doors",)"
        uR"("icon":"lock","command":["config","open"]}#)"
        uR"({"name":"most","title":"Most players","type":"number","value":"%2","min":1,"max":100,"group":"Doors",)"
        uR"("description":"More than these cannot join.","restart":true,"command":["config","most"]}#)"
        uR"({"name":"motd","title":"Greeting","type":"long_text","value":"Welcome!","group":"Texts","icon":"chat","command":["config","motd"]}#)"
        uR"({"name":"tint","title":"Color","type":"color","value":"255","group":"Texts","command":["config","tint"]}#)"
        uR"({"name":"key","title":"Key","type":"text","secret":true,"is_set":true,"group":"Texts",)"
        uR"("command":["config","key"],"commands":{"":["config_clear","key"]}}#)"
        uR"({"name":"bans","title":"Bans","type":"table","value":"[{\"id\":4,\"reason\":\"Rude\"},{\"id\":5,\"reason\":\"\"}]","group":"Texts"}#%)"_s
            .arg(isOpen, most));
}

void ServerSettingsPartTest::enterWithSettings()
{
    enter(u"cccc_ic_support#command_packets#settings_list"_s, u"Lobby#Cellar#Songs#a.mp3"_s);
    m_courtroom->setOocName(u"Nick"_s);
    send(u"PV#1#CID#0#%"_s);
    send(uR"(STL##{"page":"area","title":"This area"}#{"page":"server","title":"Server"}#%)"_s);
    send(
        uR"(STL#area#{"name":"status","title":"Status","type":"choice","value":"idle","choices":["idle","looking-for-players"],"command":["status"]}#)"
        uR"({"name":"note","title":"Note","type":"text","value":"","command":["note"]}#)"
        uR"({"name":"bg","title":"Background","type":"text","value":"gs4","refusal":"Only the CM can change it.","command":["bg"]}#%)"_s);
    sendServer(u"no"_s, u"50"_s);
    QTRY_COMPARE(m_page->model().lists.value(u"server.settings.groups"_s).size(), 3);
    m_places->put(u"server"_s, ao::app::PanelPlaces::Place::Tab);
    m_places->choose(u"server"_s);
    m_screen->ensurePolished();
}

void ServerSettingsPartTest::change(const QString &name, const QString &value)
{
    Q_EMIT m_screen->valueEdited(name, typed(value));
    m_screen->ensurePolished();
}

void ServerSettingsPartTest::act(const QString &action)
{
    Q_EMIT m_screen->actionRequested(written(action));
    m_screen->ensurePolished();
}

QStringList ServerSettingsPartTest::column(const QString &list, const QString &field) const
{
    const auto entries = m_page->model().lists.value(list);
    QStringList values;
    std::ranges::transform(entries, std::back_inserter(values),
                           [&field](const ao::ui::Model::Entry &entry) { return entry.value(field); });
    return values;
}

QString ServerSettingsPartTest::field(const QString &setting, const QString &name) const
{
    return column(u"server.settings"_s, name).value(column(u"server.settings"_s, u"name"_s).indexOf(setting));
}

QStringList ServerSettingsPartTest::commands() const
{
    QStringList found;
    for (const auto &received : *m_received) {
        if (const QString frame = received.constFirst().toString(); frame.startsWith(u"CMD#")) {
            found.append(frame.section(u'#', 2));
        }
    }
    return found;
}

void ServerSettingsPartTest::groupsAreListedByPage()
{
    enterWithSettings();
    QCOMPARE(column(u"server.settings.groups"_s, u"title"_s), (QStringList{u"This area"_s, u"Doors"_s, u"Texts"_s}));
    QCOMPARE(column(u"server.settings.groups"_s, u"page"_s), (QStringList{u"This area"_s, u"Server"_s, QString()}));
    QCOMPARE(column(u"server.settings.groups"_s, u"icon"_s), (QStringList{QString(), u"lock"_s, u"chat"_s}));
    QCOMPARE(column(u"server.settings.groups"_s, u"count"_s), (QStringList{u"3"_s, u"2"_s, u"4"_s}));
    QCOMPARE(column(u"server.settings"_s, u"title"_s), (QStringList{u"Status"_s, u"Note"_s, u"Background"_s}));
    QCOMPARE(column(u"server.setting.choices.0.0"_s, u"title"_s), (QStringList{u"Idle"_s, u"Looking for players"_s}));

    act(u"server.settings.group(1.2)"_s);
    QCOMPARE(column(u"server.settings"_s, u"name"_s), (QStringList{u"motd"_s, u"tint"_s, u"key"_s, u"bans"_s}));
    QCOMPARE(text(u"server.setting.value.1.3"_s), u"#0000ff"_s);
    QCOMPARE(column(u"server.setting.cells.1.5.1"_s, u"text"_s), (QStringList{u"4"_s, u"Rude"_s}));
}

void ServerSettingsPartTest::switchesCountAtOnce()
{
    enterWithSettings();
    act(u"server.settings.group(1.0)"_s);
    change(u"server.setting.value.1.0"_s, u"true"_s);
    QTRY_COMPARE(commands(), QStringList{u"config#open#yes#%"_s});
    QVERIFY(text(u"server.settings.drafts"_s).isEmpty());
    // It does not jump back until the server has answered.
    QCOMPARE(text(u"server.setting.value.1.0"_s), u"true"_s);
    QVERIFY(field(u"open"_s, u"saved"_s).isEmpty());
    sendServer(u"yes"_s, u"50"_s);
    QTRY_VERIFY(!field(u"open"_s, u"saved"_s).isEmpty());
    QTRY_VERIFY(field(u"open"_s, u"saved"_s).isEmpty());

    act(u"server.settings.group(0.0)"_s);
    change(u"server.setting.value.0.0"_s, u"looking-for-players"_s);
    QTRY_COMPARE(commands().constLast(), u"status#looking-for-players#%"_s);
    // Not for this player.
    change(u"server.setting.value.0.2"_s, u"gs5"_s);
    QVERIFY(text(u"server.settings.drafts"_s).isEmpty());
}

void ServerSettingsPartTest::whatIsWrittenWaitsToBeSaved()
{
    enterWithSettings();
    change(u"server.setting.value.0.1"_s, u"Come in"_s);
    change(u"server.setting.value.1.1"_s, u"60"_s);
    QCOMPARE(text(u"server.settings.drafts"_s), u"2"_s);
    QVERIFY(!field(u"note"_s, u"draft"_s).isEmpty());
    // What it was before is no change.
    change(u"server.setting.value.1.1"_s, u"50"_s);
    QCOMPARE(text(u"server.settings.drafts"_s), u"1"_s);
    change(u"server.setting.value.1.3"_s, u"#ff0000"_s);
    QVERIFY(commands().isEmpty());

    act(u"server.settings.save"_s);
    QTRY_COMPARE(commands(), (QStringList{u"note#Come#in#%"_s, u"config#tint#16711680#%"_s}));
    QVERIFY(text(u"server.settings.drafts"_s).isEmpty());

    change(u"server.setting.value.1.2"_s, u"Hi"_s);
    act(u"server.settings.undo"_s);
    QCOMPARE(text(u"server.settings.drafts"_s), QString());
    act(u"server.settings.group(1.2)"_s);
    QCOMPARE(text(u"server.setting.value.1.2"_s), u"Welcome!"_s);
}

void ServerSettingsPartTest::wrongValuesAreNotSaved()
{
    enterWithSettings();
    act(u"server.settings.group(1.0)"_s);
    change(u"server.setting.value.1.1"_s, u"500"_s);
    QCOMPARE(field(u"most"_s, u"problem"_s), u"It has to be a whole number from 1 to 100."_s);
    QCOMPARE(text(u"server.settings.wrong"_s), u"true"_s);
    act(u"server.settings.save"_s);
    QCOMPARE(text(u"server.settings.drafts"_s), u"1"_s);
    QVERIFY(commands().isEmpty());
}

void ServerSettingsPartTest::theServerSaysWhyNot()
{
    enterWithSettings();
    change(u"server.setting.value.0.1"_s, u"Come in"_s);
    act(u"server.settings.save"_s);
    send(u"CT#Server#Welcome back.#1#%"_s);
    send(u"CT#Server#You cannot change the note.#1#%"_s);
    QTRY_COMPARE(field(u"note"_s, u"answer"_s), u"You cannot change the note."_s);
    QCOMPARE(text(u"server.setting.value.0.1"_s), QString());
    change(u"server.setting.value.0.1"_s, u"Come"_s);
    QVERIFY(field(u"note"_s, u"answer"_s).isEmpty());
}

void ServerSettingsPartTest::secretsDoNotShow()
{
    enterWithSettings();
    act(u"server.settings.group(1.2)"_s);
    QCOMPARE(text(u"server.setting.value.1.4"_s), QString());
    QVERIFY(!field(u"key"_s, u"set"_s).isEmpty());
    QVERIFY(m_screen->item(u"server-setting-1.4-clear"_s) != nullptr);
    act(u"server.setting.clear(1.4)"_s);
    QTRY_COMPARE(commands(), QStringList{u"config_clear#key#%"_s});
}

void ServerSettingsPartTest::theSearchFindsEverywhere()
{
    enterWithSettings();
    change(u"server.settings.search"_s, u"people"_s);
    QCOMPARE(column(u"server.settings"_s, u"name"_s), QStringList{u"open"_s});
    QCOMPARE(field(u"open"_s, u"group"_s), u"Doors"_s);
    QCOMPARE(field(u"open"_s, u"page"_s), u"Server"_s);
    change(u"server.settings.search"_s, u"nothing like it"_s);
    QCOMPARE(text(u"server.settings.unfound"_s), u"true"_s);
    act(u"server.settings.search.clear"_s);
    QCOMPARE(column(u"server.settings"_s, u"name"_s).size(), 3);
}

void ServerSettingsPartTest::draftsOfAnAreaStayThere()
{
    enterWithSettings();
    send(u"PR#1#0#%"_s);
    const QSignalSpy players(m_room.get(), &ao::app::Room::playersChanged);
    send(u"PU#1#3#0#%"_s);
    QTRY_COMPARE(m_room->areaName(), u"Lobby"_s);
    QTRY_VERIFY(!players.isEmpty());
    change(u"server.setting.value.0.1"_s, u"Come in"_s);
    change(u"server.setting.value.1.1"_s, u"60"_s);
    QCOMPARE(text(u"server.settings.drafts"_s), u"2"_s);

    send(u"PU#1#3#1#%"_s);
    QTRY_COMPARE(text(u"server.settings.drafts"_s), u"1"_s);
    QCOMPARE(text(u"server.setting.value.0.1"_s), QString());
}

void ServerSettingsPartTest::aServerWithoutSettingsHasNoButton()
{
    enter(u"cccc_ic_support"_s);
    send(u"PV#1#CID#0#%"_s);
    QTRY_VERIFY(m_screen->item(u"say"_s) != nullptr);
    QVERIFY(text(u"server.settings.any"_s).isEmpty());
    QVERIFY(m_screen->item(u"open-server-settings"_s) == nullptr);
}

QTEST_MAIN(ServerSettingsPartTest)
#include "tst_serversettingspart.moc"
