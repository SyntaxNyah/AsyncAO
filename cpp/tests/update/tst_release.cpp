#include "update/release.h"

#include <QJsonArray>
#include <QJsonDocument>
#include <QJsonObject>
#include <QRandomGenerator>
#include <QTest>

using namespace Qt::StringLiterals;
using ao::update::assetNameFor;
using ao::update::chooseRelease;
using ao::update::NoteBlock;
using ao::update::parseNotes;
using ao::update::parseReleases;
using ao::update::parseSums;
using ao::update::parseVersion;
using ao::update::Release;

namespace {

constexpr QStringView windowsAsset = u"AsyncAO-Qt-windows-x86_64.zip";

QJsonObject asset(const QString &name)
{
    return {{u"name"_s, name}, {u"browser_download_url"_s, QString(u"https://example.org/"_s + name)}};
}

// A release as GitHub writes it. With no assets named it has ours and the sums.
QJsonObject release(const QString &tag, const QStringList &assets = {windowsAsset.toString(), u"SHA256SUMS.txt"_s},
                    bool isPrerelease = false)
{
    QJsonArray list;
    for (const QString &name : assets) {
        list.append(asset(name));
    }
    return {{u"tag_name"_s, tag},
            {u"body"_s, QString(u"notes of "_s + tag)},
            {u"html_url"_s, QString(u"https://example.org/release/"_s + tag)},
            {u"prerelease"_s, isPrerelease || tag.contains(u'-')},
            {u"assets"_s, list}};
}

QByteArray feed(const QList<QJsonObject> &releases)
{
    QJsonArray array;
    for (const QJsonObject &object : releases) {
        array.append(object);
    }
    return QJsonDocument(array).toJson();
}

QList<Release> parsed(const QList<QJsonObject> &releases)
{
    return parseReleases(feed(releases)).value();
}

QByteArray damaged(QByteArray bytes, QRandomGenerator &random)
{
    constexpr int mostChanges = 6;
    const int changes = random.bounded(1, mostChanges);
    for (int change = 0; change < changes && !bytes.isEmpty(); ++change) {
        const auto position = random.bounded(bytes.size());
        switch (random.bounded(3)) {
        case 0:
            bytes[position] = static_cast<char>(random.bounded(256));
            break;
        case 1:
            bytes.remove(position, random.bounded(1, 40));
            break;
        default:
            bytes.insert(position, bytes.mid(random.bounded(bytes.size()), 40));
            break;
        }
    }
    return bytes;
}

} // namespace

class ReleaseTest : public QObject
{
    Q_OBJECT

private Q_SLOTS:
    void versionsAreOrdered_data();
    void versionsAreOrdered();
    void buildMetadataDoesNotOrder();
    void whatIsNoVersion_data();
    void whatIsNoVersion();
    void theReleaseToMoveTo_data();
    void theReleaseToMoveTo();
    void theGoClientIsNeverOffered();
    void draftsAndMalformedTagsAreLeftOut();
    void anOfferSaysWhatToDownload();
    void eachSystemHasItsOwnAsset();
    void sums_data();
    void sums();
    void whatIsNoList_data();
    void whatIsNoList();
    void notesKeepHeadingsAndItems();
    void notesAreCapped();
    void damagedInputDoesNoHarm();
};

void ReleaseTest::versionsAreOrdered_data()
{
    QTest::addColumn<QString>("lower");
    QTest::addColumn<QString>("higher");
    const auto row = [](const QString &lower, const QString &higher) {
        QTest::newRow(qPrintable(lower + u" < "_s + higher)) << lower << higher;
    };
    row(u"1.0.0"_s, u"2.0.0"_s);
    row(u"2.0.0"_s, u"2.1.0"_s);
    row(u"2.1.0"_s, u"2.1.1"_s);
    row(u"2.9.0"_s, u"2.10.0"_s);
    row(u"v1.0.0-alpha"_s, u"1.0.0-alpha.1"_s);
    row(u"1.0.0-alpha.1"_s, u"1.0.0-alpha.beta"_s);
    row(u"1.0.0-alpha.beta"_s, u"1.0.0-beta"_s);
    row(u"1.0.0-beta.2"_s, u"1.0.0-beta.11"_s);
    row(u"1.0.0-rc.2"_s, u"1.0.0-rc.10"_s);
    row(u"1.0.0-rc.1"_s, u"1.0.0"_s);
    row(u"1.0.0-99999999999999999999"_s, u"1.0.0-100000000000000000000"_s);
}

