// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "../update/webserver.h"
#include "media/webmount.h"

#include <QNetworkAccessManager>
#include <QNetworkProxy>
#include <QTest>

#include <chrono>
#include <memory>
#include <optional>

using namespace Qt::StringLiterals;
using namespace std::chrono_literals;
using namespace ao::media;
using ao::update::stubs::WebServer;

namespace {

// Even what is there can no longer be read.
bool isAborted(GrowingFile &file)
{
    char first = 0;
    return file.read(0, &first, 1, false) < 0;
}

} // namespace

class WebMountTest : public QObject
{
    Q_OBJECT

private Q_SLOTS:
    void init();

    void itReadsFiles();
    void namesKeepTheirLetters();
    void aMissingFileIsNotAskedForAgainAtOnce();
    void anEmptyFileIsAbsent();
    void aRefusalFailsWithoutAnotherTry();
    void aFailureIsTriedOnceMore();
    void aServerThatFailsIsLeftAlone();
    void aQuietServerFails();
    void aFileThatIsTooLarge();
    void itStaysBelowItsAddress();
    void cancellingEndsTheDownload();
    void deletingItCancelsItsFutures();
    void aStreamAnswersBeforeItIsComplete();
    void aStreamGoesOnAfterABreak_data();
    void aStreamGoesOnAfterABreak();
    void aStreamThatStaysBrokenIsAborted();
    void aStreamNobodyHoldsEnds();
    void deletingItAbortsItsStreams();

private:
    std::optional<StreamResult> open(const QString &path);
    std::optional<ReadResult> read(const QString &path);
    static std::optional<ReadResult> wait(const QFuture<ReadResult> &future);

    std::unique_ptr<WebServer> m_server;
    QNetworkAccessManager m_network;
    std::unique_ptr<WebMount> m_mount;
};

namespace {

constexpr WebMountTimes shortTimes{.missing = 1s, .quiet = 1s, .retry = 10ms, .firstPause = 1s};

bool isAbsent(const std::optional<ReadResult> &result)
{
    return result && !*result && result->error().kind == ReadError::Kind::Absent;
}

bool hasFailed(const std::optional<ReadResult> &result)
{
    return result && !*result && result->error().kind == ReadError::Kind::Failed && !result->error().text.isEmpty();
}

} // namespace

void WebMountTest::init()
{
    m_network.setProxy(QNetworkProxy::NoProxy);
    m_mount.reset();
    m_server = std::make_unique<WebServer>();
    m_mount = std::make_unique<WebMount>(m_server->url(u"/base/"_s), m_network, shortTimes);
}

std::optional<ReadResult> WebMountTest::wait(const QFuture<ReadResult> &future)
{
    if (!QTest::qWaitFor([&future] { return future.isFinished(); }) || future.isCanceled()) {
        return std::nullopt;
    }
    return future.result();
}

std::optional<ReadResult> WebMountTest::read(const QString &path)
{
    return wait(m_mount->get(path));
}

void WebMountTest::itReadsFiles()
{
    m_server->on("/base/characters/phoenix/char.ini", {.body = "the character", .header = {}});

    QCOMPARE(m_mount->has(u"characters/phoenix/char.ini"_s), Answer::Unknown);
    QCOMPARE(read(u"characters/phoenix/char.ini"_s), ReadResult("the character"));
}

void WebMountTest::namesKeepTheirLetters()
{
    (void)read(u"a b/(a)100% sure? #1 é.png"_s);

    QCOMPARE(m_server->requests(), {"/base/a%20b/(a)100%25%20sure%3F%20%231%20%C3%A9.png"});
}

void WebMountTest::aMissingFileIsNotAskedForAgainAtOnce()
{
    QVERIFY(isAbsent(read(u"a.png"_s)));
    QCOMPARE(m_mount->has(u"a.png"_s), Answer::No);
    QVERIFY(isAbsent(read(u"a.png"_s)));
    QCOMPARE(m_server->requests().size(), 1);

    m_server->on("/base/a.png", {.body = "added", .header = {}});
    QTRY_COMPARE(m_mount->has(u"a.png"_s), Answer::Unknown);

    QCOMPARE(read(u"a.png"_s), ReadResult("added"));
}

void WebMountTest::anEmptyFileIsAbsent()
{
    m_server->on("/base/a.png", {.body = "", .header = {}});

    QVERIFY(isAbsent(read(u"a.png"_s)));
}

void WebMountTest::aRefusalFailsWithoutAnotherTry()
{
    m_server->on("/base/a.png", {.status = "403 Forbidden", .body = "no", .header = {}});

    QVERIFY(hasFailed(read(u"a.png"_s)));
    QCOMPARE(m_server->requests().size(), 1);
    // The server is well, so other files are still asked for.
    QVERIFY(isAbsent(read(u"b.png"_s)));
}

void WebMountTest::aFailureIsTriedOnceMore()
{
    m_server->on("/base/a.png", {.body = "now", .header = {}, .failures = 1});

    QCOMPARE(read(u"a.png"_s), ReadResult("now"));
    QCOMPARE(m_server->requests().size(), 2);
}

void WebMountTest::aServerThatFailsIsLeftAlone()
{
    m_server->on("/base/a.png", {.status = "502 Bad Gateway", .body = "", .header = {}});
    QVERIFY(hasFailed(read(u"a.png"_s)));
    const qsizetype before = m_server->requests().size();
    QCOMPARE(before, 2);

    QVERIFY(hasFailed(read(u"b.png"_s)));
    QCOMPARE(m_server->requests().size(), before);

    QTest::qWait(shortTimes.firstPause + 50ms);
    QVERIFY(isAbsent(read(u"b.png"_s)));
}

