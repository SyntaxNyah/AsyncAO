// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/chatlogs.h"
#include "app/logspage.h"
#include "courtroomserver.h"
#include "input.h"

#include <QClipboard>
#include <QDir>
#include <QFile>
#include <QGuiApplication>
#include <QRegularExpression>

using namespace Qt::StringLiterals;
using ao::app::ChatLogFile;
using ao::app::ChatLogs;
using ao::app::ChatRecord;
using ao::app::LogsPage;
using ao::app::SavedLine;
using ao::app::stubs::CourtroomTest;
using ao::app::stubs::windowSize;
using ao::ui::Model;
using ao::ui::Screen;

namespace {

// result() alone would run it at once, before what waits to be written.
template<typename T> T resultOf(const QFuture<T> &future)
{
    return QTest::qWaitFor([&future] { return future.isFinished(); }) ? future.result() : T();
}

} // namespace

// What is said, in the log on the page and in files.
class ChatLogsTest : public CourtroomTest
{
    Q_OBJECT

private Q_SLOTS:
    void initTestCase() { loadDefaultTheme(); }
    void init() { enter(); }
    void cleanup();

    void whatIsSaidIsSaved();
    void nothingIsSavedWithoutTheSetting();
    void serversMakeNoOtherFolders_data();
    void serversMakeNoOtherFolders();
    void theNewestVisitsComeFirst();
    void longLogsLoseTheirBeginning();
    void thePageFindsWhatWasSaid();
    void longLogsHavePages();
    void theLogCanBeSearched();
    void linesHaveTimesAndAnOrder();
    void theLogIsAsLongAsThePlayerWants();

private:
    [[nodiscard]] QString folder() const { return m_folder->filePath(u"logs"_s); }
    [[nodiscard]] QStringList entries(const QString &list, const QString &key) const;

    Screen *openLogs(ChatLogs &logs);

    std::unique_ptr<QQuickWindow> m_logsWindow;
};

void ChatLogsTest::cleanup()
{
    m_logsWindow.reset();
    leave();
}

QStringList ChatLogsTest::entries(const QString &list, const QString &key) const
{
    QStringList values;
    const Model model = m_page->model();
    for (const Model::Entry &entry : model.lists.value(list)) {
        values.append(entry.value(key));
    }
    return values;
}

Screen *ChatLogsTest::openLogs(ChatLogs &logs)
{
    m_logsWindow = std::make_unique<QQuickWindow>();
    m_logsWindow->resize(windowSize);
    auto *screen = new Screen(*m_theme, u"logs"_s, {}, m_logsWindow->contentItem());
    screen->setSize(windowSize);
    new LogsPage(*screen, logs);
    m_logsWindow->show();
    return screen;
}

void ChatLogsTest::whatIsSaidIsSaved()
{
    {
        ChatLogs logs(folder());
        const ChatRecord record(logs, *m_room, *m_courtroom, *m_settings, ChatLogs::start(u"Court"_s));
        const QSignalSpy logged(m_courtroom.get(), &ao::app::Courtroom::logged);
        const QSignalSpy oocLogged(m_courtroom.get(), &ao::app::Courtroom::oocLogged);
        send(u"CT#Sis#Two\nlines#0#%"_s);
        QTRY_COMPARE(oocLogged.size(), 1);
        send(u"MS#1#-#Phoenix#normal##def#1#0#1#0#0#0#0#0#0#Maya#-1#0#0#%"_s);
        send(u"MC#songs/Trial.opus#1#Sis#1#0#0#%"_s);
        QTRY_VERIFY(logged.size() >= 2);
    }
    const QStringList servers = QDir(folder()).entryList(QDir::Dirs | QDir::NoDotAndDotDot);
    QCOMPARE(servers, QStringList(u"Court"_s));
    const QFileInfoList files = QDir(folder() + u"/Court"_s).entryInfoList(QDir::Files);
    QCOMPARE(files.size(), 1);
    QFile file(files.constFirst().filePath());
    QVERIFY(file.open(QIODevice::ReadOnly | QIODevice::Text));
    const QStringList lines = QString::fromUtf8(file.readAll()).split(u'\n', Qt::SkipEmptyParts);
    QVERIFY(lines.size() >= 4);
    QVERIFY(lines.at(0).startsWith(u"Joined server Court hosted on address ws://127.0.0.1"_s));
    QVERIFY2(lines.at(1).startsWith(u"[OOC]["_s) && lines.at(1).endsWith(u"] Sis: Two lines"_s),
             qPrintable(lines.at(1)));
    QVERIFY(!lines.filter(QRegularExpression(u"^\\[.+\\] Sis \\(Maya\\) has played a song: Trial$"_s)).isEmpty());
}

