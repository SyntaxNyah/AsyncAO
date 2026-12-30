// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "../archive/makezip.h"
#include "../update/webserver.h"
#include "media/mediamanager.h"

#include <QDir>
#include <QFile>
#include <QFutureWatcher>
#include <QSignalSpy>
#include <QTemporaryDir>
#include <QTest>
#include <QThread>

#include <chrono>
#include <memory>
#include <optional>

using namespace Qt::StringLiterals;
using namespace std::chrono_literals;
using namespace ao::media;
using ao::update::stubs::WebServer;

class MediaManagerTest : public QObject
{
    Q_OBJECT

private Q_SLOTS:
    void init();
    void cleanup();

    void itFindsAFileOnTheServer();
    void whatWasFoundIsNotAskedForAgain();
    void itKeepsFilesBetweenSessions();
    void theServersFormatsAreUsedAsWritten();
    void theFormatThatWorkedIsTriedFirst();
    void theFirstSpellingWins();
    void aFailureIsNotTakenForAMissingFile();
    void theOrderOfThePlaces();
    void aKeptCopyOfTheServerWinsOverAFolder();
    void theirFoldersAreSearchedInEveryFormat();
    void aSourceCanBeSwitchedOff();
    void aFolderIsListed();
    void withoutTheWebKeptFilesStayUsable();
    void mirrorsComeAfterTheServer();
    void aRejectedFileIsPassedOver();
    void asksForTheSameAreAnsweredTogether();
    void whatIsNeededNowGoesFirst();
    void aCancelledSearchStops();
    void aSongFromElsewhere();
    void nothingElseFromElsewhere();
    void aSongIsHandedOutWhileItArrives();
    void aStreamedSongIsKept();
    void aSongAnywhereKeepsItsQuery();
    void aServerThatIsNotThereDoesNotHoldUpFolders();
    void aProxyThatCannotBeUsed();
    void manyFailuresAtOnce();
    void manySpellings();
    void foldersCanChangeDuringASearch();
    void itCanGoDuringASearch();
    void deletingItCancelsItsFutures();
    void itWorksFromAnotherThread();

private:
    void open();
    [[nodiscard]] QUrl url(const QString &path) const { return m_web->url(u"/base/"_s + path); }
    [[nodiscard]] MediaKey sprite(const QString &name) const;
    std::optional<MediaResult> find(const MediaKey &key);
    static std::optional<MediaResult> wait(const QFuture<MediaResult> &future);
    [[nodiscard]] bool write(const QString &path, const QByteArray &bytes) const;
    // What was asked of the server, without its list of formats.
    [[nodiscard]] QList<QByteArray> requests() const;

    std::unique_ptr<QTemporaryDir> m_folder;
    std::unique_ptr<WebServer> m_web;
    std::unique_ptr<MediaManager> m_media;
};

namespace {

QByteArray bytesOf(const std::optional<MediaResult> &result)
{
    return result && *result ? (*result)->bytes : QByteArray("nothing");
}

bool isKind(const std::optional<MediaResult> &result, MediaError::Kind kind)
{
    return result && !*result && result->error().kind == kind;
}

} // namespace

void MediaManagerTest::init()
{
    m_folder = std::make_unique<QTemporaryDir>();
    QVERIFY(m_folder->isValid());
    m_web = std::make_unique<WebServer>();
    open();
}

void MediaManagerTest::cleanup()
{
    m_media.reset();
}

void MediaManagerTest::open()
{
    m_media.reset();
    MediaOptions options{.cacheFolder = m_folder->filePath(u"cache"_s)};
    options.times = {.quiet = 2s, .retry = 10ms, .firstPause = 50ms};
    options.listWait = 300ms;
    m_media = std::make_unique<MediaManager>(options);
    m_media->setProxy({.mode = ao::network::ProxyMode::Direct, .address = {}, .bypass = {}, .login = {}});
    m_media->useServer(url({}), {});
}