void WebMountTest::aQuietServerFails()
{
    m_server->on("/base/a.png", {.body = "only the start", .header = {}, .stallAfter = 4});

    QVERIFY(hasFailed(read(u"a.png"_s)));
}

void WebMountTest::aFileThatIsTooLarge()
{
    m_server->on("/base/a.png",
                 {.body = QByteArray(100, 'x'), .header = {}, .announced = largestFile + 1, .stallAfter = 100});

    const auto result = read(u"a.png"_s);

    QVERIFY(hasFailed(result));
    QCOMPARE(result->error().text, u"The file is too large.");
    QCOMPARE(m_server->requests().size(), 1);
}

void WebMountTest::itStaysBelowItsAddress()
{
    QVERIFY(isAbsent(read(u"../secret"_s)));
    QVERIFY(isAbsent(read(u""_s)));
    QVERIFY(m_server->requests().isEmpty());
}

void WebMountTest::cancellingEndsTheDownload()
{
    m_server->on("/base/a.png", {.body = "only the start", .header = {}, .stallAfter = 4});
    QFuture<ReadResult> future = m_mount->get(u"a.png"_s);
    QTRY_COMPARE(m_server->requests().size(), 1);

    future.cancel();

    QTRY_VERIFY(future.isFinished());
    // Neither a failure of the server nor tried again.
    QVERIFY(isAbsent(read(u"b.png"_s)));
    QCOMPARE(m_server->requests().size(), 2);
}

void WebMountTest::deletingItCancelsItsFutures()
{
    m_server->on("/base/a.png", {.body = "only the start", .header = {}, .stallAfter = 4});
    const QFuture<ReadResult> future = m_mount->get(u"a.png"_s);
    QTRY_COMPARE(m_server->requests().size(), 1);

    m_mount.reset();

    QVERIFY(future.isFinished());
    QVERIFY(future.isCanceled());
}

std::optional<StreamResult> WebMountTest::open(const QString &path)
{
    const QFuture<StreamResult> future = m_mount->stream(path);
    if (!QTest::qWaitFor([&future] { return future.isFinished(); }) || future.isCanceled()) {
        return std::nullopt;
    }
    return future.result();
}

void WebMountTest::aStreamAnswersBeforeItIsComplete()
{
    m_server->on("/base/a.opus", {.body = QByteArray(1000, 'a'), .header = {}, .stallAfter = 400});

    const auto stream = open(u"a.opus"_s);
    QVERIFY(stream && *stream);
    QCOMPARE((*stream)->file->size(), 1000);
    QTRY_COMPARE((*stream)->file->bytes().size(), 400);
    QVERIFY(!(*stream)->whole.isFinished());

    const auto missing = open(u"b.opus"_s);
    QVERIFY(missing && !*missing && missing->error().kind == ReadError::Kind::Absent);
    QCOMPARE(m_mount->has(u"b.opus"_s), Answer::No);
}

void WebMountTest::aStreamGoesOnAfterABreak_data()
{
    QTest::addColumn<bool>("hasRanges");
    QTest::newRow("in the middle") << true;
    QTest::newRow("from the beginning") << false;
}

void WebMountTest::aStreamGoesOnAfterABreak()
{
    QFETCH(const bool, hasRanges);
    QByteArray song;
    for (int i = 0; i < 50'000; ++i) {
        song += QByteArray::number(i);
    }
    m_server->on("/base/a.opus", {.body = song, .header = {}, .breakAfter = 100'000, .hasRanges = hasRanges});

    const auto stream = open(u"a.opus"_s);
    QVERIFY(stream && *stream);
    QCOMPARE(wait((*stream)->whole), ReadResult(song));
    QCOMPARE((*stream)->file->bytes(), song);
    QCOMPARE(m_server->requests().size(), 2);
}

void WebMountTest::aStreamThatStaysBrokenIsAborted()
{
    m_server->on("/base/a.opus", {.body = QByteArray(1000, 'a'), .header = {}, .stallAfter = 400});

    const auto stream = open(u"a.opus"_s);
    QVERIFY(stream && *stream);
    m_server->on("/base/a.opus", {.status = "502 Bad Gateway", .body = "", .header = {}});
    QVERIFY(hasFailed(wait((*stream)->whole)));
    QVERIFY(isAborted(*(*stream)->file));
}

void WebMountTest::aStreamNobodyHoldsEnds()
{
    m_server->on("/base/a.opus", {.body = QByteArray(1000, 'a'), .header = {}, .stallAfter = 400});

    QFuture<ReadResult> whole;
    {
        const auto stream = open(u"a.opus"_s);
        QVERIFY(stream && *stream);
        whole = (*stream)->whole;
    }
    QTRY_VERIFY(whole.isFinished());
    QCOMPARE(m_server->requests().size(), 1);
}

void WebMountTest::deletingItAbortsItsStreams()
{
    m_server->on("/base/a.opus", {.body = QByteArray(1000, 'a'), .header = {}, .stallAfter = 400});

    const auto stream = open(u"a.opus"_s);
    QVERIFY(stream && *stream);
    m_mount.reset();
    QVERIFY(isAborted(*(*stream)->file));
}

QTEST_GUILESS_MAIN(WebMountTest)
#include "tst_webmount.moc"
