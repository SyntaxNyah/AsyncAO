// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "wardrobe/wardrobe.h"

#include <QDir>
#include <QFile>
#include <QRandomGenerator>
#include <QRegularExpression>
#include <QSignalSpy>
#include <QTemporaryDir>
#include <QTest>

#include <memory>

using namespace Qt::StringLiterals;
using namespace ao::wardrobe;

class WardrobeTest : public QObject
{
    Q_OBJECT

private Q_SLOTS:
    void init();

    void itIsTheSameAfterARestart();
    void itReadsTheGoClientsFile();
    void aDamagedFileIsKept();
    void whatCannotBeUsedIsLeftOut();
    void damageNeverCrashes();
    void nothingChangesBeforeItIsRead();
    void addingSkipsWhatIsThere();
    void movingWorksLikeADrag();
    void aNicknameLikeTheNameIsNone();
    void folderNamesAreTheirOwn();
    void aCharacterCanBeInSeveralFolders();
    void deletingAFolder();
    void aFoldersLook();
    void onlyChangesAreTold();

private:
    void open();
    [[nodiscard]] QString file() const { return m_folder->filePath(u"wardrobe.json"_s); }
    [[nodiscard]] QStringList characters() const;
    [[nodiscard]] QStringList foldersOf(const QString &character) const;
    QString addFolder(const QString &name);

    std::unique_ptr<QTemporaryDir> m_folder;
    std::unique_ptr<Wardrobe> m_wardrobe;
};

namespace {

constexpr const char *goFile = R"({
  "entries": [
    {"char": "Phoenix", "nickname": "Nick", "folders": ["f2", "f1", "gone"], "lastWorn": 1700000000},
    {"char": "misc/Edgeworth"}
  ],
  "folders": [
    {"id": "f1", "name": "Defense", "server": "wss://a.example:443", "icon": "star", "color": "blue"},
    {"id": "f2", "name": "Mine", "image": "f2.png"}
  ]
})";

bool write(const QString &path, const QByteArray &bytes)
{
    QFile file(path);
    return file.open(QIODevice::WriteOnly) && file.write(bytes) == bytes.size();
}

} // namespace

void WardrobeTest::init()
{
    m_wardrobe.reset();
    m_folder = std::make_unique<QTemporaryDir>();
    QVERIFY(m_folder->isValid());
    open();
    QVERIFY(m_wardrobe->isLoaded());
}

void WardrobeTest::open()
{
    // The old one saves first.
    m_wardrobe.reset();
    m_wardrobe = std::make_unique<Wardrobe>(file());
    (void)QTest::qWaitFor([this] { return m_wardrobe->isLoaded(); });
}

QStringList WardrobeTest::characters() const
{
    QStringList names;
    for (const Entry &entry : m_wardrobe->content().entries) {
        names.append(entry.character);
    }
    return names;
}

QStringList WardrobeTest::foldersOf(const QString &character) const
{
    for (const Entry &entry : m_wardrobe->content().entries) {
        if (entry.character == character) {
            return entry.folders;
        }
    }
    return {u"not there"_s};
}

QString WardrobeTest::addFolder(const QString &name)
{
    return m_wardrobe->addFolder(name, {}, {}, {}).value_or(QString());
}