MediaKey MediaManagerTest::sprite(const QString &name) const
{
    return {.name = url(u"characters/phoenix/"_s + name), .otherSpellings = {}, .group = Group::Sprite};
}

std::optional<MediaResult> MediaManagerTest::wait(const QFuture<MediaResult> &future)
{
    if (!QTest::qWaitFor([&future] { return future.isFinished(); }) || future.isCanceled()) {
        return std::nullopt;
    }
    return future.result();
}

std::optional<MediaResult> MediaManagerTest::find(const MediaKey &key)
{
    return wait(m_media->get(key));
}

bool MediaManagerTest::write(const QString &path, const QByteArray &bytes) const
{
    QFile file(m_folder->filePath(path));
    return QDir().mkpath(QFileInfo(file).path()) && file.open(QIODevice::WriteOnly)
        && file.write(bytes) == bytes.size();
}

QList<QByteArray> MediaManagerTest::requests() const
{
    QList<QByteArray> requests = m_web->requests();
    requests.removeAll("/base/extensions.json");
    return requests;
}

void MediaManagerTest::itFindsAFileOnTheServer()
{
    m_web->on("/base/characters/phoenix/a.png", {.body = "picture", .header = {}});

    const auto result = find(sprite(u"a"_s));

    QCOMPARE(bytesOf(result), "picture");
    QCOMPARE((*result)->url, url(u"characters/phoenix/a.png"_s));
    QVERIFY(!(*result)->isOwn);
    QVERIFY(isKind(find(sprite(u"b"_s)), MediaError::Kind::Missing));
}

void MediaManagerTest::whatWasFoundIsNotAskedForAgain()
{
    m_web->on("/base/characters/phoenix/a.webp", {.body = "picture", .header = {}});
    QCOMPARE(bytesOf(find(sprite(u"a"_s))), "picture");
    const qsizetype before = requests().size();

    QCOMPARE(bytesOf(find(sprite(u"a"_s))), "picture");

    QCOMPARE(requests().size(), before);
}

void MediaManagerTest::itKeepsFilesBetweenSessions()
{
    m_web->on("/base/characters/phoenix/a.png", {.body = "picture", .header = {}});
    QCOMPARE(bytesOf(find(sprite(u"a"_s))), "picture");
    const qsizetype before = requests().size();

    open();

    QCOMPARE(bytesOf(find(sprite(u"a"_s))), "picture");
    QCOMPARE(requests().size(), before);
}

void MediaManagerTest::theServersFormatsAreUsedAsWritten()
{
    m_web->on("/base/extensions.json", {.body = R"({"emote_extensions": [".gif", ".png"]})", .header = {}});

    QVERIFY(isKind(find(sprite(u"a"_s)), MediaError::Kind::Missing));

    QCOMPARE(requests(), QList<QByteArray>({"/base/characters/phoenix/a.gif", "/base/characters/phoenix/a.png"}));
}

void MediaManagerTest::theFormatThatWorkedIsTriedFirst()
{
    m_web->on("/base/characters/phoenix/a.gif", {.body = "a", .header = {}});
    m_web->on("/base/characters/phoenix/b.gif", {.body = "b", .header = {}});
    QCOMPARE(bytesOf(find(sprite(u"a"_s))), "a");
    const qsizetype before = requests().size();

    QCOMPARE(bytesOf(find(sprite(u"b"_s))), "b");

    QCOMPARE(requests().size(), before + 1);
}

void MediaManagerTest::theFirstSpellingWins()
{
    m_web->on("/base/extensions.json", {.body = R"({"emote_extensions": [".png"]})", .header = {}});
    m_web->on("/base/characters/phoenix/plain.png", {.body = "plain", .header = {}});
    MediaKey key = sprite(u"(a)plain"_s);
    key.otherSpellings = {sprite(u"(a)/plain"_s).name, sprite(u"plain"_s).name, sprite(u"never"_s).name};

    QCOMPARE(bytesOf(find(key)), "plain");

    QCOMPARE(requests(),
             QList<QByteArray>({"/base/characters/phoenix/(a)plain.png", "/base/characters/phoenix/(a)/plain.png",
                                "/base/characters/phoenix/plain.png"}));
}

