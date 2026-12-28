// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/chatlogs.h"
#include "app/demoeditor.h"
#include "app/demoexport.h"
#include "app/demopage.h"
#include "app/demorecord.h"
#include "app/pathdialog.h"
#include "courtroomserver.h"
#include "demo/demofile.h"
#include "input.h"
#include "videosupport.h"

#include <QFile>
#include <QTimer>

using namespace Qt::StringLiterals;
using namespace std::chrono_literals;
using ao::app::ChatLogs;
using ao::app::DemoEditor;
using ao::app::DemoExport;
using ao::app::DemoPage;
using ao::app::DemoPlayer;
using ao::app::DemoRecord;
using ao::app::stubs::canMakeVideos;
using ao::app::stubs::CourtroomTest;
using ao::app::stubs::windowSize;
using ao::ui::ElementItem;
using ao::ui::Model;
using ao::ui::Screen;
using std::chrono::milliseconds;

namespace {

QString says(const QString &text, const QString &rest = u"0"_s)
{
    return u"MS#1#-#Phoenix#normal#%1#def#1#0#0#0#0#0#0#0#%2#%"_s.arg(text, rest);
}

} // namespace

// Records a visit, and plays demos on their own screen.
class DemoPageTest : public CourtroomTest
{
    Q_OBJECT

public:
    static void initMain()
    {
        // Videos need the graphics card, which Qt would not use without a screen.
        if (!qEnvironmentVariableIsSet("QT_QUICK_BACKEND")) {
            qputenv("QT_QUICK_BACKEND", "rhi");
        }
    }

private Q_SLOTS:
    void initTestCase() { loadDefaultTheme(); }
    void init() { enter(); }
    void cleanup();

    void aVisitIsRecorded();
    void nothingIsRecordedWithoutTheSetting();
    void itWaitsForThePlayer();
    void itPlaysToItsEnd();
    void messagesCanBeSteppedThrough();
    void linesLeadToTheirMoment();
    void theTimelineLeadsToAnyMoment();
    void stopLeadsToTheBeginning();
    void aPausedJumpWaitsForItsPictures();
    void pausesCanBeLeftOut();
    void additiveTextsKeepWhatWasBefore();
    void clocksStandStillInAPause();
    void aBrokenFileSaysSo();
    void theAddressOfItsFilesCanBeGiven();
    void theSizeOfItsVideoCanBeGiven();
    void aVideoNeedsAGraphicsCard();
    void onlyCancelWorksDuringAnExport();
    void theTimelineFollowsAnExport();
    void linesCanBeRewritten();
    void pausesCanBeChanged();
    void linesCanBeMoved();
    void linesCanBeDeleted();
    void whatIsWrittenGoesAlongToAnotherLine();
    void editedDemosAreSaved();
    void leavingAsksAboutChanges();
    void demosCanBeShortened();
    void theChatStaysWhenThereIsNothingElse();
    void namesCanBeChangedEverywhere();
    void linesCanBeSearched();
    void theThemeGetsNothingTyped();

private:
    void openDemo(const QStringList &records);
    void press(const QString &id);
    [[nodiscard]] QString shown(const QString &name) const { return shownIn(m_demoPage->model(), name); }
    [[nodiscard]] QString message() const { return m_demo->stage().text().text.text; }
    // As if the player had chosen the file.
    void exportTo(const QString &path);
    void rewrite(const QString &name, const QString &value) { Q_EMIT m_demoScreen->valueEdited(name, typed(value)); }
    // Time and text of each.
    [[nodiscard]] QString allLines() const;
    // The text of the marked line.
    [[nodiscard]] QString marked() const;

    std::shared_ptr<DemoPlayer> m_demo;
    std::shared_ptr<DemoEditor> m_editor;
    std::shared_ptr<DemoExport> m_video;
    std::unique_ptr<QQuickWindow> m_demoWindow;
    Screen *m_demoScreen = nullptr;
    DemoPage *m_demoPage = nullptr;
};

void DemoPageTest::cleanup()
{
    m_demoWindow.reset();
    m_video.reset();
    m_editor.reset();
    m_demo.reset();
    leave();
}

void DemoPageTest::openDemo(const QStringList &records)
{
    const QString path = m_folder->filePath(u"visit.demo"_s);
    QFile file(path);
    QVERIFY(file.open(QIODevice::WriteOnly));
    file.write(records.join(u'\n').toUtf8());
    file.close();
    m_demo = std::make_shared<DemoPlayer>(path, *m_settings, *m_media, QString(), ao::audio::AudioPlayer::Device::None);
    m_editor = std::make_shared<DemoEditor>(path, m_demo);
    m_video = std::make_shared<DemoExport>(path, *m_settings, *m_media, *m_pictures, QString());
    m_demoWindow = std::make_unique<QQuickWindow>();
    m_demoWindow->resize(windowSize);
    m_demoScreen = new Screen(*m_theme, u"demo"_s, {}, m_demoWindow->contentItem());
    m_demoScreen->setSize(windowSize);
    m_demoPage = new DemoPage(*m_demoScreen, m_demo, m_editor, m_video, *m_settings, *m_pictures, *m_theme);
    m_demoWindow->show();
    QTRY_VERIFY(m_demo->state() != DemoPlayer::State::Reading);
}