void ReleaseTest::versionsAreOrdered()
{
    QFETCH(const QString, lower);
    QFETCH(const QString, higher);
    const auto a = parseVersion(lower);
    const auto b = parseVersion(higher);
    QVERIFY(a && b);

    QVERIFY(*a < *b);
    QVERIFY(*b > *a);
    QVERIFY((*a <=> *a) == 0);
}

void ReleaseTest::buildMetadataDoesNotOrder()
{
    QVERIFY((*parseVersion(u"V1.2.3+one") <=> *parseVersion(u"1.2.3+two.3")) == 0);
}

void ReleaseTest::whatIsNoVersion_data()
{
    QTest::addColumn<QString>("text");
    for (const char *text : {"", "v", "2", "2.1", "2.1.0.4", "2.x.0", "-1.0.0", "+1.0.0", " 1.0.0", "1.0.0 ", "1.0.0-",
                             "1.0.0-rc..1", "1.0.0-rc 1", "1.0.0+", "1..0", "nightly", "99999999999999999999.0.0"}) {
        QTest::newRow(text) << QString::fromLatin1(text);
    }
    QTest::newRow("long") << u"1.0.0-"_s + QString(200, u'a');
}

void ReleaseTest::whatIsNoVersion()
{
    QFETCH(const QString, text);
    QVERIFY(!parseVersion(text));
}

void ReleaseTest::theReleaseToMoveTo_data()
{
    QTest::addColumn<QString>("current");
    // In the order of the feed, newest first.
    QTest::addColumn<QStringList>("tags");
    QTest::addColumn<bool>("prereleases");
    QTest::addColumn<QString>("chosen");

    const auto row
        = [](const char *name, const char *current, const QStringList &tags, bool prereleases, const char *chosen) {
              QTest::newRow(name) << QString::fromLatin1(current) << tags << prereleases << QString::fromLatin1(chosen);
          };
    row("stable moves up", "2.0.0", {u"v2.1.0"_s, u"v2.0.0"_s}, false, "2.1.0");
    row("stable stays", "2.1.0", {u"v2.1.0"_s, u"v2.0.0"_s}, false, "");
    row("stable never moves down", "2.2.0", {u"v2.1.0"_s}, false, "");
    row("stable ignores pre-releases", "2.0.0", {u"v2.1.0-rc.1"_s, u"v2.0.0"_s}, false, "");
    row("stable with pre-releases on", "2.0.0", {u"v2.1.0-rc.1"_s, u"v2.0.0"_s}, true, "2.1.0-rc.1");
    row("the highest, not the newest", "2.0.0", {u"v2.0.1"_s, u"v2.1.0"_s}, false, "2.1.0");
    row("stable above with pre-releases on", "2.0.0", {u"v2.0.3"_s, u"v2.1.0-rc.1"_s}, true, "2.1.0-rc.1");
    row("rc to its release", "2.1.0-rc.2", {u"v2.2.0-rc.1"_s, u"v2.1.0"_s}, true, "2.1.0");
    row("rc to the highest stable above", "2.1.0-rc.2", {u"v2.1.1"_s, u"v2.1.0"_s}, false, "2.1.1");
    row("rc.2 to rc.10", "2.1.0-rc.2", {u"v2.1.0-rc.10"_s, u"v2.1.0-rc.2"_s}, true, "2.1.0-rc.10");
    row("rc back to stable", "2.1.0-rc.2", {u"v2.0.0"_s}, false, "2.0.0");
    row("newest rc stays", "2.1.0-rc.2", {u"v2.1.0-rc.2"_s, u"v2.0.0"_s}, true, "");
    row("rc with nothing", "2.1.0-rc.2", {u"v3.0.0-rc.1"_s}, false, "");
    row("malformed is never newer", "2.0.0", {u"v9"_s, u"nightly"_s}, true, "");
    row("nothing published", "2.0.0", {}, true, "");
}