void ChatLogsTest::nothingIsSavedWithoutTheSetting()
{
    m_settings->savesLogs.set(false);
    {
        ChatLogs logs(folder());
        const ChatRecord record(logs, *m_room, *m_courtroom, *m_settings, ChatLogs::start(u"Court"_s));
        const QSignalSpy oocLogged(m_courtroom.get(), &ao::app::Courtroom::oocLogged);
        send(u"CT#Sis#Hello#0#%"_s);
        QTRY_COMPARE(oocLogged.size(), 1);
    }
    QVERIFY(!QDir(folder()).exists());
}

void ChatLogsTest::serversMakeNoOtherFolders_data()
{
    QTest::addColumn<QString>("name");
    QTest::addColumn<QString>("expected");
    QTest::newRow("plain") << u"Attorney Online: Vidya"_s << u"Attorney Online Vidya"_s;
    QTest::newRow("up") << u"../.."_s << u"server"_s;
    QTest::newRow("path") << uR"(C:\Windows/x)"_s << u"CWindowsx"_s;
    QTest::newRow("empty") << QString() << u"server"_s;
}

void ChatLogsTest::serversMakeNoOtherFolders()
{
    QFETCH(const QString, name);
    QTEST(ChatLogs::start(name).server, "expected");
}

void ChatLogsTest::theNewestVisitsComeFirst()
{
    ChatLogs logs(folder());
    const ChatLogFile older{.server = u"B"_s, .name = u"2026-01-01 10-00-00 UTC"_s};
    const ChatLogFile newer{.server = u"A"_s, .name = u"2026-02-01 10-00-00 UTC"_s};
    logs.append(older, u"old"_s);
    logs.append(newer, u"new"_s);
    logs.append(older, u"older, but later"_s);
    QCOMPARE(resultOf(logs.files()), QList({newer, older}));

    const QList<SavedLine> lines = resultOf(logs.read({newer, older}));
    QCOMPARE(lines.size(), 3);
    QCOMPARE(lines.at(0).text, u"new"_s);
    QCOMPARE(lines.at(1).server, u"B"_s);
    QCOMPARE(lines.at(2).text, u"older, but later"_s);
    // Somebody has deleted it.
    QTest::ignoreMessage(QtWarningMsg, QRegularExpression(u"cannot be read"_s));
    QVERIFY(resultOf(logs.read({{.server = u"A"_s, .name = u"gone"_s}})).isEmpty());
}

void ChatLogsTest::longLogsLoseTheirBeginning()
{
    ChatLogs logs(folder());
    const ChatLogFile visit{.server = u"A"_s, .name = u"2026-01-01 10-00-00 UTC"_s};
    QVERIFY(QDir().mkpath(folder() + u"/A"_s));
    QFile file(folder() + u"/A/"_s + visit.name + u".log"_s);
    QVERIFY(file.open(QIODevice::WriteOnly));
    for (qsizetype i = 0; i < ChatLogs::mostLines + 5; ++i) {
        file.write(QByteArray::number(i) + '\n');
    }
    file.close();
    const QList<SavedLine> lines = resultOf(logs.read({visit, visit}));
    QCOMPARE(lines.size(), ChatLogs::mostLines);
    QCOMPARE(lines.constFirst().text, u"5"_s);
}