void DemoPageTest::press(const QString &id)
{
    m_demoScreen->ensurePolished();
    const ElementItem *item = m_demoScreen->item(id);
    QVERIFY2(item != nullptr, qPrintable(id));
    const QPointF center = item->mapToScene(QPointF(item->width() / 2, item->height() / 2));
    QTest::mouseClick(m_demoWindow.get(), Qt::LeftButton, Qt::NoModifier, center.toPoint());
}

QString DemoPageTest::marked() const
{
    const auto lines = m_demoPage->model().lists.value(u"demo.lines"_s);
    QStringList texts;
    for (const Model::Entry &line : lines) {
        if (!line.value(u"on"_s).isEmpty()) {
            texts.append(line.value(u"text"_s));
        }
    }
    return texts.join(u'|');
}

QString DemoPageTest::allLines() const
{
    QStringList texts;
    for (const ao::app::DemoLine &line : m_demo->lines()) {
        texts.append(u"%1@%2"_s.arg(line.text).arg(line.time.count()));
    }
    return texts.join(u' ');
}

void DemoPageTest::aVisitIsRecorded()
{
    ChatLogs logs(m_folder->filePath(u"logs"_s));
    const auto visit = ChatLogs::start(u"Court"_s);
    send(u"HP#1#4#%"_s);
    QTRY_COMPARE(m_room->health(ao2::PenaltyBar::defense), 4);
    const DemoRecord record(logs, *m_room, *m_settings, visit);
    QSignalSpy packets(m_room.get(), &ao::app::Room::packetReceived);
    send(u"BN#gallery#wit#%"_s);
    send(u"FA#Lobby#%"_s);
    send(says(u"Recorded"_s));
    QTRY_COMPARE(packets.size(), 3);

    const auto files = logs.files();
    QTRY_VERIFY(files.isFinished());
    QCOMPARE(files.result().size(), 1);
    QVERIFY(files.result().constFirst().hasDemo);
    QVERIFY(!files.result().constFirst().hasLog);

    const auto script = ao::demo::readScriptFile(logs.demoPath(visit));
    QVERIFY(script.has_value());
    const auto demo = ao::demo::readDemo(*script);
    QVERIFY(demo.has_value());
    QCOMPARE(demo->characters, m_room->characters());
    QCOMPARE(demo->assets, m_room->assets().base().toString());
    const auto end = ao::demo::momentAt(*demo, demo->length);
    QCOMPARE(end.background.name, u"gallery"_s);
    QCOMPARE(end.health.front(), 4);
    QVERIFY(end.message.has_value());
    QCOMPARE(std::get<ao::demo::Message>(demo->events.at(*end.message).what)->text, u"Recorded"_s);
    QFile file(logs.demoPath(visit));
    QVERIFY(file.open(QIODevice::ReadOnly));
    const QByteArray bytes = file.readAll();
    QVERIFY(bytes.startsWith("SC#"));
    QVERIFY(!bytes.contains("FA#"));
}

void DemoPageTest::nothingIsRecordedWithoutTheSetting()
{
    m_settings->savesDemos.set(false);
    ChatLogs logs(m_folder->filePath(u"logs"_s));
    const auto visit = ChatLogs::start(u"Court"_s);
    const DemoRecord record(logs, *m_room, *m_settings, visit);
    QSignalSpy packets(m_room.get(), &ao::app::Room::packetReceived);
    send(says(u"Secret"_s));
    QTRY_COMPARE(packets.size(), 1);
    const auto files = logs.files();
    QTRY_VERIFY(files.isFinished());
    QVERIFY(files.result().isEmpty());
}

void DemoPageTest::itWaitsForThePlayer()
{
    openDemo({u"SC#Phoenix#%"_s, u"BN#court#%"_s, says(u"One"_s)});
    QCOMPARE(m_demo->state(), DemoPlayer::State::Ready);
    QVERIFY(!m_demo->isPlaying());
    QCOMPARE(m_demo->position(), 0ms);
    QVERIFY(shown(u"demo.playing"_s).isEmpty());
    press(u"demo-play"_s);
    QVERIFY(m_demo->isPlaying());
    QVERIFY(!shown(u"demo.playing"_s).isEmpty());
    QTRY_VERIFY(m_demo->position() > 0ms);
    press(u"demo-play"_s);
    QVERIFY(!m_demo->isPlaying());
    const milliseconds position = m_demo->position();
    constexpr int moment = 100;
    QTest::qWait(moment);
    QCOMPARE(m_demo->position(), position);
}

void DemoPageTest::itPlaysToItsEnd()
{
    openDemo(
        {u"SC#Phoenix#%"_s, u"CT#Maya#Hello#0#%"_s, u"wait#200#%"_s, says(u"One"_s), u"wait#100#%"_s, u"HP#2#3#%"_s});
    QCOMPARE(marked(), u"Hello"_s);
    m_demo->play();
    QTRY_COMPARE(marked(), u"One"_s);
    QTRY_COMPARE(shown(u"health.prosecution"_s), u"30"_s);
    QTRY_COMPARE(message(), u"One"_s);
    constexpr auto long_ = 10s;
    QTRY_VERIFY_WITH_TIMEOUT(!m_demo->isPlaying(), long_);
    QCOMPARE(m_demo->position(), m_demo->length());
    // It starts over.
    m_demo->play();
    QVERIFY(m_demo->isPlaying());
    QVERIFY(m_demo->position() < 1s);
}

