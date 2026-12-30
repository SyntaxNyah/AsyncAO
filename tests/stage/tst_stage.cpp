// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "../audio/wavfile.h"
#include "stage/stage.h"

#include <QDir>
#include <QFile>
#include <QImage>
#include <QQuickWindow>
#include <QSignalSpy>
#include <QTemporaryDir>
#include <QTest>

#include <array>
#include <functional>
#include <memory>

using namespace Qt::StringLiterals;
using namespace ao::stage;
using ao::courtroom::ChatMessage;
using ao::media::MediaManager;
using ao::viewport::Layer;
using ao::viewport::Viewport;
using std::chrono::milliseconds;

namespace {

// Two frames that take half a second together.
constexpr const char *movingWebp
    = "524946468400000057454250565038580a00000012000000030000030000414e494d06000000000000000000414e4d462800000000"
      "0000000000030000030000c80000025650384c0f0000002f03c000000710fd8ffe0722a2ff0100414e4d4628000000000000000000"
      "0300000300002c0100025650384c0f0000002f03c0001007d0ff88020622a2ff0100";
constexpr QSize windowSize(400, 300);

ChatMessage says(const QString &text)
{
    ChatMessage message;
    message.characterId = 0;
    message.character = u"Nick"_s;
    message.emote = u"normal"_s;
    message.text = text;
    message.position = u"def"_s;
    return message;
}

// Player 1 speaks. Maya is player 2 and stands behind them, Edgeworth is player 3 and before them.
ao::courtroom::PairScene groupShownAs(ao::courtroom::PairLayout layout)
{
    using Figure = ao::courtroom::PairScene::Figure;
    return {.layout = layout,
            .focus = 1,
            .speaker = 1,
            .figures = {Figure{.number = 3,
                               .folder = u"Edgeworth"_s,
                               .emote = u"stern"_s,
                               .position = u"pro"_s,
                               .offset = {.x = 30, .y = 0}},
                        Figure{.number = 2,
                               .folder = u"Maya"_s,
                               .emote = u"happy"_s,
                               .position = u"def"_s,
                               .offset = {.x = -25, .y = 10}}},
            .inFront = 1};
}

} // namespace

// Whole messages with files from a folder: what lies on the stage at which time, and what the chatbox shows.
class StageTest : public QObject
{
    Q_OBJECT

private Q_SLOTS:
    void init();
    void cleanup();
    void aLateSoundFindsNobody();
    void aStickerComesWithTheChatbox();
    void aStickerCanBeOfTheChatbox();
    void whatDoesNotSayItsScalingHasTheUsualOne();

    void aMessageShowsItsScene();
    void theTextAppearsLetterByLetter();
    void thePositionDecidesTheScenery();
    void theBackgroundNeverGoesInBetween();
    void aPreanimationPlaysBeforeTheText();
    void aShoutLiesOverTheLastScene();
    void thePartnerStandsBehindOrInFront();
    void aGroupStandsInItsOrder();
    void theCameraFollowsTheSpeakerOfAGroup();
    void whoeverIsElsewhereIsNotBesideTheSpeaker();
    void aWideCourtIsMadeOfItsPositions();
    void aWideCourtCanBeOnePicture();
    void commentsComeFromTheCorner();
    void whoeverCommentsLeavesTheStage();
    void aCommentatorStandsAtTheirOwnPosition();
    void nobodyHearsOfTheCornerAtTheEnd();
    void aCommentWaitsForWhatItIsAbout();
    void whatNeverPlaysIsToldOf();
    void commentsCanStayInTheLog();
    void aNarratorLeavesTheSpeaker();
    void messagesWaitForEachOther();
    void aShoutInterrupts();
    void missingFilesDoNotStopAMessage();
    void theThemeShowsThatAPictureIsMissing();
    void aMissingPreanimationIsNotShown();
    void aBackgroundWithAPositionStartsOver();
    void theSceneShakes();
    void aFlashIsLeftToTheTheme();
    void aFlashCanBeAPicture();
    void effectsLieWhereTheirFileSays();
    void framesDoSomethingEachTimeTheyShow();
    void theStageSlidesToTheSpeaker();
    void thePlayerDecidesWhatShows();
    void thePlayerDecidesHowFastItGoes();
    void messagesCanInterruptEachOther();
    void nothingMovesWhilePaused();
    void aJumpShowsAMoment();
    void aJumpDropsWhatWaits();
    void nobodyStaysWhenItIsCleared();

private:
    // Each picture has a colour of its own, by which the layers are told apart.
    void addPicture(const QString &path, const QColor &color);
    void addMoving(const QString &path) { addFile(path + u".webp"_s, QByteArray::fromHex(movingWebp)); }
    void addFile(const QString &path, const QByteArray &bytes);
    // The stage anew, by a time that only playUntil moves. How fast the computer is does not matter then.
    void useSteppedTime();
    // Goes on once the files are there.
    bool playUntil(const std::function<bool()> &isReached);
    void makeStage(ao::timing::TimeSource &time);
    void add(const ChatMessage &message) { m_stage->add(std::make_shared<const ChatMessage>(message)); }
    // The layers from the farthest to the nearest, by the names of their pictures.
    [[nodiscard]] QStringList layers() const { return layersOf(m_viewports->scene); }
    [[nodiscard]] QStringList layersOf(const Viewport &viewport) const;

    std::unique_ptr<QTemporaryDir> m_folder;
    QHash<QRgb, QString> m_names;
    std::unique_ptr<MediaManager> m_media;
    std::unique_ptr<Sprites> m_sprites;
    std::unique_ptr<Sounds> m_sounds;
    std::unique_ptr<ao::audio::AudioPlayer> m_player;
    std::unique_ptr<QQuickWindow> m_window;
    std::unique_ptr<ao::timing::SteppedTime> m_time;
    std::unique_ptr<ao::stage::Viewports> m_viewports;
    std::unique_ptr<Stage> m_stage;
};

void StageTest::addFile(const QString &path, const QByteArray &bytes)
{
    const QString name = m_folder->filePath(path);
    QVERIFY(QDir().mkpath(QFileInfo(name).path()));
    QFile file(name);
    QVERIFY(file.open(QIODevice::WriteOnly));
    file.write(bytes);
}

void StageTest::addPicture(const QString &path, const QColor &color)
{
    const QString name = m_folder->filePath(path + u".png"_s);
    QVERIFY(QDir().mkpath(QFileInfo(name).path()));
    QImage picture(4, 4, QImage::Format_ARGB32);
    picture.fill(color);
    QVERIFY(picture.save(name));
    m_names.insert(color.rgb(), QFileInfo(name).completeBaseName());
}