void ChatLogsTest::thePageFindsWhatWasSaid()
{
    ChatLogs logs(folder());
    logs.append({.server = u"A"_s, .name = u"2026-02-01 10-00-00 UTC"_s}, u"[x] Nick: Hold it"_s);
    logs.append({.server = u"B"_s, .name = u"2026-01-01 10-00-00 UTC"_s}, u"[OOC][x] Maya: Hold on"_s);
    logs.append({.server = u"B"_s, .name = u"2026-01-01 10-00-00 UTC"_s}, u"[x] Maya: Burgers"_s);

    Screen *screen = openLogs(logs);
    const auto isShown = [screen](const QString &id) {
        screen->ensurePolished();
        return screen->item(id) != nullptr;
    };
    QTRY_VERIFY(isShown(u"logs-server-1"_s));
    QVERIFY(!isShown(u"logs-visit-1"_s));
    QVERIFY(!isShown(u"logs-lines"_s));
    // The search looks at all servers while none is open.
    Q_EMIT screen->valueEdited(u"logs.search"_s, typed(u"hold"_s));
    QTRY_VERIFY(isShown(u"logs-line-1"_s));
    QVERIFY(isShown(u"logs-line-0"_s));
    Q_EMIT screen->valueEdited(u"logs.search"_s, typed(u"nick"_s));
    QVERIFY(isShown(u"logs-line-0"_s));
    QVERIFY(!isShown(u"logs-line-1"_s));
    Q_EMIT screen->actionRequested(written(u"logs.server(1)"_s));
    QTRY_VERIFY(!isShown(u"logs-line-0"_s));
    QVERIFY(isShown(u"logs-visit-1"_s));
    QVERIFY(!isShown(u"logs-visit-0"_s));
    Q_EMIT screen->actionRequested(written(u"logs.close"_s));
    QVERIFY(!isShown(u"logs-lines"_s));
    Q_EMIT screen->actionRequested(written(u"logs.visit(1)"_s));
    QTRY_VERIFY(isShown(u"logs-line-1"_s));

    Q_EMIT screen->actionRequested(written(u"logs.copy(1)"_s));
    QCOMPARE(QGuiApplication::clipboard()->text(), u"[x] Maya: Burgers"_s);
    // Choosing it again closes it, with what was said there.
    Q_EMIT screen->actionRequested(written(u"logs.server(1)"_s));
    QVERIFY(!isShown(u"logs-visit-1"_s));
    QVERIFY(!isShown(u"logs-lines"_s));
}

void ChatLogsTest::longLogsHavePages()
{
    ChatLogs logs(folder());
    const ChatLogFile visit{.server = u"A"_s, .name = u"by hand"_s};
    QCOMPARE(visit.when(), visit.name);
    constexpr int count = 310;
    QStringList lines;
    for (int i = 0; i < count; ++i) {
        lines.append(QString::number(i));
    }
    logs.append(visit, lines.join(u'\n'));
    Screen *screen = openLogs(logs);
    const auto isShown = [screen](const QString &id) {
        screen->ensurePolished();
        return screen->item(id) != nullptr;
    };
    QTRY_VERIFY(isShown(u"logs-server-0"_s));
    Q_EMIT screen->actionRequested(written(u"logs.visit(0)"_s));
    QTRY_VERIFY(isShown(u"logs-line-299"_s));
    QVERIFY(!isShown(u"logs-line-300"_s));
    for (int i = 0; i < 2; ++i) {
        Q_EMIT screen->actionRequested(written(u"logs.page.next"_s));
        QVERIFY(isShown(u"logs-line-309"_s));
        QVERIFY(!isShown(u"logs-line-299"_s));
    }
    Q_EMIT screen->valueEdited(u"logs.search"_s, typed(u"12"_s));
    QVERIFY(isShown(u"logs-line-12"_s));
    QVERIFY(!isShown(u"logs-line-13"_s));
}