void DemoPageTest::messagesCanBeSteppedThrough()
{
    openDemo({u"SC#Phoenix#%"_s, u"BN#court#%"_s, u"wait#5000#%"_s, says(u"One"_s), says(u"Two"_s), u"wait#20000#%"_s,
              u"CT#Maya#Aside#0#%"_s, says(u"Three"_s)});
    QStringList seen;
    const auto see = [this, &seen](const QString &button) {
        press(button);
        seen.append(message());
    };
    // Two of them have the same time.
    see(u"demo-next"_s);
    see(u"demo-next"_s);
    see(u"demo-next"_s);
    see(u"demo-next"_s);
    see(u"demo-previous"_s);
    see(u"demo-previous"_s);
    QCOMPARE(seen, (QStringList{u"One"_s, u"Two"_s, u"Three"_s, u"Three"_s, u"Two"_s, u"One"_s}));
    QCOMPARE(marked(), u"One"_s);
    QCOMPARE(m_demo->stage().text().text.text.size(), 3);
    press(u"demo-previous"_s);
    QCOMPARE(m_demo->position(), 0ms);
    QVERIFY(!m_demo->stage().text().isVisible);
}

void DemoPageTest::linesLeadToTheirMoment()
{
    openDemo({u"SC#Phoenix#%"_s, u"BN#court#%"_s, u"wait#1000#%"_s, says(u"One"_s), u"wait#20000#%"_s,
              u"BN#gallery#%"_s, u"MC#song.mp3#0#%"_s, says(u"Two"_s)});
    QCOMPARE(m_demoPage->model().lists.value(u"demo.lines"_s).size(), 3);
    press(u"demo-line-2"_s);
    QCOMPARE(message(), u"Two"_s);
    QVERIFY(m_demo->position() >= 21s);
    QCOMPARE(marked(), u"Two"_s);
    press(u"demo-line-0"_s);
    QCOMPARE(message(), u"One"_s);
    QCOMPARE(marked(), u"One"_s);
    press(u"demo-line-1"_s);
    QCOMPARE(marked(), u"song"_s);
}

void DemoPageTest::theTimelineLeadsToAnyMoment()
{
    openDemo({u"SC#Phoenix#%"_s, u"HP#1#8#%"_s, u"wait#30000#%"_s, says(u"One"_s), u"wait#30000#%"_s, u"HP#1#2#%"_s,
              says(u"Two"_s)});
    m_demoScreen->ensurePolished();
    const ElementItem *slider = m_demoScreen->item(u"demo-position"_s);
    QVERIFY(slider != nullptr);
    const QRectF place = slider->mapRectToScene(slider->boundingRect());
    const auto clickAt = [this, place](qreal part) {
        const QPointF point(place.left() + place.width() * part, place.center().y());
        QTest::mouseClick(m_demoWindow.get(), Qt::LeftButton, Qt::NoModifier, point.toPoint());
    };
    clickAt(0.75);
    QVERIFY(m_demo->position() > 40s && m_demo->position() < 55s);
    QCOMPARE(message(), u"One"_s);
    QCOMPARE(shown(u"health.defense"_s), u"80"_s);
    QCOMPARE(marked(), u"One"_s);
    clickAt(0.25);
    QVERIFY(m_demo->position() > 8s && m_demo->position() < 25s);
    QVERIFY(!m_demo->stage().text().isVisible);
    QCOMPARE(marked(), QString());
    m_demo->seek(m_demo->length());
    QCOMPARE(message(), u"Two"_s);
    QCOMPARE(shown(u"health.defense"_s), u"20"_s);
}

void DemoPageTest::stopLeadsToTheBeginning()
{
    openDemo({u"SC#Phoenix#%"_s, u"HP#1#8#%"_s, u"wait#100#%"_s, u"HP#1#2#%"_s, says(u"One"_s)});
    m_demo->play();
    QTRY_COMPARE(message(), u"One"_s);
    press(u"demo-stop"_s);
    QVERIFY(!m_demo->isPlaying());
    QCOMPARE(m_demo->position(), 0ms);
    QVERIFY(!m_demo->stage().text().isVisible);
    QCOMPARE(shown(u"health.defense"_s), u"80"_s);
    QCOMPARE(marked(), QString());
}

void DemoPageTest::aPausedJumpWaitsForItsPictures()
{
    openDemo({u"SC#Phoenix#%"_s, u"ASS#http://127.0.0.1:%1/elsewhere/#%"_s.arg(m_web->port()), u"BN#gallery#%"_s,
              u"wait#1000#%"_s, says(u"One"_s), u"wait#5000#%"_s, u"CT#Maya#Aside#0#%"_s, u"wait#5000#%"_s,
              says(u"Two"_s)});
    m_demo->goToLine(1);
    QCOMPARE(marked(), u"Aside"_s);
    QTRY_VERIFY(m_demo->stage().text().isVisible);
    QCOMPARE(message(), u"One"_s);
    // The message is older than the line that was asked for.
    QCOMPARE(marked(), u"Aside"_s);
    m_demoScreen->ensurePolished();
    QVERIFY(m_demoScreen->item(u"demo-line-1"_s)->height() > 0);
    QVERIFY(m_demoScreen->item(u"demo-line-1"_s)->width() > 0);
}