void MediaManagerTest::aFailureIsNotTakenForAMissingFile()
{
    m_web->on("/base/extensions.json", {.body = R"({"emote_extensions": [".png"]})", .header = {}});
    m_web->on("/base/characters/phoenix/(a)x.png", {.status = "403 Forbidden", .body = "no", .header = {}});
    m_web->on("/base/characters/phoenix/x.png", {.body = "another picture", .header = {}});
    MediaKey key = sprite(u"(a)x"_s);
    key.otherSpellings = {sprite(u"x"_s).name};

    const auto result = find(key);

    QVERIFY(isKind(result, MediaError::Kind::Failed));
    QVERIFY(!result->error().text.isEmpty());
}

void MediaManagerTest::theOrderOfThePlaces()
{
    m_web->on("/base/characters/phoenix/a.png", {.body = "web", .header = {}});
    QVERIFY(write(u"one/characters/Phoenix/a.png"_s, "first folder"));
    QVERIFY(write(u"pack.zip"_s, ao::archive::stubs::zip({{.name = "characters/phoenix/a.png", .bytes = "pack"}})));
    QVERIFY(write(u"extra/characters/phoenix/a.png"_s, "package"));
    const QString one = m_folder->filePath(u"one"_s);
    const QString pack = m_folder->filePath(u"pack.zip"_s);
    const QString extra = m_folder->filePath(u"extra"_s);

    m_media->setFolders({one, pack}, {extra});
    const auto result = find(sprite(u"a"_s));
    QCOMPARE(bytesOf(result), "first folder");
    QVERIFY((*result)->isOwn);
    m_media->setFolders({pack, one}, {extra});
    QCOMPARE(bytesOf(find(sprite(u"a"_s))), "pack");
    m_media->setFolders({}, {extra});
    QCOMPARE(bytesOf(find(sprite(u"a"_s))), "package");
    QVERIFY(requests().isEmpty());
    m_media->setFolders({}, {});
    QCOMPARE(bytesOf(find(sprite(u"a"_s))), "web");
}

void MediaManagerTest::aKeptCopyOfTheServerWinsOverAFolder()
{
    m_web->on("/base/characters/phoenix/a.png", {.body = "web", .header = {}});
    QCOMPARE(bytesOf(find(sprite(u"a"_s))), "web");
    QVERIFY(write(u"one/characters/phoenix/a.png"_s, "folder"));

    m_media->setFolders({m_folder->filePath(u"one"_s)}, {});

    QCOMPARE(bytesOf(find(sprite(u"a"_s))), "web");
}

void MediaManagerTest::theirFoldersAreSearchedInEveryFormat()
{
    m_web->on("/base/extensions.json", {.body = R"({"emote_extensions": [".webp"]})", .header = {}});
    QVERIFY(write(u"one/characters/phoenix/a.gif"_s, "folder"));
    m_media->setFolders({m_folder->filePath(u"one"_s)}, {});

    QCOMPARE(bytesOf(find(sprite(u"a"_s))), "folder");
}

void MediaManagerTest::aSourceCanBeSwitchedOff()
{
    m_web->on("/base/characters/phoenix/a.png", {.body = "web", .header = {}});
    QVERIFY(write(u"one/characters/phoenix/a.png"_s, "folder"));
    QVERIFY(write(u"extra/characters/phoenix/a.png"_s, "package"));
    m_media->setFolders({m_folder->filePath(u"one"_s)}, {m_folder->filePath(u"extra"_s)});

    m_media->setSources(Source::Packages | Source::Web);
    QCOMPARE(bytesOf(find(sprite(u"a"_s))), "package");
    m_media->setSources(Source::Folders);
    QCOMPARE(bytesOf(find(sprite(u"a"_s))), "folder");
    QVERIFY(isKind(find(sprite(u"b"_s)), MediaError::Kind::Missing));
    QVERIFY(requests().isEmpty());
    m_media->setSources(Source::Web);
    QCOMPARE(bytesOf(find(sprite(u"a"_s))), "web");
}

