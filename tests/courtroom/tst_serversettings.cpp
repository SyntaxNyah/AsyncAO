// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "courtroom/serversettings.h"

#include <QRandomGenerator>
#include <QTest>

using namespace Qt::StringLiterals;
using ao::courtroom::readServerSettings;
using ao::courtroom::readSettingPages;
using ao::courtroom::ServerSetting;
using ao::courtroom::SettingPage;
using ao::courtroom::titleOfChoice;

class ServerSettingsTest : public QObject
{
    Q_OBJECT

private Q_SLOTS:
    void pagesAreListed();
    void aChangeIsACommand();
    void onlyChoicesThatThePlayerHasAreOffered();
    void colorsAreWrittenLikeInCss();
    void valuesAreChecked_data();
    void valuesAreChecked();
    void tablesHaveColumns();
    void choicesHaveTitles();
    void anythingCanBeRead();

private:
    [[nodiscard]] static ServerSetting read(const QString &json) { return readServerSettings({json}).value(0); }
};

void ServerSettingsTest::pagesAreListed()
{
    const QList<SettingPage> expected{{.id = u"area"_s, .title = u"This area"_s, .settings = {}},
                                      {.id = u"plugin/dice"_s, .title = u"plugin/dice"_s, .settings = {}}};
    QCOMPARE(readSettingPages({uR"({"page":"area","title":"This area"})"_s, uR"({"title":"none"})"_s, u"nonsense"_s,
                               uR"({"page":"plugin/dice"})"_s, uR"({"page":"area"})"_s}),
             expected);
}

void ServerSettingsTest::aChangeIsACommand()
{
    const ServerSetting status = read(uR"({"name":"status","value":"idle","type":"text","command":["status"],)"
                                      uR"("commands":{"locked":["area_lock"],"":["status","clear"]}})"_s);
    QCOMPARE(status.title, u"status"_s);
    QCOMPARE(status.commandFor(u"rp now"_s), u"/status rp now"_s);
    QCOMPARE(status.commandFor(u"locked"_s), u"/area_lock"_s);
    QCOMPARE(status.commandFor({}), u"/status clear"_s);
    QCOMPARE(status.commandFor(u" "_s), std::nullopt);

    const ServerSetting refused = read(uR"({"name":"a","command":["a"],"refusal":"Only for owners."})"_s);
    QCOMPARE(refused.commandFor(u"b"_s), std::nullopt);
}

void ServerSettingsTest::onlyChoicesThatThePlayerHasAreOffered()
{
    const ServerSetting lock
        = read(uR"({"name":"lock","type":"choice","value":"free","choices":["free","locked","secret"],)"
               uR"("commands":{"locked":["area_lock"]}})"_s);
    QCOMPARE(lock.choices, (QStringList{u"free"_s, u"locked"_s}));
    // One that the server does not list.
    QCOMPARE(read(uR"({"name":"a","type":"choice","value":"odd","choices":["b"],"command":["a"]})"_s).choices,
             (QStringList{u"odd"_s, u"b"_s}));
}

void ServerSettingsTest::colorsAreWrittenLikeInCss()
{
    const ServerSetting color = read(uR"({"name":"c","type":"color","value":"255","command":["c"]})"_s);
    QCOMPARE(color.written(), u"#0000ff"_s);
    QCOMPARE(color.valueOf(u"#ff0000"_s), u"16711680"_s);
    QCOMPARE(color.valueOf(u"00ff00"_s), u"65280"_s);
}