void ChatLogsTest::theLogCanBeSearched()
{
    send(u"MS#1#-#Phoenix#normal#Some \\c2red\\c0 text#def#1#0#1#0#0#0#2#0#0#0##-1#0#0#%"_s);
    send(u"MS#1#-#Maya#happy#Burgers#def#1#0#1#0#0#0#0#0#0##-1#0#0#%"_s);
    send(u"MC#songs/Trial.opus#1#Sis#1#0#0#%"_s);
    QTRY_COMPARE_WITH_TIMEOUT(entries(u"log"_s, u"id"_s).size(), 3, 10000);
    const auto texts = [this] {
        QStringList all = entries(u"log"_s, u"text"_s);
        all.sort();
        return all;
    };
    Q_EMIT m_screen->valueEdited(u"log.search"_s, typed(u"maya burg"_s));
    QCOMPARE(texts(), QStringList(u"Burgers"_s));
    Q_EMIT m_screen->valueEdited(u"log.search"_s, typed(u"nobody"_s));
    QVERIFY(!text(u"log.unfound"_s).isEmpty());
    Q_EMIT m_screen->valueEdited(u"log.search"_s, typed(QString()));
    Q_EMIT m_screen->valueEdited(u"log.filter"_s, typed(u"songs"_s));
    QCOMPARE(texts(), QStringList(u"Trial"_s));
    Q_EMIT m_screen->valueEdited(u"log.filter"_s, typed(u"red"_s));
    QCOMPARE(texts(), QStringList(u"Some red text"_s));
    Q_EMIT m_screen->valueEdited(u"log.filter"_s, typed(QString()));
    QCOMPARE(texts().size(), 3);
}

void ChatLogsTest::linesHaveTimesAndAnOrder()
{
    send(u"CT#Sis#First#0#%"_s);
    send(u"CT#Sis#Second#0#%"_s);
    QTRY_COMPARE(entries(u"ooc"_s, u"id"_s), QStringList({u"1"_s, u"2"_s}));
    QCOMPARE(entries(u"ooc"_s, u"time"_s), QStringList({QString(), QString()}));

    m_settings->logTimeFormat.set(u"'at' HH:mm"_s);
    m_settings->logTimes.set(true);
    m_settings->logNewestFirst.set(true);
    QCOMPARE(entries(u"ooc"_s, u"id"_s), QStringList({u"2"_s, u"1"_s}));
    QVERIFY(QRegularExpression(u"^at \\d\\d:\\d\\d$"_s).match(entries(u"ooc"_s, u"time"_s).constFirst()).hasMatch());
    send(u"MC#a.mp3#1#Sis#1#0#0#%"_s);
    send(u"MC#b.mp3#1#Sis#1#0#0#%"_s);
    QTRY_COMPARE(entries(u"log"_s, u"text"_s), QStringList({u"b"_s, u"a"_s}));
    m_screen->ensurePolished();
    QVERIFY(m_screen->item(u"log"_s) == nullptr);
    QVERIFY(m_screen->item(u"log-reversed"_s) != nullptr);
}

void ChatLogsTest::theLogIsAsLongAsThePlayerWants()
{
    constexpr int shortest = 50;
    m_settings->logLength.set(shortest);
    for (int i = 0; i < shortest + 10; ++i) {
        send(u"MC#%1.mp3#1#Sis#1#0#0#%"_s.arg(i));
        send(u"CT#Sis#%1#0#%"_s.arg(i));
    }
    QTRY_COMPARE(entries(u"ooc"_s, u"id"_s).value(shortest - 1), u"60"_s);
    QCOMPARE(entries(u"ooc"_s, u"id"_s).size(), shortest);
    QCOMPARE(entries(u"log"_s, u"id"_s).size(), shortest);
}

QTEST_MAIN(ChatLogsTest)

#include "tst_chatlogs.moc"