void MediaManagerTest::aFolderIsListed()
{
    const QByteArray page
        = "<a href=\"../\">Up</a><a href=\"?C=M;O=A\">Date</a> <A class=x HREF='b%20%231.png'>b</A>"
          "<a href=\"/base/evidence/a&amp;c.png\">a</a><a href=\"inner/\">i</a><a href=\"inner/x.png\">x</a>"
          "<a href=\"http://elsewhere/base/evidence/d.png\">d</a><a href=\"b%20%231.png\">again</a>";
    m_web->on("/base/evidence/", {.body = page, .header = {}});
    QVERIFY(write(u"one/evidence/own.png"_s, "own"));
    m_media->setFolders({m_folder->filePath(u"one"_s), m_folder->filePath(u"gone.zip"_s)}, {});
    // The way to the server is known after the first answer.
    QVERIFY(isKind(find(sprite(u"a"_s)), MediaError::Kind::Missing));

    const auto list = [this](const QString &folder) {
        const QFuture<FolderList> found = m_media->list(url(folder));
        return QTest::qWaitFor([&found] { return found.isFinished(); }) ? found.result() : FolderList();
    };
    const FolderList found = list(u"evidence"_s);
    QCOMPARE(found.ofServer, QStringList({u"b #1.png"_s, u"a&c.png"_s}));
    QCOMPARE(found.own, QStringList(u"own.png"_s));
    for (const QString &folder : {u"gone"_s, u"../evidence"_s, QString()}) {
        QVERIFY2(list(folder).ofServer.isEmpty() && list(folder).own.isEmpty(), qPrintable(folder));
    }
    m_media->setSources(Source::Folders);
    QVERIFY(list(u"evidence"_s).ofServer.isEmpty());
}

void MediaManagerTest::withoutTheWebKeptFilesStayUsable()
{
    m_web->on("/base/characters/phoenix/a.png", {.body = "web", .header = {}});
    QCOMPARE(bytesOf(find(sprite(u"a"_s))), "web");

    m_media->setSources(Source::Folders);

    QCOMPARE(bytesOf(find(sprite(u"a"_s))), "web");
}

void MediaManagerTest::mirrorsComeAfterTheServer()
{
    WebServer mirror;
    mirror.on("/copy/characters/phoenix/a.png", {.body = "mirror", .header = {}});
    mirror.on("/copy/characters/phoenix/b.png", {.body = "mirror", .header = {}});
    m_web->on("/base/characters/phoenix/a.png", {.body = "server", .header = {}});
    m_media->useServer(url({}), {mirror.url(u"/copy/"_s)});

    QCOMPARE(bytesOf(find(sprite(u"a"_s))), "server");
    const auto result = find(sprite(u"b"_s));
    QCOMPARE(bytesOf(result), "mirror");
    QCOMPARE((*result)->url, mirror.url(u"/copy/characters/phoenix/b.png"_s));

    const qsizetype before = mirror.requests().size();
    QCOMPARE(bytesOf(find(sprite(u"b"_s))), "mirror");
    QCOMPARE(mirror.requests().size(), before);
}