void ServerSettingsTest::valuesAreChecked_data()
{
    QTest::addColumn<QString>("type");
    QTest::addColumn<QString>("value");
    QTest::addColumn<bool>("isFine");
    QTest::newRow("whole number") << u"number"_s << u"7"_s << true;
    QTest::newRow("too large") << u"number"_s << u"11"_s << false;
    QTest::newRow("too small") << u"number"_s << u"0"_s << false;
    QTest::newRow("not whole") << u"number"_s << u"1.5"_s << false;
    QTest::newRow("decimal") << u"decimal"_s << u"1.5"_s << true;
    QTest::newRow("not a number") << u"decimal"_s << u"nan"_s << false;
    QTest::newRow("time") << u"time"_s << u"04:30"_s << true;
    QTest::newRow("no such time") << u"time"_s << u"24:30"_s << false;
    QTest::newRow("address") << u"url"_s << u"https://example.com/a"_s << true;
    QTest::newRow("not an address") << u"url"_s << u"example.com"_s << false;
    QTest::newRow("color") << u"color"_s << u"#ff8800"_s << true;
    QTest::newRow("no color") << u"color"_s << u"#ff88"_s << false;
    QTest::newRow("signed color") << u"color"_s << u"-f8800"_s << false;
    QTest::newRow("text") << u"text"_s << u"anything"_s << true;
    QTest::newRow("nothing") << u"text"_s << u" "_s << false;
    QTest::newRow("unknown type") << u"new"_s << u"anything"_s << true;
}

void ServerSettingsTest::valuesAreChecked()
{
    QFETCH(QString, type);
    QFETCH(QString, value);
    QFETCH(bool, isFine);
    const ServerSetting setting = read(uR"({"name":"a","command":["a"],"min":1,"max":10,"type":"%1"})"_s.arg(type));
    QCOMPARE(setting.problemWith(value).isEmpty(), isFine);
}

void ServerSettingsTest::tablesHaveColumns()
{
    const ServerSetting table = read(
        uR"({"name":"a","type":"table","value":"[{\"id\":1,\"is_on\":true},{\"id\":2,\"note\":\"\"},\"alone\"]"})"_s);
    const QList<QStringList> expected{
        {u"ID"_s, u"Is on"_s, u"Note"_s}, {u"1"_s, u"Yes"_s, u"–"_s}, {u"2"_s, u"–"_s, u"–"_s}, {u"alone"_s}};
    QCOMPARE(table.rows(), expected);
    QVERIFY(read(uR"({"name":"a","type":"table","value":"[]"})"_s).rows().isEmpty());
}

void ServerSettingsTest::choicesHaveTitles()
{
    QCOMPARE(titleOfChoice(u"hidden_cm"_s), u"Hidden CM"_s);
    QCOMPARE(titleOfChoice(u"looking-for-players"_s), u"Looking for players"_s);
    QCOMPARE(titleOfChoice(u"_"_s), u"_"_s);
}

void ServerSettingsTest::anythingCanBeRead()
{
    constexpr int rounds = 3000;
    constexpr int mostChanges = 6;
    const QString whole
        = uR"({"name":"a","title":"A","group":"g","icon":"gear","type":"table","value":"[{\"a\":1}]",)"
          uR"("choices":["b",2,null],"min":-1e9,"max":"x","secret":1,"command":["a"],"commands":{"":["c"]}})"_s;
    const QStringList types{u"table"_s, u"choice"_s, u"color"_s, u"number"_s, u"time"_s, u"url"_s, u"list"_s};
    const QString characters = u"{}[]\",:0-e#\\ \0é"_s;
    QRandomGenerator random(3);
    for (int round = 0; round < rounds; ++round) {
        QString entry = whole;
        entry.replace(u"\"table\""_s, u"\"%1\""_s.arg(types.at(random.bounded(types.size()))));
        for (int i = random.bounded(mostChanges); i > 0; --i) {
            entry[random.bounded(entry.size())] = characters.at(random.bounded(characters.size()));
        }
        for (const ServerSetting &setting : readServerSettings({entry})) {
            QVERIFY(!setting.name.isEmpty() && !setting.title.isEmpty());
            (void)setting.rows();
            (void)setting.problemWith(setting.written());
            (void)setting.commandFor(setting.valueOf(setting.written()));
        }
        (void)readSettingPages({entry});
    }
}

QTEST_GUILESS_MAIN(ServerSettingsTest)
#include "tst_serversettings.moc"