void StageTest::init()
{
    m_folder = std::make_unique<QTemporaryDir>();
    m_names.clear();
    addPicture(u"background/court/defenseempty"_s, Qt::darkBlue);
    addPicture(u"background/court/defensedesk"_s, Qt::darkCyan);
    addPicture(u"background/court/witnessempty"_s, Qt::darkGray);
    addPicture(u"background/court/stand"_s, Qt::darkYellow);
    addPicture(u"characters/nick/(a)normal"_s, Qt::green);
    addPicture(u"characters/nick/(b)normal"_s, Qt::yellow);
    addPicture(u"characters/maya/(a)happy"_s, Qt::magenta);
    addPicture(u"characters/edgeworth/(a)stern"_s, Qt::red);
    addFile(u"characters/nick/char.ini"_s, "[Options]\nshowname=Phoenix\nblips=male\n");
    addFile(u"sounds/blips/male.wav"_s, wavFile(ao::audio::Frames(1000), ao::audio::mixRate));

    m_media = std::make_unique<MediaManager>(ao::media::MediaOptions());
    m_media->useServer(QUrl(u"http://127.0.0.1:1/base/"_s), {});
    m_media->setSources(ao::media::Source::Folders);
    m_media->setFolders({m_folder->path()}, {});
    m_sprites = std::make_unique<Sprites>(*m_media);
    m_sounds = std::make_unique<Sounds>(*m_media);
    m_player = std::make_unique<ao::audio::AudioPlayer>(ao::audio::AudioPlayer::Device::None);
    m_window = std::make_unique<QQuickWindow>();
    m_window->resize(windowSize);
    makeStage(ao::timing::TimeSource::ofComputer());
}

void StageTest::makeStage(ao::timing::TimeSource &time)
{
    m_stage.reset();
    m_viewports = std::make_unique<ao::stage::Viewports>(time);
    for (Viewport *viewport :
         {&m_viewports->scene, &m_viewports->overChatbox, &m_viewports->sticker, &m_viewports->comment}) {
        viewport->setParentItem(m_window->contentItem());
        viewport->setSize(windowSize);
    }
    m_window->show();
    m_stage = std::make_unique<Stage>(*m_viewports, *m_media, *m_sprites, *m_sounds, *m_player);
    m_stage->setAssets(ao::courtroom::AssetAddresses(u"http://127.0.0.1:1/base/"_s));
    m_stage->setBackground({.name = u"Court"_s, .position = std::nullopt});
}

void StageTest::useSteppedTime()
{
    m_time = std::make_unique<ao::timing::SteppedTime>();
    makeStage(*m_time);
}