void MediaManagerTest::aRejectedFileIsPassedOver()
{
    m_web->on("/base/characters/phoenix/a.webp", {.body = "no picture", .header = {}});
    m_web->on("/base/characters/phoenix/a.png", {.body = "web", .header = {}});
    QVERIFY(write(u"one/characters/phoenix/a.webp"_s, "no picture either"));
    m_media->setFolders({m_folder->filePath(u"one"_s)}, {});

    const auto own = find(sprite(u"a"_s));
    QCOMPARE(bytesOf(own), "no picture either");
    m_media->reject(**own);
    const auto first = find(sprite(u"a"_s));
    QCOMPARE(bytesOf(first), "no picture");
    m_media->reject(**first);

    QCOMPARE(bytesOf(find(sprite(u"a"_s))), "web");
}

void MediaManagerTest::asksForTheSameAreAnsweredTogether()
{
    m_web->on("/base/characters/phoenix/a.webp", {.body = "picture", .header = {}});

    const QFuture<MediaResult> first = m_media->get(sprite(u"a"_s));
    const QFuture<MediaResult> second = m_media->get(sprite(u"a"_s));

    QCOMPARE(bytesOf(wait(first)), "picture");
    QCOMPARE(bytesOf(wait(second)), "picture");
    QCOMPARE(requests().size(), 1);
}

void MediaManagerTest::whatIsNeededNowGoesFirst()
{
    constexpr int count = 40;
    QList<QFuture<MediaResult>> futures;
    const auto exact = [this](const QString &name) { return MediaKey{.name = url(name), .otherSpellings = {}}; };
    for (int i = 0; i < count; ++i) {
        futures.append(m_media->get(exact(u"later%1"_s.arg(i))));
    }
    futures.append(m_media->get(exact(u"now"_s), Urgency::Now));
    // Asked for again, it moves up as well.
    futures.append(m_media->get(exact(u"later%1"_s.arg(count - 1)), Urgency::Now));

    for (const auto &future : std::as_const(futures)) {
        QVERIFY(isKind(wait(future), MediaError::Kind::Missing));
    }

    // Those that already ran go before.
    constexpr qsizetype running = 16;
    QVERIFY(requests().indexOf("/base/now") <= 2 * running);
    QVERIFY(requests().indexOf("/base/later39") <= 2 * running);
    QCOMPARE(requests().size(), count + 1);
}

void MediaManagerTest::aCancelledSearchStops()
{
    m_web->on("/base/extensions.json", {.body = "", .header = {}, .stallAfter = 0});
    QFuture<MediaResult> future = m_media->get(sprite(u"a"_s));

    future.cancel();
    QVERIFY(isKind(find(sprite(u"b"_s)), MediaError::Kind::Missing));

    QVERIFY(std::ranges::none_of(requests(), [](const QByteArray &path) { return path.contains("/a."); }));
}

void MediaManagerTest::aSongFromElsewhere()
{
    WebServer other;
    other.on("/songs/trial.opus", {.body = "song", .header = {}});

    const auto song = find({.name = other.url(u"/songs/trial.opus"_s), .otherSpellings = {}, .isStream = true});

    QVERIFY(song && *song && (*song)->stream);
    QTRY_COMPARE((*song)->stream->bytes(), "song");
}

void MediaManagerTest::nothingElseFromElsewhere()
{
    WebServer other;
    other.on("/misc/typed.png", {.body = "picture", .header = {}});
    QVERIFY(write(u"misc/a.opus"_s, "song"));
    const QUrl file = QUrl::fromLocalFile(m_folder->filePath(u"misc/a.opus"_s));

    QVERIFY(isKind(find({.name = other.url(u"/misc/typed.png"_s), .otherSpellings = {}}), MediaError::Kind::Missing));
    QVERIFY(isKind(find({.name = file, .otherSpellings = {}}), MediaError::Kind::Missing));
    QVERIFY(isKind(find({.name = file, .otherSpellings = {}, .isStream = true}), MediaError::Kind::Missing));
    QCOMPARE(other.requests().size(), 0);
}