void ReleaseTest::theReleaseToMoveTo()
{
    QFETCH(const QString, current);
    QFETCH(const QStringList, tags);
    QFETCH(const bool, prereleases);
    QFETCH(const QString, chosen);
    QList<QJsonObject> releases;
    for (const QString &tag : tags) {
        releases.append(release(tag));
    }

    const auto offer = chooseRelease(parsed(releases), *parseVersion(current), prereleases, windowsAsset.toString());

    QCOMPARE(offer ? offer->version : QString(), chosen);
}

void ReleaseTest::theGoClientIsNeverOffered()
{
    const QStringList goAssets{u"AsyncAO-windows-x86_64-bundle.zip"_s, u"AsyncAO-linux-x86_64.AppImage"_s,
                               u"AsyncAO-macos-bundle-arm64.tar.gz"_s, u"asyncao-qt-windows-x86_64.zip"_s,
                               u"AsyncAO-Qt-windows-x86_64.zip.sig"_s, u"SHA256SUMS.txt"_s};
    const auto releases = parsed({release(u"v9.0.0"_s, goAssets), release(u"v2.0.0"_s)});

    for (const char16_t *system : {u"winnt", u"linux", u"darwin"}) {
        const QString processor = QStringView(system) == u"darwin" ? u"arm64"_s : u"x86_64"_s;
        const QString name = assetNameFor(QStringView(system), processor);
        QVERIFY(!name.isEmpty());
        const auto offer = chooseRelease(releases, *parseVersion(u"1.0.0"), true, name);
        // Only the release that has the port's own asset counts.
        QVERIFY(!offer || offer->version == u"2.0.0");
    }
}

void ReleaseTest::draftsAndMalformedTagsAreLeftOut()
{
    QJsonObject draft = release(u"v3.0.0"_s);
    draft.insert(u"draft"_s, true);

    const auto releases = parsed({draft, release(u"latest"_s), release(u"v2.0.0"_s)});

    QCOMPARE(releases.size(), 1);
    QCOMPARE(releases.constFirst().tag, u"v2.0.0");
}

void ReleaseTest::anOfferSaysWhatToDownload()
{
    const auto offer
        = chooseRelease(parsed({release(u"v2.0.0"_s)}), *parseVersion(u"1.0.0"), false, windowsAsset.toString());

    QVERIFY(offer);
    QCOMPARE(offer->notes, u"notes of v2.0.0");
    QCOMPARE(offer->page, QUrl(u"https://example.org/release/v2.0.0"_s));
    QCOMPARE(offer->assetName, windowsAsset.toString());
    QCOMPARE(offer->asset, QUrl(u"https://example.org/AsyncAO-Qt-windows-x86_64.zip"_s));
    QCOMPARE(offer->sums, QUrl(u"https://example.org/SHA256SUMS.txt"_s));
    QVERIFY(!offer->isPrerelease);
    // Without sums it is still offered, and not installed.
    const auto unchecked = chooseRelease(parsed({release(u"v2.0.0"_s, {windowsAsset.toString()})}),
                                         *parseVersion(u"1.0.0"), false, windowsAsset.toString());
    QVERIFY(unchecked && unchecked->sums.isEmpty());
}

void ReleaseTest::eachSystemHasItsOwnAsset()
{
    QCOMPARE(assetNameFor(u"winnt", u"x86_64"), windowsAsset.toString());
    QCOMPARE(assetNameFor(u"darwin", u"arm64"), u"AsyncAO-Qt-macos-arm64.zip");
    QCOMPARE(assetNameFor(u"linux", u"x86_64"), u"AsyncAO-Qt-linux-x86_64.AppImage");
    QCOMPARE(assetNameFor(u"winnt", u"arm64"), QString());
    QCOMPARE(assetNameFor(u"freebsd", u"x86_64"), QString());
    QVERIFY(!chooseRelease(parsed({release(u"v2.0.0"_s)}), *parseVersion(u"1.0.0"), false, QString()));
}