void DemoPageTest::pausesCanBeLeftOut()
{
    openDemo({u"SC#Phoenix#%"_s, u"CT#Maya#Hello#0#%"_s, u"wait#600000#%"_s, says(u"One"_s)});
    m_settings->demoSkipsPauses.set(true);
    m_demo->play();
    QTRY_COMPARE(message(), u"One"_s);
    QVERIFY(m_demo->position() >= 600s);
}

void DemoPageTest::additiveTextsKeepWhatWasBefore()
{
    // The additive flag is the 29th part.
    const auto adds = [](const QString &text, bool isAdditive) {
        return u"MS#1#-#Phoenix#normal#%1#def#1#0#0#0#0#0#0#0#0##-1###0#0#0#0#0#####%2##%"_s.arg(
            text, isAdditive ? u"1"_s : u"0"_s);
    };
    openDemo({u"SC#Phoenix#%"_s, u"wait#1000#%"_s, adds(u"One"_s, false), u"wait#20000#%"_s, adds(u" Two"_s, true),
              u"wait#20000#%"_s, adds(u" Three"_s, true)});
    m_demo->goToLine(2);
    const auto &text = m_demo->stage().text();
    QCOMPARE(text.before.text + text.text.text, u"One Two Three"_s);
}

void DemoPageTest::clocksStandStillInAPause()
{
    openDemo({u"SC#Phoenix#%"_s, u"TI#1#2#0#%"_s, u"TI#1#0#60000#%"_s, u"wait#90000#%"_s, says(u"One"_s)});
    m_demo->seek(20s);
    const auto clock = m_demo->clocks().at(1);
    QVERIFY(clock.isVisible);
    QVERIFY(!clock.end);
    QCOMPARE(clock.rest, 40s);
    m_demo->play();
    QVERIFY(m_demo->clocks().at(1).end.has_value());
}

void DemoPageTest::aBrokenFileSaysSo()
{
    openDemo({u"Dear diary"_s});
    QCOMPARE(m_demo->state(), DemoPlayer::State::Failed);
    QVERIFY(!shown(u"demo.problem"_s).isEmpty());
    m_demoScreen->ensurePolished();
    QVERIFY(m_demoScreen->item(u"demo-problem"_s) != nullptr);
    m_demo->play();
    m_demo->nextMessage();
    m_demo->seek(1s);
    QVERIFY(!m_demo->isPlaying());
}

void DemoPageTest::theAddressOfItsFilesCanBeGiven()
{
    openDemo({u"SC#Phoenix#%"_s, says(u"One"_s)});
    QVERIFY(m_demo->assets().isEmpty());
    press(u"demo-assets"_s);
    const QString address = u"http://127.0.0.1:%1/base/"_s.arg(m_web->port());
    for (const QChar letter : address) {
        QTest::keyClick(m_demoWindow.get(), letter.toLatin1());
    }
    QVERIFY(m_demo->assets().isEmpty());
    press(u"demo-assets-use"_s);
    QCOMPARE(m_demo->assets().base().toString(), address);
    QCOMPARE(m_settings->demoAssets(), address);
}

void DemoPageTest::exportTo(const QString &path)
{
    auto *dialog = m_demoPage->findChild<ao::app::PathDialog *>();
    QVERIFY(dialog != nullptr);
    Q_EMIT dialog->chosen(path);
}

void DemoPageTest::theSizeOfItsVideoCanBeGiven()
{
    openDemo({u"SC#Phoenix#%"_s, says(u"One"_s)});
    const auto write = [this](const QString &field, const QString &text) {
        press(field);
        QTest::keySequence(m_demoWindow.get(), QKeySequence::SelectAll);
        for (const QChar letter : text) {
            QTest::keyClick(m_demoWindow.get(), letter.toLatin1());
        }
    };
    write(u"demo-video-width"_s, u"1281"_s);
    write(u"demo-video-height"_s, u"many"_s);
    exportTo(m_folder->filePath(u"court.mp4"_s));
    QCOMPARE(m_settings->videoWidth(), 1280);
    QCOMPARE(m_settings->videoHeight(), 1080);
    QCOMPARE(shown(u"demo.video.width"_s), u"1280"_s);
    QCOMPARE(shown(u"demo.video.height"_s), u"1080"_s);
    m_video->cancel();
    Q_EMIT m_demoScreen->valueEdited(u"demo.video.rate"_s, typed(u"3"_s));
    Q_EMIT m_demoScreen->valueEdited(u"demo.video.sound"_s, typed(QString()));
    QCOMPARE(m_settings->videoRate(), 60);
    QVERIFY(!m_settings->videoHasSound());
    QCOMPARE(shown(u"demo.video.rate"_s), u"3"_s);
    Q_EMIT m_demoScreen->valueEdited(u"demo.video.rate"_s, typed(u"0"_s));
    QCOMPARE(m_settings->videoRate(), 15);
    // A theme can have a longer slider.
    Q_EMIT m_demoScreen->valueEdited(u"demo.video.rate"_s, typed(u"7"_s));
    QCOMPARE(m_settings->videoRate(), 60);
}

// CTest runs this one once more without the graphics card.
void DemoPageTest::aVideoNeedsAGraphicsCard()
{
    if (qEnvironmentVariable("QT_QUICK_BACKEND") != u"software"_s) {
        QSKIP("This has a graphics card.");
    }
    if (!canMakeVideos()) {
        QSKIP("This computer has no H.264.");
    }
    openDemo({u"SC#Phoenix#%"_s, says(u"One"_s)});
    exportTo(m_folder->filePath(u"court.mp4"_s));
    QCOMPARE(m_video->state(), DemoExport::State::Failed);
    QVERIFY(shown(u"demo.unready"_s).isEmpty());
    m_demoScreen->ensurePolished();
    QVERIFY(m_demoScreen->item(u"demo-video-problem"_s) != nullptr);
}