void MediaManagerTest::aSongIsHandedOutWhileItArrives()
{
    m_web->on("/base/a.opus", {.body = QByteArray(1000, 'a'), .header = {}, .stallAfter = 400});
    const MediaKey song{.name = url(u"a.opus"_s), .otherSpellings = {}, .isStream = true};

    const auto first = find(song);
    QVERIFY(first && *first && (*first)->stream);
    QTRY_COMPARE((*first)->stream->bytes().size(), 400);
    // Another one who wants it gets the same download.
    const auto second = find(song);
    QVERIFY(second && *second);
    QCOMPARE((*second)->stream, (*first)->stream);
    QCOMPARE(requests().size(), 1);
}

void MediaManagerTest::aStreamedSongIsKept()
{
    const QByteArray bytes(100'000, 'a');
    m_web->on("/base/a.opus", {.body = bytes, .header = {}});
    const MediaKey song{.name = url(u"a.opus"_s), .otherSpellings = {}, .isStream = true};
    {
        const auto first = find(song);
        QVERIFY(first && *first);
        QTRY_COMPARE((*first)->stream->available() > bytes.size(), true);
    }
    m_media.reset();
    open();

    const auto again = find(song);
    QVERIFY(again && *again && (*again)->stream);
    QCOMPARE((*again)->stream->bytes(), bytes);
    QCOMPARE(requests().size(), 1);
}

void MediaManagerTest::aSongAnywhereKeepsItsQuery()
{
    m_web->on("/files/a%20b.opus?ex=1&hm=2%2F3", {.body = "song", .header = {}});
    const QUrl address = m_web->url(u"/files/"_s).resolved(QUrl(u"a%20b.opus?ex=1&hm=2%2F3"_s));

    // It is kept, and another query is another file.
    for (int i = 0; i < 2; ++i) {
        {
            const auto song = find({.name = address, .otherSpellings = {}, .isStream = true});
            QVERIFY(song && *song && (*song)->stream);
            QTRY_COMPARE((*song)->stream->available() > 4, true);
            QCOMPARE((*song)->stream->bytes(), "song");
        }
        m_media.reset();
        open();
    }
    QCOMPARE(requests(), QList<QByteArray>{"/files/a%20b.opus?ex=1&hm=2%2F3"});
    QUrl other = address;
    other.setQuery(u"ex=2"_s);
    QVERIFY(isKind(find({.name = other, .otherSpellings = {}, .isStream = true}), MediaError::Kind::Missing));
}

void MediaManagerTest::aServerThatIsNotThereDoesNotHoldUpFolders()
{
    m_web->on("/base/extensions.json", {.body = "", .header = {}, .stallAfter = 0});
    QVERIFY(write(u"one/characters/phoenix/a.png"_s, "folder"));
    m_media->setFolders({m_folder->filePath(u"one"_s)}, {});

    QCOMPARE(bytesOf(find(sprite(u"a"_s))), "folder");
}

void MediaManagerTest::aProxyThatCannotBeUsed()
{
    m_media->setProxy(
        {.mode = ao::network::ProxyMode::Manual, .address = u"no address:x"_s, .bypass = {}, .login = {}});

    // Addresses on this computer never go through a proxy.
    const auto result = find({.name = QUrl(u"http://media.invalid/a.txt"_s), .otherSpellings = {}, .isStream = true});

    QVERIFY(isKind(result, MediaError::Kind::Failed));
    QCOMPARE(result->error().text, ao::network::manualProxy(u"no address:x"_s, {}).error());
}

// Each answer is there at once and starts the next question.
void MediaManagerTest::manyFailuresAtOnce()
{
    constexpr int files = 5'000;
    m_media->setProxy(
        {.mode = ao::network::ProxyMode::Manual, .address = u"no address:x"_s, .bypass = {}, .login = {}});
    QList<QFuture<MediaResult>> results;
    for (int i = 0; i < files; ++i) {
        results.append(
            m_media->get({.name = QUrl(u"http://media.invalid/%1"_s.arg(i)), .otherSpellings = {}, .isStream = true}));
    }
    for (const auto &result : std::as_const(results)) {
        QVERIFY(isKind(wait(result), MediaError::Kind::Failed));
    }
}

void MediaManagerTest::manySpellings()
{
    constexpr int spellings = 1'000;
    m_media->setSources(Source::Folders);
    m_media->setFolders({m_folder->path()}, {});
    QVERIFY(write(u"last/a"_s, "found"));
    MediaKey key{.name = url(u"first/a"_s), .otherSpellings = {}};
    for (int i = 0; i < spellings; ++i) {
        key.otherSpellings.append(url(u"%1/a"_s.arg(i)));
    }
    key.otherSpellings.append(url(u"last/a"_s));

    // Unlike wait(), this does not sleep between the steps.
    QFutureWatcher<MediaResult> watcher;
    QSignalSpy finished(&watcher, &QFutureWatcherBase::finished);
    watcher.setFuture(m_media->get(key));
    QVERIFY(finished.wait());
    QCOMPARE(bytesOf(watcher.result()), "found");
}

void MediaManagerTest::foldersCanChangeDuringASearch()
{
    constexpr int often = 100;
    m_media->setSources(Source::Folders);
    QVERIFY(write(u"old/characters/phoenix/a.png"_s, "found"));
    QVERIFY(write(u"new/characters/phoenix/a.png"_s, "found"));
    const QString empty = m_folder->filePath(u"empty"_s);
    for (int i = 0; i < often; ++i) {
        m_media->setFolders({empty, m_folder->filePath(u"old"_s)}, {});
        const auto result = m_media->get(sprite(u"a"_s));
        QCoreApplication::processEvents();

        m_media->setFolders({m_folder->filePath(u"new"_s)}, {});

        QCOMPARE(bytesOf(wait(result)), "found");
    }
}

void MediaManagerTest::itCanGoDuringASearch()
{
    constexpr int often = 100;
    for (int i = 0; i < often; ++i) {
        open();
        m_media->setSources(Source::Folders);
        m_media->setFolders({m_folder->filePath(u"one"_s), m_folder->filePath(u"two"_s)}, {});
        const auto result = m_media->get(sprite(u"a"_s));
        QCoreApplication::processEvents();

        m_media.reset();

        QVERIFY(result.isFinished());
    }
}

void MediaManagerTest::deletingItCancelsItsFutures()
{
    m_web->on("/base/a.txt", {.body = "slow", .header = {}, .stallAfter = 1});
    const QFuture<MediaResult> running = m_media->get({.name = url(u"a.txt"_s), .otherSpellings = {}});
    QTRY_COMPARE(requests().size(), 1);
    const QFuture<MediaResult> waiting = m_media->get({.name = url(u"b.txt"_s), .otherSpellings = {}});

    m_media.reset();

    QTRY_VERIFY(running.isFinished() && waiting.isFinished());
    QVERIFY(running.isCanceled() && waiting.isCanceled());
}

void MediaManagerTest::itWorksFromAnotherThread()
{
    m_web->on("/base/characters/phoenix/a.png", {.body = "picture", .header = {}});
    m_media.reset();
    QThread thread;
    auto *media = new MediaManager({.cacheFolder = m_folder->filePath(u"other"_s)});
    media->moveToThread(&thread);
    connect(&thread, &QThread::finished, media, &QObject::deleteLater);
    connect(&thread, &QThread::started, media, [media, address = url({})] { media->useServer(address, {}); });
    thread.start();

    QCOMPARE(bytesOf(wait(media->get(sprite(u"a"_s)))), "picture");

    const QFuture<MediaResult> last = media->get(sprite(u"b"_s));
    thread.quit();
    QVERIFY(thread.wait());
    QTRY_VERIFY(last.isFinished());
}

QTEST_GUILESS_MAIN(MediaManagerTest)
#include "tst_mediamanager.moc"