void ReleaseTest::sums_data()
{
    QTest::addColumn<QByteArray>("list");
    QTest::addColumn<bool>("isFound");
    const QByteArray sum(64, 'a');
    QTest::newRow("plain") << sum + "  app.zip\n" << true;
    QTest::newRow("binary") << sum + " *app.zip\r\n" << true;
    QTest::newRow("folder") << sum + "  dist/app.zip\n" << true;
    QTest::newRow("among others") << QByteArray(64, 'b') + "  other.zip\n" + sum + "  app.zip" << true;
    QTest::newRow("upper case") << sum.toUpper() + "  app.zip" << true;
    QTest::newRow("other file") << sum + "  app.zip.sig\n" << false;
    QTest::newRow("short") << sum.first(63) + "  app.zip\n" << false;
    QTest::newRow("long") << sum + "a  app.zip\n" << false;
    QTest::newRow("not hex") << QByteArray(63, 'a') + "g  app.zip\n" << false;
    QTest::newRow("empty") << QByteArray() << false;
}

void ReleaseTest::sums()
{
    QFETCH(const QByteArray, list);
    QFETCH(const bool, isFound);

    const auto found = parseSums(list, u"app.zip"_s);

    QCOMPARE(found.has_value(), isFound);
    if (found) {
        QCOMPARE(found->toHex(), QByteArray(64, 'a'));
    }
}

void ReleaseTest::whatIsNoList_data()
{
    QTest::addColumn<QByteArray>("json");
    QTest::newRow("empty") << QByteArray();
    QTest::newRow("html") << QByteArray("<html>");
    QTest::newRow("object") << QByteArray(R"({"message":"rate limited"})");
    QTest::newRow("deep") << QByteArray(100'000, '[');
}

void ReleaseTest::whatIsNoList()
{
    QFETCH(const QByteArray, json);
    QVERIFY(!parseReleases(json));
}

void ReleaseTest::notesKeepHeadingsAndItems()
{
    const auto blocks = parseNotes(u"## New\r\n\r\n- one **bold**\r\n  and more\r\n* two\n12. twelve\n\nA `line`\n"
                                   "goes on.\n\n<b>not markup</b>\n#4 is no heading\n###\n"_s);

    const QList<NoteBlock> expected{
        {.kind = NoteBlock::Kind::Heading, .text = u"New"_s},
        {.kind = NoteBlock::Kind::Item, .text = u"one bold and more"_s},
        {.kind = NoteBlock::Kind::Item, .text = u"two"_s},
        {.kind = NoteBlock::Kind::Item, .text = u"twelve"_s},
        {.kind = NoteBlock::Kind::Paragraph, .text = u"A line goes on."_s},
        {.kind = NoteBlock::Kind::Paragraph, .text = u"<b>not markup</b> #4 is no heading ###"_s},
    };
    QCOMPARE(blocks, expected);
}

void ReleaseTest::notesAreCapped()
{
    QCOMPARE(parseNotes(u"- item\n"_s.repeated(1000)).size(), 200);
}

void ReleaseTest::damagedInputDoesNoHarm()
{
    constexpr quint32 seed = 20261223;
    constexpr int rounds = 3000;
    QRandomGenerator random(seed);
    const QByteArray json = feed({release(u"v2.1.0-rc.1"_s), release(u"v2.0.0"_s)});
    const QByteArray sums = QByteArray(64, 'a') + " *app.zip\n";
    const QByteArray notes = "# Title\n\n- item\ntext **bold**\n1. one\n";
    const QByteArray version = "v10.2.3-rc.10+build.5";
    const auto current = *parseVersion(u"1.0.0");

    for (int round = 0; round < rounds; ++round) {
        if (const auto releases = parseReleases(damaged(json, random))) {
            (void)chooseRelease(*releases, current, round % 2 == 0, windowsAsset.toString());
        }
        const auto sum = parseSums(damaged(sums, random), u"app.zip"_s);
        QVERIFY(!sum || sum->size() == 32);
        const auto blocks = parseNotes(QString::fromUtf8(damaged(notes, random)));
        QVERIFY(blocks.size() <= 200);
        if (const auto parsedVersion = parseVersion(QString::fromUtf8(damaged(version, random)))) {
            QVERIFY((*parsedVersion <=> *parsedVersion) == 0);
        }
    }
}

QTEST_GUILESS_MAIN(ReleaseTest)
#include "tst_release.moc"