void DemoPageTest::onlyCancelWorksDuringAnExport()
{
    if (!canMakeVideos()) {
        QSKIP("This computer has no H.264.");
    }
    openDemo({u"SC#Phoenix#%"_s, says(u"One"_s), u"wait#90000#%"_s, says(u"Two"_s)});
    exportTo(m_folder->filePath(u"court.mp4"_s));
    QVERIFY(m_video->isRunning());
    const auto position = m_demo->position();
    const bool skipped = m_settings->demoSkipsPauses();
    press(u"demo-play"_s);
    press(u"demo-line-1"_s);
    press(u"demo-position"_s);
    press(u"demo-skip"_s);
    // Nor for a theme that disables nothing.
    for (const QString &action : {u"demo.play"_s, u"demo.next"_s, u"demo.line(1)"_s}) {
        Q_EMIT m_demoScreen->actionRequested(written(action));
    }
    Q_EMIT m_demoScreen->valueEdited(u"demo.position"_s, typed(u"5000"_s));
    QVERIFY(!m_demo->isPlaying());
    QCOMPARE(m_demo->position(), position);
    QCOMPARE(m_settings->demoSkipsPauses(), skipped);
    QVERIFY(m_video->isRunning());

    press(u"demo-video-cancel"_s);
    QVERIFY(!m_video->isRunning());
    press(u"demo-play"_s);
    QVERIFY(m_demo->isPlaying());
}

void DemoPageTest::theTimelineFollowsAnExport()
{
    if (!canMakeVideos()) {
        QSKIP("This computer has no H.264.");
    }
    m_settings->videoRate.set(15);
    m_settings->videoWidth.set(320);
    m_settings->videoHeight.set(240);
    QStringList records{u"SC#Phoenix#%"_s, says(u"One"_s), u"wait#5000#%"_s, says(u"Two"_s), u"wait#10000#%"_s};
    // Soon there are more lines than fit into the window, and then there is time to scroll to each.
    for (int i = 0; i < 20; ++i) {
        records.append({u"wait#200#%"_s, says(u"More"_s)});
    }
    for (int i = 0; i < 100; ++i) {
        records.append({u"wait#10000#%"_s, says(u"More"_s)});
    }
    openDemo(records);
    // Without a screen no frame gets done, so they are only announced.
    m_demoWindow->hide();
    QTimer frames;
    connect(&frames, &QTimer::timeout, m_demoWindow.get(), [this] {
        Q_EMIT m_demoWindow->afterAnimating();
        m_demoScreen->ensurePolished();
    });
    frames.start(16ms);
    m_demo->goToLine(0);
    exportTo(m_folder->filePath(u"court.mp4"_s));
    constexpr auto longest = 60s;
    QTRY_COMPARE_WITH_TIMEOUT(marked(), u"Two"_s, longest);
    QTRY_VERIFY(m_demoScreen->model().texts.value(u"demo.position"_s).toInt() > 5000);
    // The transcript scrolls along.
    const auto isInView = [this] {
        const ElementItem *list = m_demoScreen->item(u"demo-lines"_s);
        const auto line = m_video->line();
        const ElementItem *item = line ? m_demoScreen->item(u"demo-line-%1"_s.arg(*line)) : nullptr;
        return item != nullptr && *line > 20
            && list->mapRectToScene(list->boundingRect()).contains(item->mapToScene(item->boundingRect().center()));
    };
    QTRY_VERIFY_WITH_TIMEOUT(isInView(), longest);
    // The player's own place is as it was.
    QCOMPARE(m_demo->line(), 0);
    m_video->cancel();
    QCOMPARE(marked(), u"One"_s);
    QCOMPARE(shown(u"demo.position"_s), QString::number(m_demo->position().count()));
}

void DemoPageTest::linesCanBeRewritten()
{
    openDemo({u"SC#Phoenix#%"_s, u"wait#1000#%"_s, says(u"Objectoin"_s), u"wait#9000#%"_s, says(u"Two"_s)});
    press(u"demo-edit"_s);
    m_demoScreen->ensurePolished();
    QVERIFY(m_demoScreen->item(u"demo-edit-text"_s) == nullptr);
    press(u"demo-line-0"_s);
    QCOMPARE(shown(u"demo.edit.text"_s), u"Objectoin"_s);
    QCOMPARE(shown(u"demo.edit.pause"_s), u"1"_s);
    QVERIFY(shown(u"demo.edit.unsaved"_s).isEmpty());

    press(u"demo-edit-text"_s);
    QTest::keySequence(m_demoWindow.get(), QKeySequence::SelectAll);
    for (const char letter : "Hold it"_ba) {
        QTest::keyClick(m_demoWindow.get(), letter);
    }
    rewrite(u"demo.edit.name"_s, u"Nick"_s);
    QVERIFY(!shown(u"demo.edit.unsaved"_s).isEmpty());
    QCOMPARE(allLines(), u"Objectoin@1000 Two@10000"_s);
    press(u"demo-edit-apply"_s);
    QTRY_COMPARE(allLines(), u"Hold it@1000 Two@10000"_s);
    QCOMPARE(m_demo->lines().constFirst().name, u"Nick"_s);
    QCOMPARE(message(), u"Hold it"_s);
    QCOMPARE(marked(), u"Hold it"_s);

    press(u"demo-edit-undo"_s);
    QCOMPARE(shown(u"demo.edit.text"_s), u"Objectoin"_s);
    QTRY_COMPARE(allLines(), u"Objectoin@1000 Two@10000"_s);
    QVERIFY(shown(u"demo.edit.unsaved"_s).isEmpty());
    press(u"demo-edit-redo"_s);
    QTRY_COMPARE(allLines(), u"Hold it@1000 Two@10000"_s);
}