void WardrobeTest::itIsTheSameAfterARestart()
{
    const QString folder = addFolder(u"Defense"_s);
    m_wardrobe->add({u"Phoenix"_s, u"Maya"_s}, folder);
    m_wardrobe->setNickname(u"phoenix"_s, u" Nick "_s);
    m_wardrobe->setWorn(u"Maya"_s, QDateTime::fromSecsSinceEpoch(1'700'000'000));
    const Content before = m_wardrobe->content();
    QCOMPARE(before.entries.constFirst().nickname, u"Nick"_s);

    open();

    QVERIFY(m_wardrobe->content() == before);
}

void WardrobeTest::itReadsTheGoClientsFile()
{
    const auto content = parseContent(goFile);
    QVERIFY(content);

    QCOMPARE(content->entries.size(), 2);
    const Entry &first = content->entries.constFirst();
    QCOMPARE(first.nickname, u"Nick"_s);
    QCOMPARE(first.folders, QStringList({u"f2"_s, u"f1"_s}));
    QCOMPARE(first.lastWorn.toSecsSinceEpoch(), 1'700'000'000);
    QVERIFY(!content->entries.constLast().lastWorn.isValid());
    QCOMPARE(content->folders.constFirst().server, u"wss://a.example:443"_s);
    QCOMPARE(content->folders.constLast().image, u"f2.png"_s);
    QVERIFY(parseContent(toJson(*content)) == content);
}

void WardrobeTest::aDamagedFileIsKept()
{
    m_wardrobe.reset();
    QVERIFY(write(file(), "{\"entries\": [{\"char\": \"Phoe"));

    QTest::ignoreMessage(QtWarningMsg, QRegularExpression(u"is damaged"_s));
    open();
    m_wardrobe->add({u"Maya"_s});
    open();

    QCOMPARE(characters(), QStringList{u"Maya"_s});
    QFile kept(file() + u".broken1"_s);
    QVERIFY(kept.open(QIODevice::ReadOnly));
    QVERIFY(kept.readAll().contains("Phoe"));
}

void WardrobeTest::whatCannotBeUsedIsLeftOut()
{
    const auto content = parseContent(R"({"entries": [{"char": " "}, {"char": "A"}, {"char": "a"}, 5,
        {"char": "B", "nickname": "b", "folders": "f1", "lastWorn": -4}],
        "folders": [{"id": "f1", "name": ""}, {"name": "x"}, {"id": "f2", "name": "X", "image": "../../secret"},
        {"id": "f3", "name": "x"}, {"id": "f2", "name": "y"}, {"id": "f4", "name": "z", "image": ".."}]})");
    QVERIFY(content);

    QCOMPARE(content->entries.size(), 2);
    QVERIFY(content->entries.constLast()
            == (Entry{.character = u"B"_s, .nickname = {}, .folders = {}, .lastWorn = {}}));
    QCOMPARE(content->folders.size(), 2);
    QCOMPARE(content->folders.constFirst().image, u"secret"_s);
    QCOMPARE(content->folders.constLast().image, QString());
    QVERIFY(!parseContent("[]"));
    QVERIFY(!parseContent(""));
}

void WardrobeTest::damageNeverCrashes()
{
    constexpr int rounds = 3000;
    constexpr quint32 seed = 7;
    QRandomGenerator random(seed);
    for (int round = 0; round < rounds; ++round) {
        QByteArray json(goFile);
        for (int change = random.bounded(1, 6); change > 0; --change) {
            json[random.bounded(json.size())] = static_cast<char>(random.bounded(256));
        }
        if (const auto content = parseContent(json)) {
            // What is accepted is also what is saved.
            QVERIFY(parseContent(toJson(*content)) == content);
        }
    }
}

void WardrobeTest::nothingChangesBeforeItIsRead()
{
    m_wardrobe->add({u"Phoenix"_s});
    m_wardrobe.reset();

    Wardrobe early(file());
    QCOMPARE(early.add({u"Maya"_s}), 0);
    QVERIFY(!early.addFolder(u"Defense"_s, {}, {}, {}));

    QTRY_VERIFY(early.isLoaded());
    QCOMPARE(early.content().entries.size(), 1);
}

void WardrobeTest::addingSkipsWhatIsThere()
{
    QCOMPARE(m_wardrobe->add({u"Phoenix"_s, u" "_s, u" phoenix "_s, u"Maya"_s}), 2);
    QCOMPARE(m_wardrobe->add({u"MAYA"_s}), 0);

    QCOMPARE(characters(), QStringList({u"Phoenix"_s, u"Maya"_s}));
    QVERIFY(m_wardrobe->contains(u"maya"_s));
}

void WardrobeTest::movingWorksLikeADrag()
{
    m_wardrobe->add({u"a"_s, u"b"_s, u"c"_s, u"d"_s});

    m_wardrobe->move(u"a"_s, u"c"_s);
    QCOMPARE(characters(), QStringList({u"b"_s, u"c"_s, u"a"_s, u"d"_s}));
    m_wardrobe->move(u"d"_s, u"b"_s);
    QCOMPARE(characters(), QStringList({u"d"_s, u"b"_s, u"c"_s, u"a"_s}));
    m_wardrobe->move(u"d"_s, u"nobody"_s);
    QCOMPARE(characters().constFirst(), u"d"_s);
}

void WardrobeTest::aNicknameLikeTheNameIsNone()
{
    m_wardrobe->add({u"Phoenix"_s});
    m_wardrobe->setNickname(u"Phoenix"_s, u"Nick"_s);

    m_wardrobe->setNickname(u"Phoenix"_s, u"PHOENIX"_s);

    QCOMPARE(m_wardrobe->content().entries.constFirst().nickname, QString());
}

void WardrobeTest::folderNamesAreTheirOwn()
{
    const QString first = addFolder(u"Defense"_s);
    const QString second = addFolder(u"Witnesses"_s);
    QVERIFY(!first.isEmpty() && !second.isEmpty() && first != second);

    QCOMPARE(m_wardrobe->addFolder(u" defense"_s, {}, {}, {}).error(), NameProblem::Taken);
    QCOMPARE(m_wardrobe->addFolder(u"  "_s, {}, {}, {}).error(), NameProblem::Empty);
    QCOMPARE(m_wardrobe->renameFolder(second, u"DEFENSE"_s), NameProblem::Taken);
    // Its own name in other letters is no copy.
    QCOMPARE(m_wardrobe->renameFolder(first, u"DEFENSE"_s), std::nullopt);
    QCOMPARE(m_wardrobe->content().folders.constFirst().name, u"DEFENSE"_s);

    for (qsizetype i = m_wardrobe->content().folders.size(); i < mostFolders; ++i) {
        QVERIFY(!addFolder(u"folder %1"_s.arg(i)).isEmpty());
    }
    QCOMPARE(m_wardrobe->addFolder(u"one more"_s, {}, {}, {}).error(), NameProblem::TooMany);
}

void WardrobeTest::aCharacterCanBeInSeveralFolders()
{
    const QString first = addFolder(u"first"_s);
    const QString second = addFolder(u"second"_s);
    m_wardrobe->add({u"Phoenix"_s}, first);

    m_wardrobe->addToFolder(u"Phoenix"_s, second);
    QCOMPARE(foldersOf(u"Phoenix"_s), QStringList({first, second}));
    m_wardrobe->addToFolder(u"Phoenix"_s, u"no folder"_s);
    QCOMPARE(foldersOf(u"Phoenix"_s), QStringList({first, second}));
    m_wardrobe->moveToFolder(u"Phoenix"_s, first, second);
    QCOMPARE(foldersOf(u"Phoenix"_s), QStringList{second});
    m_wardrobe->removeFromFolder(u"Phoenix"_s, second);
    QCOMPARE(foldersOf(u"Phoenix"_s), QStringList());
}

void WardrobeTest::deletingAFolder()
{
    const QString first = addFolder(u"first"_s);
    const QString second = addFolder(u"second"_s);
    m_wardrobe->add({u"only"_s, u"both"_s}, first);
    m_wardrobe->addToFolder(u"both"_s, second);

    m_wardrobe->deleteFolder(first, false);
    QCOMPARE(characters(), QStringList{u"both"_s});
    QCOMPARE(foldersOf(u"both"_s), QStringList{second});

    m_wardrobe->deleteFolder(second, true);
    QCOMPARE(characters(), QStringList{u"both"_s});
    QCOMPARE(foldersOf(u"both"_s), QStringList());
}

void WardrobeTest::aFoldersLook()
{
    m_wardrobe.reset();
    QVERIFY(write(file(), goFile));
    open();
    const QString id = m_wardrobe->content().folders.constLast().id;
    QCOMPARE(m_wardrobe->content().folders.constLast().image, u"f2.png"_s);
    m_wardrobe->setFolderColor(id, u"blue"_s);
    QCOMPARE(m_wardrobe->content().folders.constLast().color, u"blue"_s);

    m_wardrobe->setFolderIcon(id, u"star"_s);

    QCOMPARE(m_wardrobe->content().folders.constLast().icon, u"star"_s);
    QCOMPARE(m_wardrobe->content().folders.constLast().image, QString());
}

void WardrobeTest::onlyChangesAreTold()
{
    m_wardrobe->add({u"Phoenix"_s});
    const QSignalSpy changes(m_wardrobe.get(), &Wardrobe::changed);

    m_wardrobe->add({u"Phoenix"_s});
    m_wardrobe->remove(u"Maya"_s);
    m_wardrobe->setNickname(u"Phoenix"_s, {});
    m_wardrobe->moveToFolder(u"Phoenix"_s, {}, u"nowhere"_s);
    QCOMPARE(changes.size(), 0);
    m_wardrobe->remove(u"PHOENIX"_s);
    QCOMPARE(changes.size(), 1);
}

QTEST_GUILESS_MAIN(WardrobeTest)
#include "tst_wardrobe.moc"