bool StageTest::playUntil(const std::function<bool()> &isReached)
{
    constexpr milliseconds step(10);
    constexpr milliseconds longest(20'000);
    const auto isLoaded = [this] { return !m_stage->isLoading() && !m_sprites->isLoading() && !m_sounds->isLoading(); };
    // What has come is taken first by everyone who waited for it, and can lead to more.
    const auto isSettled = [&] {
        if (!isLoaded()) {
            return false;
        }
        QCoreApplication::processEvents();
        return isLoaded();
    };
    for (milliseconds played(0); played < longest; played += step) {
        if (!QTest::qWaitFor(isSettled)) {
            return false;
        }
        if (isReached()) {
            return true;
        }
        m_time->moveTo(m_time->now() + step);
    }
    return false;
}

void StageTest::cleanup()
{
    m_stage.reset();
    m_viewports.reset();
    m_time.reset();
    m_window.reset();
    m_player.reset();
    m_sounds.reset();
    m_sprites.reset();
    m_media.reset();
}

QStringList StageTest::layersOf(const Viewport &viewport) const
{
    QStringList names;
    for (const Layer &layer : viewport.layers()) {
        names.append(layer.picture.size() > 1 ? u"moving"_s : m_names.value(layer.picture.image(0).pixel(0, 0)));
    }
    return names;
}

void StageTest::aMessageShowsItsScene()
{
    add(says(u"Hold on, everyone"_s));
    QTRY_COMPARE(layers(), (QStringList{u"defenseempty"_s, u"(b)normal"_s, u"defensedesk"_s}));
    QVERIFY(m_stage->text().isVisible);
    QCOMPARE(m_stage->text().showname, u"Phoenix"_s);
    QTRY_COMPARE(layers(), (QStringList{u"defenseempty"_s, u"(a)normal"_s, u"defensedesk"_s}));
    QVERIFY(m_stage->text().isFinished);
}

void StageTest::theTextAppearsLetterByLetter()
{
    QList<qsizetype> shown;
    connect(m_stage.get(), &Stage::textChanged, this, [&] {
        if (shown.isEmpty() || shown.constLast() != m_stage->text().shown) {
            shown.append(m_stage->text().shown);
        }
    });
    add(says(u"abcdef"_s));
    QTRY_VERIFY(m_stage->text().isFinished);
    QCOMPARE(shown.constLast(), 6);
    QVERIFY(shown.size() >= 4);
    QVERIFY(std::ranges::is_sorted(shown));

    ChatMessage more = says(u"gh"_s);
    more.isAdditive = true;
    add(more);
    QTRY_COMPARE(m_stage->text().text.text, u"gh"_s);
    QCOMPARE(m_stage->text().before.text, u"abcdef"_s);
}

void StageTest::thePositionDecidesTheScenery()
{
    ChatMessage message = says(u"a"_s);
    message.position = u"wit"_s;
    add(message);
    QTRY_COMPARE(layers(), (QStringList{u"witnessempty"_s, u"(a)normal"_s, u"stand"_s}));
    // One that the background does not have is shown at the witness stand.
    message.position = u"roof"_s;
    message.desk = ao2::DeskModifier::hidden;
    add(message);
    QTRY_COMPARE(layers(), (QStringList{u"witnessempty"_s, u"(a)normal"_s}));
}

// The stage goes from one position or background to the next at once, with its desk.
void StageTest::theBackgroundNeverGoesInBetween()
{
    addPicture(u"background/office/defenseempty"_s, Qt::white);
    addPicture(u"background/office/defensedesk"_s, Qt::black);
    add(says(u"a"_s));
    QTRY_VERIFY(m_stage->text().isFinished);

    const auto showsUntil = [this](const QStringList &last) {
        QList<QStringList> seen;
        const auto look = [&] {
            QStringList scenery = layers();
            scenery.removeIf([](const QString &name) { return name.contains(u"normal"); });
            if (seen.isEmpty() || seen.constLast() != scenery) {
                seen.append(scenery);
            }
            return scenery == last;
        };
        (void)QTest::qWaitFor([&] { return look(); });
        return seen;
    };
    const QStringList defense{u"defenseempty"_s, u"defensedesk"_s};
    const QStringList witness{u"witnessempty"_s, u"stand"_s};
    ChatMessage message = says(u"b"_s);
    message.position = u"wit"_s;
    add(message);
    QCOMPARE(showsUntil(witness), (QList<QStringList>{defense, witness}));
    QTRY_VERIFY(m_stage->text().isFinished);

    m_stage->setBackground({.name = u"office"_s, .position = u"def"_s});
    QCOMPARE(showsUntil(defense), (QList<QStringList>{witness, defense}));
    QCOMPARE(m_viewports->scene.layers().constFirst().picture.image(0).pixelColor(0, 0), QColor(Qt::white));

    // The same one again changes nothing.
    m_stage->setBackground({.name = u"office"_s, .position = std::nullopt});
    QCOMPARE(layers(), defense);
}

void StageTest::aPreanimationPlaysBeforeTheText()
{
    addMoving(u"characters/nick/point"_s);
    ChatMessage message = says(u"abc"_s);
    message.preanimation = ao::courtroom::Preanimation{.name = u"point"_s, .textWaits = true};
    // It began between these two, and a busy computer sees it late.
    const auto earliest = m_viewports->scene.now();
    add(message);
    QTRY_COMPARE(layers(), (QStringList{u"defenseempty"_s, u"moving"_s, u"defensedesk"_s}));
    const auto latest = m_viewports->scene.now();
    QVERIFY(!m_stage->text().isVisible);
    QTRY_VERIFY(m_stage->text().isVisible);
    const auto end = m_viewports->scene.now();
    QVERIFY2(end - earliest > milliseconds(400), qPrintable(QString::number((end - earliest).count())));
    QVERIFY2(end - latest < milliseconds(800), qPrintable(QString::number((end - latest).count())));
    QTRY_COMPARE(layers().value(1), u"(a)normal"_s);
}

void StageTest::aShoutLiesOverTheLastScene()
{
    addMoving(u"misc/default/objection_bubble"_s);
    add(says(u"a"_s));
    QTRY_VERIFY(m_stage->text().isFinished);
    ChatMessage message = says(u"b"_s);
    message.position = u"wit"_s;
    message.shout = ao2::ShoutModifier::objection;
    add(message);
    QTRY_COMPARE(layers(), (QStringList{u"defenseempty"_s, u"(a)normal"_s, u"defensedesk"_s, u"moving"_s}));
    QTRY_COMPARE(layers(), (QStringList{u"witnessempty"_s, u"(a)normal"_s, u"stand"_s}));
}

void StageTest::thePartnerStandsBehindOrInFront()
{
    ChatMessage message = says(u"a"_s);
    message.offset = {.x = 25, .y = 0};
    message.partner = ao::courtroom::Partner{
        .characterId = 1, .folder = u"Maya"_s, .emote = u"happy"_s, .offset = {.x = -25, .y = 10}, .isFlipped = true};
    add(message);
    QTRY_COMPARE(layers(), (QStringList{u"defenseempty"_s, u"(a)happy"_s, u"(a)normal"_s, u"defensedesk"_s}));
    QCOMPARE(m_viewports->scene.layers().at(1).offset, QPointF(-0.25, 0.1));
    QVERIFY(m_viewports->scene.layers().at(1).isMirrored);
    QCOMPARE(m_viewports->scene.layers().at(2).offset, QPointF(0.25, 0));
    message.partner->isSpeakerInFront = false;
    add(message);
    QTRY_COMPARE(layers(), (QStringList{u"defenseempty"_s, u"(a)normal"_s, u"(a)happy"_s, u"defensedesk"_s}));
}

void StageTest::aGroupStandsInItsOrder()
{
    ChatMessage message = says(u"a"_s);
    message.group = groupShownAs(ao::courtroom::PairLayout::Together);
    message.group->figures.first().position = u"def"_s;
    // Of an old client.
    message.partner = ao::courtroom::Partner{.characterId = 1, .folder = u"Maya"_s, .emote = u"happy"_s, .offset = {}};
    add(message);
    QTRY_COMPARE(layers(),
                 (QStringList{u"defenseempty"_s, u"(a)happy"_s, u"(a)normal"_s, u"(a)stern"_s, u"defensedesk"_s}));
    QCOMPARE(m_viewports->scene.layers().at(1).offset, QPointF(-0.25, 0.1));
    QCOMPARE(m_viewports->scene.layers().at(3).offset, QPointF(0.3, 0));
}

void StageTest::whoeverIsElsewhereIsNotBesideTheSpeaker()
{
    addPicture(u"background/court/prosecutorempty"_s, Qt::darkRed);
    using ao::courtroom::PairLayout;
    for (const PairLayout layout : {PairLayout::Together, PairLayout::Follow}) {
        ChatMessage message = says(u"a"_s);
        message.group = groupShownAs(layout);
        message.group->figures.first().position = u"pro"_s;
        add(message);
        QTRY_COMPARE(layers(), (QStringList{u"defenseempty"_s, u"(a)happy"_s, u"(a)normal"_s, u"defensedesk"_s}));

        // The camera cuts to where they are.
        message.position = u"pro"_s;
        add(message);
        QTRY_COMPARE(layers(), (QStringList{u"prosecutorempty"_s, u"(a)normal"_s, u"(a)stern"_s}));
        QVERIFY(!m_viewports->scene.layers().constFirst().slide);
    }
}

void StageTest::theCameraFollowsTheSpeakerOfAGroup()
{
    ChatMessage message = says(u"a"_s);
    message.offset = {.x = 20, .y = 5};
    message.group = groupShownAs(ao::courtroom::PairLayout::Follow);
    message.group->figures.first().position = u"def"_s;
    add(message);
    QTRY_COMPARE(m_viewports->scene.layers().size(), 5);
    const auto place = [this](qsizetype layer) { return m_viewports->scene.layers().at(layer).offset; };
    QCOMPARE(place(0), QPointF(-0.2, 0));
    QCOMPARE(place(1), QPointF(-0.45, 0.1));
    QCOMPARE(place(2), QPointF(0, 0.05));
    QCOMPARE(place(4), QPointF(-0.2, 0));
    // It is there at once.
    QVERIFY(!m_viewports->scene.layers().at(0).slide);

    message.offset = {.x = -30, .y = 0};
    add(message);
    QTRY_COMPARE(place(0), QPointF(0.3, 0));
    QCOMPARE(m_viewports->scene.layers().at(0).slide->from, QPointF(-0.2, 0));
    QCOMPARE(m_viewports->scene.layers().at(2).slide->from, QPointF(-0.5, 0));

    m_stage->setOptions({.slides = false});
    message.offset = {.x = 10, .y = 0};
    add(message);
    QTRY_COMPARE(place(0), QPointF(-0.1, 0));
    QVERIFY(!m_viewports->scene.layers().at(0).slide);

    // Everybody else is where they were.
    message.group.reset();
    add(message);
    QTRY_COMPARE(place(0), QPointF());
    QCOMPARE(place(1), QPointF(0.1, 0));
}

void StageTest::aWideCourtIsMadeOfItsPositions()
{
    addPicture(u"background/court/prosecutorempty"_s, Qt::darkRed);
    addPicture(u"background/court/prosecutiondesk"_s, Qt::darkMagenta);
    ChatMessage message = says(u"a"_s);
    message.group = groupShownAs(ao::courtroom::PairLayout::Wide);
    add(message);
    QTRY_COMPARE(layers(),
                 (QStringList{u"witnessempty"_s, u"prosecutorempty"_s, u"defenseempty"_s, u"(a)happy"_s, u"(a)normal"_s,
                              u"(a)stern"_s, u"stand"_s, u"prosecutiondesk"_s, u"defensedesk"_s}));
    const auto place = [this](qsizetype layer) { return m_viewports->scene.layers().at(layer).offset.x(); };
    QCOMPARE(place(0), 1);
    QCOMPARE(place(1), 2);
    QCOMPARE(place(2), 0);
    QCOMPARE(place(5), 2.3);

    // The camera goes to the other bench.
    message.position = u"pro"_s;
    add(message);
    QTRY_COMPARE(layers().at(2), u"prosecutorempty"_s);
    QCOMPARE(place(2), 0);
    QCOMPARE(m_viewports->scene.layers().at(2).slide->from.x(), 2);
    QCOMPARE(layers().at(0), u"defenseempty"_s);
    QCOMPARE(place(0), -2);
    QCOMPARE(m_viewports->scene.layers().at(0).slide->from.x(), 0);
}

void StageTest::aWideCourtCanBeOnePicture()
{
    addFile(u"background/hall/design.ini"_s, "[court:def]\norigin=1\n[court:pro]\norigin=3\n");
    addPicture(u"background/hall/court"_s, Qt::darkGreen);
    m_stage->setBackground({.name = u"hall"_s, .position = std::nullopt});
    ChatMessage message = says(u"a"_s);
    message.group = groupShownAs(ao::courtroom::PairLayout::Wide);
    add(message);
    QTRY_COMPARE(layers(), (QStringList{u"court"_s, u"(a)happy"_s, u"(a)normal"_s, u"(a)stern"_s}));
    const double defence = m_viewports->scene.layers().at(0).offset.x();
    // Two of four pixels away, on a picture as wide as three quarters of the stage.
    QCOMPARE(m_viewports->scene.layers().at(3).offset.x(), 0.3 + (0.75 / 2));
    message.position = u"pro"_s;
    add(message);
    QTRY_COMPARE(m_viewports->scene.layers().at(0).offset.x(), -defence);
    QCOMPARE(m_viewports->scene.layers().at(0).slide->from.x(), defence);
}

void StageTest::commentsComeFromTheCorner()
{
    addPicture(u"characters/maya/(b)happy"_s, Qt::white);
    ChatMessage message = says(QString(200, u'a'));
    message.group = groupShownAs(ao::courtroom::PairLayout::Commentary);
    add(message);
    const Comments &comments = m_stage->comments();
    // One who has the stage stands there alone.
    QTRY_COMPARE(layers(), (QStringList{u"defenseempty"_s, u"(b)normal"_s, u"defensedesk"_s}));
    QVERIFY(!comments.isVisible());

    QSignalSpy began(m_stage.get(), &Stage::began);
    ChatMessage comment = says(u"Hold on"_s);
    comment.character = u"Maya"_s;
    comment.emote = u"happy"_s;
    comment.shout = ao2::ShoutModifier::objection;
    comment.group = message.group;
    comment.group->speaker = 2;
    add(comment);
    QTRY_VERIFY(comments.isVisible());
    QCOMPARE(began.size(), 1);
    QCOMPARE(comments.player(), 2);
    QVERIFY(!comments.isKnown());
    QTRY_COMPARE(layersOf(m_viewports->comment), (QStringList{u"defenseempty"_s, u"(b)happy"_s, u"defensedesk"_s}));
    QTRY_VERIFY(comments.text().isFinished);
    QCOMPARE(comments.text().text.text, u"Hold on"_s);
    // Meanwhile the other one goes on.
    QVERIFY(!m_stage->text().isFinished);
    QCOMPARE(m_stage->text().text.text.size(), 200);
    QVERIFY(m_viewports->scene.layers().size() == 3);

    // Whoever is not in the group sends them away, but they are known when they come back.
    m_stage->setOptions({.textStay = milliseconds(0)});
    add(says(u"b"_s));
    QTRY_VERIFY(!comments.isVisible());
    QVERIFY(m_viewports->comment.layers().isEmpty());
    // Nobody comments on them.
    add(comment);
    QTRY_COMPARE(layers().value(1), u"(b)happy"_s);
    QCOMPARE(m_stage->text().text.text, u"Hold on"_s);
    QVERIFY(!comments.isVisible());
    add(message);
    add(comment);
    QTRY_VERIFY(comments.isVisible());
    QVERIFY(comments.isKnown());
    m_stage->clear();
    QVERIFY(!comments.isVisible());
}

void StageTest::whoeverCommentsLeavesTheStage()
{
    using ao::courtroom::PairLayout;
    const QStringList everybody{u"defenseempty"_s, u"(a)happy"_s, u"(a)normal"_s, u"defensedesk"_s};
    const QStringList phoenix{u"defenseempty"_s, u"(a)normal"_s, u"defensedesk"_s};
    const QStringList maya{u"defenseempty"_s, u"(a)happy"_s, u"defensedesk"_s};
    const Comments &comments = m_stage->comments();
    ChatMessage message = says(u"a"_s);
    message.group = groupShownAs(PairLayout::Together);
    add(message);
    QTRY_COMPARE(layers(), everybody);
    m_stage->giveStageTo(1);
    QCOMPARE(layers(), phoenix);

    // The one who spoke last goes, and comments before the other one has said anything.
    add(message);
    QTRY_COMPARE(layers(), everybody);
    m_stage->giveStageTo(2);
    QCOMPARE(layers(), maya);
    ChatMessage comment = says(u"b"_s);
    comment.group = groupShownAs(PairLayout::Commentary);
    comment.group->focus = 2;
    add(comment);
    QTRY_VERIFY(comments.isVisible());
    QCOMPARE(layers(), maya);

    // Who is not in the group finds out with the first comment.
    add(message);
    QTRY_COMPARE(layers(), everybody);
    QVERIFY(!comments.isVisible());
    add(comment);
    QTRY_VERIFY(comments.isVisible());
    QCOMPARE(layers(), maya);

    // Somebody else has the stage while Maya gets it.
    message.group = groupShownAs(PairLayout::Commentary);
    add(message);
    QTRY_COMPARE(layers(), phoenix);
    m_stage->giveStageTo(2);
    QCOMPARE(layers(), maya);

    // A message from before the group.
    message.group.reset();
    add(message);
    QTRY_COMPARE(layers(), phoenix);
    add(comment);
    QTRY_VERIFY(comments.isVisible());
    QCOMPARE(layers(), (QStringList{u"defenseempty"_s, u"defensedesk"_s}));

    // Nobody knows how that player looks.
    message.group = groupShownAs(PairLayout::Together);
    add(message);
    QTRY_COMPARE(layers(), everybody);
    m_stage->giveStageTo(7);
    QCOMPARE(layers(), everybody);
}

void StageTest::aCommentatorStandsAtTheirOwnPosition()
{
    addPicture(u"background/court/prosecutorempty"_s, Qt::darkRed);
    addPicture(u"background/court/prosecutiondesk"_s, Qt::darkMagenta);
    addPicture(u"background/other/prosecutorempty"_s, Qt::darkRed);
    ChatMessage message = says(QString(200, u'a'));
    message.group = groupShownAs(ao::courtroom::PairLayout::Commentary);
    add(message);
    ChatMessage comment = says(u"Hold on"_s);
    comment.character = u"Maya"_s;
    comment.emote = u"happy"_s;
    comment.position = u"pro"_s;
    comment.group = message.group;
    comment.group->speaker = 2;
    m_stage->setOptions({.textStay = milliseconds(0)});
    add(comment);
    QTRY_COMPARE(layersOf(m_viewports->comment),
                 (QStringList{u"prosecutorempty"_s, u"(a)happy"_s, u"prosecutiondesk"_s}));
    QCOMPARE(layers().constFirst(), u"defenseempty"_s);

    // Their desk goes when their emote hides it.
    comment.desk = ao2::DeskModifier::hidden;
    add(comment);
    QTRY_COMPARE(layersOf(m_viewports->comment), (QStringList{u"prosecutorempty"_s, u"(a)happy"_s}));

    // They stay while the background changes behind them, and one without a desk has none.
    comment.desk = ao2::DeskModifier::shown;
    add(comment);
    QTRY_COMPARE(m_viewports->comment.layers().size(), 3);
    m_stage->setBackground({.name = u"other"_s, .position = std::nullopt});
    QTRY_COMPARE(layersOf(m_viewports->comment), (QStringList{u"prosecutorempty"_s, u"(a)happy"_s}));
}

// Whoever listens can be half gone by then.
void StageTest::nobodyHearsOfTheCornerAtTheEnd()
{
    ChatMessage comment = says(u"Hold on"_s);
    comment.group = groupShownAs(ao::courtroom::PairLayout::Commentary);
    add(comment);
    comment.group->speaker = 2;
    add(comment);
    QTRY_VERIFY(m_stage->comments().isVisible());
    int told = 0;
    connect(&m_stage->comments(), &Comments::changed, this, [&told] { ++told; });
    connect(&m_stage->comments(), &Comments::textChanged, this, [&told] { ++told; });
    m_stage.reset();
    QCOMPARE(told, 0);
}

void StageTest::whatNeverPlaysIsToldOf()
{
    QStringList skipped;
    connect(m_stage.get(), &Stage::skipped, this, [&](const ChatMessage &message) { skipped.append(message.text); });
    ChatMessage message = says(u"a"_s);
    message.group = groupShownAs(ao::courtroom::PairLayout::Commentary);
    ChatMessage comment = says(QString(200, u'c'));
    comment.group = message.group;
    comment.group->speaker = 2;
    add(message);
    add(comment);
    QTRY_VERIFY(m_stage->comments().isVisible());
    comment.text = u"waits"_s;
    add(comment);
    // Somebody who is not in the group closes the corner.
    add(says(QString(200, u'b')));
    QTRY_COMPARE(skipped, QStringList{u"waits"_s});
    QVERIFY(!m_stage->comments().isVisible());

    add(message);
    m_stage->clear();
    QCOMPARE(skipped, (QStringList{u"waits"_s, u"a"_s}));
}

void StageTest::aCommentWaitsForWhatItIsAbout()
{
    ChatMessage message = says(u"first"_s);
    message.group = groupShownAs(ao::courtroom::PairLayout::Commentary);
    ChatMessage comment = message;
    comment.text = u"comment"_s;
    comment.group->speaker = 2;
    QStringList said;
    connect(m_stage.get(), &Stage::began, this,
            [&said](const PreparedMessage &begun) { said.append(begun.message().text); });
    add(message);
    QTRY_COMPARE(said.size(), 1);
    message.text = u"second"_s;
    add(message);
    add(comment);
    QTRY_COMPARE(said, (QStringList{u"first"_s, u"second"_s, u"comment"_s}));
}

void StageTest::commentsCanStayInTheLog()
{
    m_stage->setOptions({.comments = false});
    ChatMessage comment = says(u"comment"_s);
    comment.group = groupShownAs(ao::courtroom::PairLayout::Commentary);
    comment.group->speaker = 2;
    QSignalSpy began(m_stage.get(), &Stage::began);
    add(comment);
    QTRY_COMPARE(began.size(), 1);
    QVERIFY(!m_stage->comments().isVisible());
    QVERIFY(m_viewports->comment.layers().isEmpty());
}

void StageTest::aNarratorLeavesTheSpeaker()
{
    add(says(u"a"_s));
    QTRY_VERIFY(m_stage->text().isFinished);
    ChatMessage message = says(u"Later that day"_s);
    message.emote.clear();
    message.position = u"wit"_s;
    add(message);
    QTRY_COMPARE(layers(), (QStringList{u"witnessempty"_s, u"(a)normal"_s, u"stand"_s}));
    QCOMPARE(m_stage->text().text.text, u"Later that day"_s);
}

void StageTest::messagesWaitForEachOther()
{
    useSteppedTime();
    add(says(u"abcde"_s));
    add(says(u"fghij"_s));
    QVERIFY(playUntil([this] { return m_stage->text().text.text == u"abcde"; }));
    QCOMPARE(m_stage->waiting(), 1);
    QVERIFY(playUntil([this] { return m_stage->text().isFinished; }));
    const auto end = m_viewports->scene.now();
    QVERIFY(playUntil([this] { return m_stage->text().text.text == u"fghij"; }));
    const auto pause = m_viewports->scene.now() - end;
    QVERIFY2(pause > milliseconds(120) && pause < milliseconds(500), qPrintable(QString::number(pause.count())));
    QCOMPARE(m_stage->waiting(), 0);
}

void StageTest::aShoutInterrupts()
{
    useSteppedTime();
    ChatMessage first = says(QString(200, u'a'));
    ChatMessage shout = says(u"No"_s);
    shout.shout = ao2::ShoutModifier::hold_it;
    add(says(u"x"_s));
    add(first);
    add(shout);
    QVERIFY(playUntil([&] { return m_stage->text().text.text == first.text; }));
    const auto start = m_viewports->scene.now();
    QVERIFY(playUntil([this] { return m_stage->text().text.text == u"No"; }));
    const auto took = m_viewports->scene.now() - start;
    QVERIFY2(took > milliseconds(1300) && took < milliseconds(2000), qPrintable(QString::number(took.count())));
}

void StageTest::nothingMovesWhilePaused()
{
    useSteppedTime();
    add(says(QString(40, u'a')));
    QVERIFY(playUntil([this] { return m_stage->text().shown > 2; }));
    m_stage->setPaused(true);
    const auto time = m_viewports->scene.now();
    const qsizetype shown = m_stage->text().shown;
    m_time->moveTo(m_time->now() + milliseconds(10'000));
    QCoreApplication::processEvents();
    QCOMPARE(m_viewports->scene.now(), time);
    QCOMPARE(m_stage->text().shown, shown);

    m_stage->setPaused(false);
    QVERIFY(playUntil([&] { return m_stage->text().shown > shown; }));
    QVERIFY(playUntil([this] { return m_stage->text().isFinished; }));
    const auto took = m_viewports->scene.now();
    QVERIFY2(took < milliseconds(4000), qPrintable(QString::number(took.count())));
}

void StageTest::aJumpShowsAMoment()
{
    m_stage->setPaused(true);
    ChatMessage message = says(QString(40, u'a'));
    message.isAdditive = true;
    message.shakes = {milliseconds(0)};
    const auto jump = [this, &message](milliseconds played) {
        m_stage->jumpTo(std::make_shared<const ChatMessage>(message), played, {.text = u"before"_s, .styles = {}});
    };
    jump(milliseconds(500));
    QTRY_COMPARE(layers(), (QStringList{u"defenseempty"_s, u"(b)normal"_s, u"defensedesk"_s}));
    const qsizetype shown = m_stage->text().shown;
    QVERIFY2(shown > 5 && shown < 25, qPrintable(QString::number(shown)));
    QCOMPARE(m_stage->text().before.text, u"before"_s);
    QVERIFY(!m_stage->isShaking());
    QVERIFY(!m_stage->isIdle());

    jump(milliseconds(300));
    QTRY_VERIFY(m_stage->text().shown < shown);
    QVERIFY(m_stage->text().shown > 0);

    jump(milliseconds(60'000));
    QTRY_VERIFY(m_stage->text().isFinished);
    QCOMPARE(layers(), (QStringList{u"defenseempty"_s, u"(a)normal"_s, u"defensedesk"_s}));
    QVERIFY(m_stage->isIdle());
}

void StageTest::aJumpDropsWhatWaits()
{
    add(says(QString(200, u'a')));
    add(says(u"never"_s));
    QTRY_VERIFY(m_stage->text().shown > 0);
    m_stage->jumpTo(std::make_shared<const ChatMessage>(says(u"now"_s)), milliseconds(0));
    // Itself, while its files are on their way.
    QVERIFY(m_stage->waiting() <= 1);
    // The scene does not go while the files of the next one are on their way.
    QVERIFY(!layers().isEmpty());
    QTRY_COMPARE(m_stage->text().text.text, u"now"_s);
    QTRY_VERIFY(m_stage->isIdle());
    QCOMPARE(m_stage->text().text.text, u"now"_s);
}

void StageTest::nobodyStaysWhenItIsCleared()
{
    ChatMessage message = says(u"a"_s);
    message.evidence = 0;
    add(message);
    QTRY_VERIFY(m_stage->evidence().has_value());
    m_stage->clear();
    QCOMPARE(layers(), (QStringList{u"defenseempty"_s, u"defensedesk"_s}));
    QVERIFY(!m_stage->text().isVisible);
    QVERIFY(!m_stage->evidence());
    QVERIFY(m_stage->isIdle());
}

void StageTest::missingFilesDoNotStopAMessage()
{
    ChatMessage message = says(u"I am not here"_s);
    message.character = u"Nobody"_s;
    message.preanimation = ao::courtroom::Preanimation{.name = u"point"_s, .textWaits = true};
    message.shout = ao2::ShoutModifier::custom;
    message.sound = ao::courtroom::MessageSound{.name = u"nothing"_s};
    add(message);
    QTRY_VERIFY(m_stage->text().isFinished);
    QCOMPARE(m_stage->text().showname, u"Nobody"_s);
    QCOMPARE(layers(), (QStringList{u"defenseempty"_s, u"defensedesk"_s}));
}

void StageTest::theThemeShowsThatAPictureIsMissing()
{
    m_names.insert(QColor(Qt::magenta).rgba(), u"missing"_s);
    QImage picture(4, 4, QImage::Format_ARGB32_Premultiplied);
    picture.fill(Qt::magenta);
    ao::images::Animation missing;
    missing.append({.image = picture, .visible = picture.rect(), .changed = picture.rect()});
    missing.finish(1);
    addPicture(u"characters/nick/(a)quiet"_s, Qt::white);

    ChatMessage message = says(u"abc"_s);
    message.character = u"Nobody"_s;
    message.partner = ao::courtroom::Partner{.characterId = 1, .folder = u"Nobody"_s, .emote = u"x"_s, .offset = {}};
    add(message);
    QTRY_VERIFY(m_stage->text().isFinished);
    QCOMPARE(layers(), (QStringList{u"defenseempty"_s, u"defensedesk"_s}));
    // Also for whoever is there already.
    m_sprites->setMissingPicture(missing);
    QCOMPARE(layers(), (QStringList{u"defenseempty"_s, u"missing"_s, u"missing"_s, u"defensedesk"_s}));

    // Only the talking picture is missing.
    message = says(QString(100, u'a'));
    message.emote = u"quiet"_s;
    add(message);
    QTRY_COMPARE(m_stage->text().text.text.size(), 100);
    QTRY_COMPARE(layers(), (QStringList{u"defenseempty"_s, u"missing"_s, u"defensedesk"_s}));

    // Nobody speaks, and no picture is missing.
    m_stage->clear();
    message = says(u"Later"_s);
    message.emote.clear();
    add(message);
    QTRY_VERIFY(m_stage->text().isFinished);
    QCOMPARE(layers(), (QStringList{u"defenseempty"_s, u"defensedesk"_s}));
}

void StageTest::aMissingPreanimationIsNotShown()
{
    QImage picture(4, 4, QImage::Format_ARGB32_Premultiplied);
    picture.fill(Qt::magenta);
    ao::images::Animation missing;
    missing.append({.image = picture, .visible = picture.rect(), .changed = picture.rect()});
    m_sprites->setMissingPicture(missing);
    ChatMessage message = says(u"abc"_s);
    message.preanimation = ao::courtroom::Preanimation{.name = u"nowhere"_s, .textWaits = true};
    add(message);
    while (!m_stage->text().isFinished) {
        QTest::qWait(1);
        for (const Layer &layer : m_viewports->scene.layers()) {
            QVERIFY(layer.picture.image(0).pixelColor(0, 0) != QColor(Qt::magenta));
        }
    }
    QCOMPARE(layers(), (QStringList{u"defenseempty"_s, u"(a)normal"_s, u"defensedesk"_s}));
}

void StageTest::aBackgroundWithAPositionStartsOver()
{
    addPicture(u"background/office/witnessempty"_s, Qt::white);
    add(says(u"a"_s));
    QTRY_VERIFY(m_stage->text().isFinished);
    m_stage->setBackground({.name = u"office"_s, .position = u"wit"_s});
    QTRY_COMPARE(layers(), QStringList{u"witnessempty"_s});
    QCOMPARE(m_viewports->scene.layers().constFirst().picture.image(0).pixelColor(0, 0), QColor(Qt::white));
    QVERIFY(!m_stage->text().isVisible);
}

void StageTest::theSceneShakes()
{
    ChatMessage message = says(u"a"_s);
    message.shakes = {milliseconds(0)};
    add(message);
    QTRY_VERIFY(m_stage->isShaking());
    QVERIFY(m_viewports->scene.layers().at(0).shake.has_value());
    QVERIFY(m_viewports->scene.layers().at(1).shake.has_value());
    QVERIFY(!m_viewports->scene.layers().at(2).shake.has_value());
    QTRY_VERIFY(!m_stage->isShaking());
    QVERIFY(!m_viewports->scene.layers().at(0).shake.has_value());
}

void StageTest::aFlashIsLeftToTheTheme()
{
    ChatMessage message = says(u"a"_s);
    message.hasRealization = true;
    add(message);
    QTRY_COMPARE(m_stage->flashes(), 1);
    QVERIFY(!m_stage->hasEffectOverChatbox());
    add(says(u"b"_s));
    QTRY_COMPARE(m_stage->flashes(), 0);
}

void StageTest::aFlashCanBeAPicture()
{
    addMoving(u"themes/default/effects/realization"_s);
    addFile(u"themes/default/effects/effects.ini"_s, "realization=sfx-realization\n");
    ChatMessage message = says(u"a"_s);
    message.hasRealization = true;
    add(message);
    QTRY_VERIFY(m_stage->hasEffectOverChatbox());
    QCOMPARE(m_stage->flashes(), 0);
    QCOMPARE(m_viewports->overChatbox.layers().constFirst().fit, ao::viewport::Fit::Stretch);
}

void StageTest::effectsLieWhereTheirFileSays()
{
    addPicture(u"misc/fx/rain"_s, Qt::cyan);
    addMoving(u"misc/fx/hearts"_s);
    addFile(u"misc/fx/effects.ini"_s,
            "[version]\nmajor=2\n[0]\nname=rain\nlayer=behind\nloop=true\n[1]\nname=hearts\ncull=true\n");
    ChatMessage message = says(u"a"_s);
    message.effect = ao2::Effect{.name = u"rain"_s, .folder = u"fx"_s, .sound = {}};
    add(message);
    QTRY_COMPARE(layers(), (QStringList{u"defenseempty"_s, u"rain"_s, u"(a)normal"_s, u"defensedesk"_s}));

    message.effect->name = u"hearts"_s;
    add(message);
    QTRY_VERIFY(m_stage->hasEffectOverChatbox());
    QVERIFY(!layers().contains(u"rain"_s));
    QCOMPARE(m_viewports->overChatbox.layers().size(), 1);
    // Half a second later it has played.
    QTRY_VERIFY(!m_stage->hasEffectOverChatbox());
}

void StageTest::framesDoSomethingEachTimeTheyShow()
{
    useSteppedTime();
    addMoving(u"characters/maya/(a)happy"_s);
    QVERIFY(QFile::remove(m_folder->filePath(u"characters/maya/(a)happy.png"_s)));
    ChatMessage message = says({});
    message.character = u"Maya"_s;
    message.emote = u"happy"_s;
    message.frameEffects
        = ao::courtroom::FrameEffects{.shake = {}, .realization = u"-^(b)happy^(a)happy|1=1^"_s, .sound = {}};
    add(message);
    QVERIFY(playUntil([this] { return m_stage->flashes() == 1; }));
    // The picture takes half a second and starts over.
    const auto first = m_viewports->scene.now();
    QVERIFY(playUntil([this] { return m_stage->flashes() == 2; }));
    const auto took = m_viewports->scene.now() - first;
    QVERIFY2(took > milliseconds(400) && took < milliseconds(650), qPrintable(QString::number(took.count())));
}

void StageTest::theStageSlidesToTheSpeaker()
{
    useSteppedTime();
    addFile(u"background/hall/design.ini"_s,
            "[court:def]\norigin=1\nslide_ms_pro=300\n[court:pro]\norigin=3\nslide_ms_def=300\n");
    addPicture(u"background/hall/court"_s, Qt::darkGreen);
    m_stage->setBackground({.name = u"hall"_s, .position = std::nullopt});
    add(says(u"a"_s));
    QVERIFY(playUntil([this] { return m_stage->text().isFinished; }));
    const QStringList standing{u"court"_s, u"(a)normal"_s};
    QCOMPARE(layers(), standing);
    const double from = m_viewports->scene.layers().constFirst().offset.x();

    ChatMessage message = says(u"b"_s);
    message.character = u"Maya"_s;
    message.emote = u"happy"_s;
    message.position = u"pro"_s;
    message.slides = true;
    std::optional<decltype(m_viewports->scene.now())> speaks;
    connect(m_stage.get(), &Stage::textChanged, this, [this, &speaks] {
        if (!speaks && m_stage->text().isVisible) {
            speaks = m_viewports->scene.now();
        }
    });
    add(message);
    const QStringList both{u"court"_s, u"(a)normal"_s, u"(a)happy"_s};
    QVERIFY(playUntil([&] { return layers() == both; }));
    speaks.reset();
    const QList<Layer> sliding = m_viewports->scene.layers();
    const double way = sliding.at(0).offset.x() - from;
    QCOMPARE(sliding.at(0).slide->from.x(), from);
    QVERIFY(way < 0);
    QCOMPARE(sliding.at(1).slide->from.x(), 0);
    QCOMPARE(sliding.at(1).offset.x(), way);
    QCOMPARE(sliding.at(2).slide->from.x(), -way);
    QCOMPARE(sliding.at(2).offset.x(), 0);
    QVERIFY(!m_stage->text().isVisible);
    const QStringList other{u"court"_s, u"(a)happy"_s};
    QVERIFY(playUntil([&] { return layers() == other; }));
    // 300 ms of sliding and as long a rest.
    QVERIFY(playUntil([&] { return speaks.has_value(); }));
    const auto took = *speaks - sliding.at(0).slide->start;
    QVERIFY2(took >= milliseconds(600) && took < milliseconds(900), qPrintable(QString::number(took.count())));
    QCOMPARE(m_viewports->scene.layers().constFirst().offset.x(), from + way);
    QVERIFY(!m_viewports->scene.layers().constFirst().slide.has_value());
}

void StageTest::thePlayerDecidesWhatShows()
{
    m_stage->setOptions({.shakes = false, .effects = false, .frameEffects = false, .slides = false});
    ChatMessage message = says(u"a"_s);
    message.shakes = {milliseconds(0)};
    message.hasRealization = true;
    message.frameEffects
        = ao::courtroom::FrameEffects{.shake = u"-^(b)normal|0=1^(a)normal|0=1^"_s, .realization = {}, .sound = {}};
    bool isAnythingShown = false;
    connect(m_stage.get(), &Stage::effectsChanged, this, [&isAnythingShown] { isAnythingShown = true; });
    add(message);
    QTRY_VERIFY(m_stage->text().isFinished);
    QCOMPARE(m_stage->flashes(), 0);
    QVERIFY(!isAnythingShown);
}

void StageTest::thePlayerDecidesHowFastItGoes()
{
    m_stage->setOptions({.textSpeed = {.letterTime = milliseconds(30), .lettersPerBlip = 0}});
    add(says(QString(40, u'a')));
    QTRY_VERIFY(m_stage->text().isFinished);
    QCOMPARE(m_stage->text().text.letters.at(10).time, milliseconds(300));
    QCOMPARE(m_stage->text().text.blips.size(), 1);
}

void StageTest::messagesCanInterruptEachOther()
{
    m_stage->setOptions({.textStay = milliseconds(0)});
    add(says(QString(200, u'a')));
    QTRY_VERIFY(m_stage->text().shown > 0);
    add(says(u"Stop"_s));
    // The first one would take eight seconds.
    QTRY_COMPARE(m_stage->text().text.text, u"Stop"_s);
}

void StageTest::aStickerComesWithTheChatbox()
{
    addPicture(u"themes/default/sticker/nick"_s, Qt::red);
    ChatMessage message = says(u"a"_s);
    message.shout = ao2::ShoutModifier::none;
    QVERIFY(!m_stage->hasSticker());
    add(message);
    QTRY_VERIFY(m_stage->hasSticker());
    QVERIFY(m_stage->text().isVisible);
    QCOMPARE(m_viewports->sticker.layers().size(), 1);

    // Nobody sees a chatbox without a text.
    add(says(QString()));
    QTRY_VERIFY(!m_stage->hasSticker());

    m_stage->setOptions({.stickers = false});
    add(message);
    QTRY_VERIFY(m_stage->text().isVisible);
    QTest::qWait(50);
    QVERIFY(!m_stage->hasSticker());
}

void StageTest::aStickerCanBeOfTheChatbox()
{
    addFile(u"characters/nick/char.ini"_s, "[Options]\nchat=Kurain\n");
    addFile(u"misc/kurain/config.ini"_s, "scaling = smooth\n");
    addPicture(u"misc/kurain/sticker/nick"_s, Qt::red);
    addMoving(u"themes/default/sticker/nick"_s);
    add(says(u"a"_s));
    QTRY_VERIFY(m_stage->hasSticker());
    QCOMPARE(m_viewports->sticker.layers().constFirst().picture.size(), 1);
    QTRY_COMPARE(m_viewports->sticker.layers().constFirst().scaling, ao::viewport::Scaling::Smooth);

    // Without the chatbox, its sticker is not there either.
    m_stage->setOptions({.ownChatboxes = false});
    add(says(u"b"_s));
    QTRY_VERIFY(m_stage->hasSticker() && m_viewports->sticker.layers().constFirst().picture.size() > 1);
}

void StageTest::whatDoesNotSayItsScalingHasTheUsualOne()
{
    addFile(u"characters/nick/char.ini"_s, "[Options]\nscaling=pixel\n");
    add(says(u"a"_s));
    QTRY_COMPARE(layers(), (QStringList{u"defenseempty"_s, u"(a)normal"_s, u"defensedesk"_s}));
    const auto scalings = [this] {
        QList<ao::viewport::Scaling> found;
        for (const Layer &layer : m_viewports->scene.layers()) {
            found.append(layer.scaling);
        }
        return found;
    };
    using enum ao::viewport::Scaling;
    QCOMPARE(scalings(), (QList{Automatic, Pixels, Automatic}));
    m_stage->setOptions({.usualScaling = ao::courtroom::PictureScaling::Smooth});
    QCOMPARE(scalings(), (QList{Smooth, Pixels, Smooth}));
}

// Whoever wanted it can be gone when its file is there: the player has left the server.
void StageTest::aLateSoundFindsNobody()
{
    constexpr int often = 50;
    for (int i = 0; i < often; ++i) {
        const ao::media::MediaKey key{.name = QUrl(u"http://127.0.0.1:1/base/sounds/general/%1"_s.arg(i)),
                                      .otherSpellings = {},
                                      .group = ao::media::Group::Sound};
        auto sounds = std::make_unique<Sounds>(*m_media);
        const auto sound = sounds->get({key.name}, key.group);
        const auto file = m_media->get(key);
        sounds.reset();
        QVERIFY(!file.isFinished());
        QTRY_VERIFY(file.isFinished());
        QVERIFY(sound.isCanceled());
    }
}

QTEST_MAIN(StageTest)

#include "tst_stage.moc"