void DemoPageTest::pausesCanBeChanged()
{
    openDemo({u"SC#Phoenix#%"_s, says(u"One"_s), u"wait#3000#%"_s, u"HP#1#2#%"_s, u"wait#2000#%"_s, says(u"Two"_s),
              u"wait#4000#%"_s, says(u"Three"_s)});
    press(u"demo-edit"_s);
    press(u"demo-line-1"_s);
    QCOMPARE(shown(u"demo.edit.pause"_s), u"5"_s);
    const auto wait = [this](const QString &seconds) {
        rewrite(u"demo.edit.pause"_s, seconds);
        press(u"demo-edit-apply"_s);
    };
    wait(u"7,5"_s);
    QTRY_COMPARE(allLines(), u"One@0 Two@7500 Three@11500"_s);
    QCOMPARE(shown(u"demo.edit.pause"_s), u"7.5"_s);
    // Shorter than the time until the packet between them.
    wait(u"1"_s);
    QTRY_COMPARE(allLines(), u"One@0 Two@1000 Three@5000"_s);
    for (const QString &wrong : {u"soon"_s, u"-1"_s, u"nan"_s, QString()}) {
        rewrite(u"demo.edit.pause"_s, wrong);
        QVERIFY2(!shown(u"demo.edit.pause.wrong"_s).isEmpty(), qPrintable(wrong));
    }
    press(u"demo-edit-apply"_s);
    QCOMPARE(shown(u"demo.edit.pause"_s), u"1"_s);
    QCOMPARE(allLines(), u"One@0 Two@1000 Three@5000"_s);
}

void DemoPageTest::linesCanBeMoved()
{
    openDemo({u"SC#Phoenix#%"_s, says(u"One"_s), u"wait#1000#%"_s, u"BN#gallery#%"_s, u"CT#Maya#Aside#0#%"_s,
              u"wait#5000#%"_s, says(u"Three"_s)});
    press(u"demo-edit"_s);
    press(u"demo-line-2"_s);
    QVERIFY(!shown(u"demo.edit.last"_s).isEmpty());
    // Twice, before the lines have followed.
    Q_EMIT m_demoScreen->actionRequested(written(u"demo.edit.up"_s));
    Q_EMIT m_demoScreen->actionRequested(written(u"demo.edit.up"_s));
    QVERIFY(!shown(u"demo.edit.first"_s).isEmpty());
    QTRY_COMPARE(allLines(), u"Three@0 One@1000 Aside@6000"_s);
    QCOMPARE(marked(), u"Three"_s);
    QCOMPARE(shown(u"demo.edit.text"_s), u"Three"_s);
    Q_EMIT m_demoScreen->actionRequested(written(u"demo.edit.up"_s));
    Q_EMIT m_demoScreen->actionRequested(written(u"demo.edit.down"_s));
    QTRY_COMPARE(allLines(), u"One@0 Three@1000 Aside@6000"_s);
    QCOMPARE(marked(), u"Three"_s);
    for (int i = 0; i < 3; ++i) {
        Q_EMIT m_demoScreen->actionRequested(written(u"demo.edit.undo"_s));
    }
    QTRY_COMPARE(allLines(), u"One@0 Aside@1000 Three@6000"_s);
    QVERIFY(shown(u"demo.edit.unsaved"_s).isEmpty());
}

void DemoPageTest::linesCanBeDeleted()
{
    openDemo({u"SC#Phoenix#%"_s, says(u"One"_s), u"wait#5000#%"_s, u"MEX#style#%"_s, says(u"Two"_s), u"wait#3000#%"_s,
              u"HP#1#2#%"_s, says(u"Three"_s)});
    press(u"demo-edit"_s);
    press(u"demo-line-1"_s);
    // What was only written goes with it.
    rewrite(u"demo.edit.text"_s, u"Dos"_s);
    press(u"demo-edit-delete"_s);
    QCOMPARE(shown(u"demo.edit.text"_s), u"Three"_s);
    QTRY_COMPARE(allLines(), u"One@0 Three@3000"_s);
    QCOMPARE(marked(), u"Three"_s);
    QVERIFY(!ao::demo::textOf(m_demo->script()).contains(u"MEX"));

    // Before the lines have followed: the one just deleted is no neighbour any more, and the last one stays.
    const auto act = [this](const QString &action) { Q_EMIT m_demoScreen->actionRequested(written(action)); };
    act(u"demo.edit.delete"_s);
    QCOMPARE(shown(u"demo.edit.text"_s), u"One"_s);
    QVERIFY(!shown(u"demo.edit.only"_s).isEmpty());
    act(u"demo.edit.delete"_s);
    act(u"demo.edit.down"_s);
    QTRY_COMPARE(allLines(), u"One@0"_s);

    act(u"demo.edit.undo"_s);
    act(u"demo.edit.undo"_s);
    QCOMPARE(shown(u"demo.edit.text"_s), u"Two"_s);
    QTRY_COMPARE(allLines(), u"One@0 Two@5000 Three@8000"_s);
    QVERIFY(shown(u"demo.edit.unsaved"_s).isEmpty());
    act(u"demo.edit.redo"_s);
    QTRY_COMPARE(allLines(), u"One@0 Three@3000"_s);
}

void DemoPageTest::whatIsWrittenGoesAlongToAnotherLine()
{
    openDemo({u"SC#Phoenix#%"_s, says(u"One"_s), u"wait#9000#%"_s, says(u"Two"_s)});
    press(u"demo-edit"_s);
    press(u"demo-line-0"_s);
    rewrite(u"demo.edit.text"_s, u"Uno"_s);
    press(u"demo-line-1"_s);
    QCOMPARE(shown(u"demo.edit.text"_s), u"Two"_s);
    QTRY_COMPARE(allLines(), u"Uno@0 Two@9000"_s);
    QCOMPARE(marked(), u"Two"_s);
    QCOMPARE(shown(u"demo.edit.text"_s), u"Two"_s);
    // So does ending it, and the change stays.
    rewrite(u"demo.edit.text"_s, u"Dos"_s);
    press(u"demo-edit"_s);
    QTRY_COMPARE(allLines(), u"Uno@0 Dos@9000"_s);
    QVERIFY(!shown(u"demo.edit.unsaved"_s).isEmpty());
}

void DemoPageTest::editedDemosAreSaved()
{
    const QStringList records{u"SC#Phoenix#%"_s, says(u"One"_s), u"wait#9000#%"_s, u"ZZ#other#%"_s, says(u"Two"_s)};
    openDemo(records);
    const QString path = m_folder->filePath(u"visit.demo"_s);
    QCOMPARE(m_editor->usualFile(), m_folder->filePath(u"visit (edited).demo"_s));
    press(u"demo-edit"_s);
    press(u"demo-line-1"_s);
    rewrite(u"demo.edit.pause"_s, u"2"_s);
    const QString edited = m_editor->usualFile();
    m_editor->save(edited);
    QTRY_COMPARE(shown(u"demo.edit.file"_s), QDir::toNativeSeparators(edited));
    QVERIFY(shown(u"demo.edit.unsaved"_s).isEmpty());
    const auto contentOf = [](const QString &file) {
        QFile opened(file);
        return opened.open(QIODevice::ReadOnly) ? QString::fromUtf8(opened.readAll()) : QString();
    };
    QStringList wanted = records;
    wanted[2] = u"wait#2000#%"_s;
    QCOMPARE(contentOf(edited), wanted.join(u'\n') + u'\n');
    QCOMPARE(contentOf(path), records.join(u'\n'));
    QCOMPARE(m_editor->usualFile(), m_folder->filePath(u"visit (edited) (2).demo"_s));

    // Where no file can be.
    rewrite(u"demo.edit.pause"_s, u"3"_s);
    m_editor->save(m_folder->path());
    QTRY_VERIFY(!shown(u"demo.edit.problem"_s).isEmpty());
    QVERIFY(!shown(u"demo.edit.unsaved"_s).isEmpty());
}

void DemoPageTest::leavingAsksAboutChanges()
{
    openDemo({u"SC#Phoenix#%"_s, says(u"One"_s)});
    int leftCount = 0;
    const auto go = [&leftCount] { ++leftCount; };
    m_editor->askBeforeLeaving(go);
    QCOMPARE(leftCount, 1);

    const auto isAsked = [this] {
        m_demoScreen->ensurePolished();
        return m_demoScreen->item(u"demo-leave"_s) != nullptr;
    };
    press(u"demo-edit"_s);
    press(u"demo-line-0"_s);
    rewrite(u"demo.edit.text"_s, u"Uno"_s);
    m_editor->askBeforeLeaving(go);
    QVERIFY(isAsked());
    press(u"demo-stay"_s);
    QVERIFY(!isAsked());
    QCOMPARE(shown(u"demo.edit.text"_s), u"Uno"_s);

    // Saving somewhere else later does not leave any more.
    m_editor->save(m_editor->usualFile());
    QTRY_VERIFY(!m_editor->isUnsaved());
    QCOMPARE(leftCount, 1);

    // It leaves once everything is saved, and not when that did not work.
    rewrite(u"demo.edit.text"_s, u"Dos"_s);
    m_editor->askBeforeLeaving(go);
    m_editor->save(m_folder->path());
    QTRY_VERIFY(!shown(u"demo.edit.problem"_s).isEmpty());
    QCOMPARE(leftCount, 1);
    QVERIFY(isAsked());
    m_editor->save(m_editor->usualFile());
    QTRY_COMPARE(leftCount, 2);

    rewrite(u"demo.edit.text"_s, u"Tres"_s);
    m_editor->askBeforeLeaving(go);
    QVERIFY(isAsked());
    press(u"demo-leave"_s);
    QTRY_COMPARE(leftCount, 3);
    QVERIFY(!m_editor->isUnsaved());
}

void DemoPageTest::demosCanBeShortened()
{
    openDemo({u"SC#Phoenix#%"_s, u"BN#court#%"_s, u"CT#Maya#Hi#0#%"_s, says(u"One"_s), u"wait#5000#%"_s, u"HP#1#3#%"_s,
              says(u"Two"_s), u"wait#1000#%"_s, u"CT#Maya#Bye#0#%"_s, u"wait#1000#%"_s, says(u"Three"_s),
              u"wait#1000#%"_s, says(u"Four"_s)});
    press(u"demo-edit"_s);
    press(u"demo-line-2"_s);
    press(u"demo-edit-delete-earlier"_s);
    QTRY_COMPARE(allLines(), u"Two@0 Bye@1000 Three@2000 Four@3000"_s);
    QCOMPARE(marked(), u"Two"_s);
    QCOMPARE(shown(u"health.defense"_s), u"30"_s);

    press(u"demo-line-2"_s);
    press(u"demo-edit-delete-later"_s);
    QTRY_COMPARE(allLines(), u"Two@0 Bye@1000 Three@2000"_s);

    // The line that is marked goes too.
    press(u"demo-line-1"_s);
    press(u"demo-edit-delete-ooc"_s);
    QTRY_COMPARE(allLines(), u"Two@0 Three@2000"_s);
    QCOMPARE(marked(), u"Three"_s);
    QVERIFY(!shown(u"demo.edit.ooc.none"_s).isEmpty());

    for (int i = 0; i < 3; ++i) {
        m_editor->undo();
    }
    QTRY_COMPARE(allLines(), u"Hi@0 One@0 Two@5000 Bye@6000 Three@7000 Four@8000"_s);
    QVERIFY(!m_editor->isUnsaved());
}

void DemoPageTest::theChatStaysWhenThereIsNothingElse()
{
    openDemo({u"SC#Phoenix#%"_s, u"CT#Maya#Hi#0#%"_s, u"CT#Maya#Bye#0#%"_s});
    press(u"demo-edit"_s);
    QVERIFY(!shown(u"demo.edit.ooc.none"_s).isEmpty());
    m_editor->removeOoc();
    constexpr int moment = 200;
    QTest::qWait(moment);
    QVERIFY(!m_editor->isUnsaved());
    QCOMPARE(allLines(), u"Hi@0 Bye@0"_s);
}

void DemoPageTest::namesCanBeChangedEverywhere()
{
    openDemo({u"SC#Phoenix#%"_s, says(u"One"_s), says(u"Two"_s), u"CT#Maya#Hi#0#%"_s});
    press(u"demo-edit"_s);
    press(u"demo-line-0"_s);
    QVERIFY(!shown(u"demo.edit.name.same"_s).isEmpty());
    rewrite(u"demo.edit.name"_s, u"Nick"_s);
    rewrite(u"demo.edit.text"_s, u"Uno"_s);
    press(u"demo-edit-rename"_s);
    const auto names = [this] {
        QStringList all;
        for (const ao::app::DemoLine &line : m_demo->lines()) {
            all.append(line.name + u':' + line.text);
        }
        return all.join(u' ');
    };
    QTRY_COMPARE(names(), u"Nick:Uno Nick:Two Maya:Hi"_s);
    QCOMPARE(shown(u"demo.edit.name"_s), u"Nick"_s);
    m_editor->undo();
    QTRY_COMPARE(names(), u"Phoenix:Uno Phoenix:Two Maya:Hi"_s);
}

void DemoPageTest::linesCanBeSearched()
{
    openDemo({u"SC#Phoenix#%"_s, says(u"One"_s), u"wait#1000#%"_s, u"CT#Maya#Hello#0#%"_s, u"wait#1000#%"_s,
              says(u"Two"_s)});
    const auto found = [this] {
        QStringList texts;
        const auto lines = m_demoPage->model().lists.value(u"demo.lines"_s);
        for (const Model::Entry &line : lines) {
            texts.append(line.value(u"text"_s));
        }
        return texts.join(u' ');
    };
    rewrite(u"demo.search"_s, u"phoenix"_s);
    QCOMPARE(found(), u"One Two"_s);
    // They still lead to their own moments.
    press(u"demo-line-2"_s);
    QCOMPARE(marked(), u"Two"_s);

    rewrite(u"demo.search"_s, u"maya"_s);
    QCOMPARE(found(), u"Hello"_s);
    QCOMPARE(marked(), QString());
    m_demo->goToLine(1);
    QCOMPARE(marked(), u"Hello"_s);

    rewrite(u"demo.search"_s, u"nobody"_s);
    QCOMPARE(found(), QString());
    QVERIFY(!shown(u"demo.unfound"_s).isEmpty());
    press(u"demo-search-clear"_s);
    QCOMPARE(found(), u"One Hello Two"_s);
    QCOMPARE(marked(), u"Hello"_s);
}

// Not in anything that a theme can show, or give to an action.
void DemoPageTest::theThemeGetsNothingTyped()
{
    openDemo({u"SC#Phoenix#%"_s, says(u"One"_s), u"wait#1000#%"_s, says(u"Two"_s)});
    Q_EMIT m_demoScreen->actionRequested(written(u"demo.edit"_s));
    QVERIFY(typeEverywhere(*m_demoScreen).contains(u"demo.search"_s));
    QCOMPARE(readableIn(m_demoPage->model()), QStringList());
}

QTEST_MAIN(DemoPageTest)

#include "tst_demopage.moc"
