// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "files.h"
#include "update/install.h"
#include "zipbuilder.h"

#include <QLockFile>
#include <QRandomGenerator>
#include <QTemporaryDir>
#include <QTest>

#include <memory>

using namespace Qt::StringLiterals;
using ao::update::canWrite;
using ao::update::Installation;
using ao::update::installationFor;
using ao::update::isSafePath;
using ao::update::removeLeftovers;
using ao::update::swapIn;
using ao::update::unpack;
using ao::update::unpackFolders;
using namespace ao::update::stubs;

class InstallTest : public QObject
{
    Q_OBJECT

private Q_SLOTS:
    void init();

    void whereTheProgramIsInstalled();
    void safePaths_data();
    void safePaths();
    void unpackingKeepsTheFolders();
    void hostileArchivesAreRefused_data();
    void hostileArchivesAreRefused();
    void unpackingStopsWhenCancelled();
    void filesAreSwapped();
    void aFailedSwapIsUndone_data();
    void aFailedSwapIsUndone();
    void theDataFolderIsNeverATarget();
    void laterStartsRemoveWhatWasReplaced();
    void onlyWhatTheUpdaterNamesIsRemoved();
    void cleaningWaitsForARunningUpdate();
    void damagedArchivesDoNoHarm();
    void theFirstStartUnpacksTheFolders();
    void aDamagedFoldersArchiveIsTriedAgain();
    void aDamagedListRemovesNothingElse();

private:
    [[nodiscard]] QString inFolder(const QString &path) const { return m_folder->filePath(u"program/"_s + path); }
    [[nodiscard]] QString staged(const QString &path) const { return m_folder->filePath(u"staged/"_s + path); }
    [[nodiscard]] std::expected<QStringList, QString> unpacked(const QByteArray &zip) const;

    std::unique_ptr<QTemporaryDir> m_folder;
    Installation m_installation;
};

void InstallTest::init()
{
    m_folder = std::make_unique<QTemporaryDir>();
    QVERIFY(m_folder->isValid());
    m_installation = {.folder = m_folder->filePath(u"program"_s),
                      .program = u"asyncao.exe"_s,
                      .isSingleFile = false,
                      .dataFolderName = u"config-qt"_s};
    QVERIFY(writeFile(inFolder(u"asyncao.exe"_s), "old program"));
    QVERIFY(writeFile(inFolder(u"platforms/q.dll"_s), "old plugin"));
    QVERIFY(writeFile(inFolder(u"config-qt/settings.json"_s), "the player's"));
}

std::expected<QStringList, QString> InstallTest::unpacked(const QByteArray &zip) const
{
    const QString file = m_folder->filePath(u"archive.zip"_s);
    if (!writeFile(file, zip)) {
        return std::unexpected(u"test"_s);
    }
    QDir(staged({})).removeRecursively();
    QDir().mkpath(staged({}));
    return unpack(file, staged({}), u"config-qt"_s, [] { return false; });
}

void InstallTest::whereTheProgramIsInstalled()
{
    const QString data = u"config-qt"_s;
    const QString root = QDir::rootPath();

    const auto windows = installationFor(u"winnt", root + u"apps/ao/asyncao.exe"_s, u"ignored"_s, data);
    QVERIFY(windows);
    QCOMPARE(windows->folder, root + u"apps/ao"_s);
    QCOMPARE(windows->program, u"asyncao.exe");
    QVERIFY(!windows->isSingleFile);

    QVERIFY(!installationFor(u"darwin", root + u"Applications/AsyncAO.app/Contents/MacOS/asyncao"_s, {}, data));

    const auto linux
        = installationFor(u"linux", u"/tmp/.mount/usr/bin/asyncao"_s, root + u"home/AsyncAO.AppImage"_s, data);
    QVERIFY(linux);
    QCOMPARE(linux->program, u"AsyncAO.AppImage");
    QVERIFY(linux->isSingleFile);
    QVERIFY(!installationFor(u"linux", u"/usr/bin/asyncao"_s, {}, data));
    QVERIFY(!installationFor(u"linux", u"/usr/bin/asyncao"_s, u"relative.AppImage"_s, data));

    QVERIFY(canWrite(m_installation.folder));
    QVERIFY(!canWrite(m_folder->filePath(u"missing"_s)));
}

void InstallTest::safePaths_data()
{
    QTest::addColumn<QString>("path");
    QTest::addColumn<bool>("isSafe");
    for (const char *path : {"asyncao.exe", "platforms/qwindows.dll", "a/b/c.txt", "qt.conf", "console.dll"}) {
        QTest::newRow(path) << QString::fromLatin1(path) << true;
    }
    for (const char *path : {"",
                             "/etc/passwd",
                             "../up",
                             "a/../../up",
                             "a/..",
                             ".",
                             "./a",
                             "a//b",
                             "a/",
                             "C:/windows",
                             "C:file",
                             "a\\b",
                             "..\\up",
                             "file:stream",
                             "config-qt/settings.json",
                             "Config-QT/x",
                             "a/config-qt",
                             "CONFIG~1/x",
                             "config-qt./x",
                             "config-qt /x",
                             "trailing.",
                             "con",
                             "NUL.txt",
                             "a/com1",
                             "x.old",
                             "X.OLD",
                             ".asyncao-update/x",
                             ".asyncao-update.lock",
                             "asyncao-replaced.txt",
                             "what?",
                             "new\nline"}) {
        QTest::newRow(path) << QString::fromLatin1(path) << false;
    }
    QTest::newRow("long name") << QString(300, u'a') << false;
    QTest::newRow("long path") << u"abcdefghi/"_s.repeated(200) + u"x"_s << false;
}

void InstallTest::safePaths()
{
    QFETCH(const QString, path);
    QFETCH(const bool, isSafe);
    QCOMPARE(isSafePath(path, u"config-qt"_s), isSafe);
}

void InstallTest::unpackingKeepsTheFolders()
{
    const auto files = unpacked(zipOf({{.name = "asyncao.exe", .data = "program", .mode = programFile},
                                       {.name = "platforms/", .data = {}, .mode = folderEntry},
                                       {.name = "platforms/q.dll", .data = "plugin"},
                                       {.name = "a/b/deep.txt", .data = "deep"}}));

    QVERIFY2(files.has_value(), files ? "" : qPrintable(files.error()));
    QCOMPARE(*files, QStringList({u"asyncao.exe"_s, u"platforms/q.dll"_s, u"a/b/deep.txt"_s}));
    QCOMPARE(readFile(staged(u"platforms/q.dll"_s)), "plugin");
    QCOMPARE(readFile(staged(u"a/b/deep.txt"_s)), "deep");
#ifndef Q_OS_WIN
    QVERIFY(QFile::permissions(staged(u"asyncao.exe"_s)).testFlag(QFileDevice::ExeOwner));
    QVERIFY(!QFile::permissions(staged(u"platforms/q.dll"_s)).testFlag(QFileDevice::ExeOwner));
#endif
}

void InstallTest::hostileArchivesAreRefused_data()
{
    QTest::addColumn<QByteArray>("zip");
    const auto one = [](const char *row, const QByteArray &name, quint32 mode = plainFile) {
        QTest::newRow(row) << zipOf(
            {{.name = "asyncao.exe", .data = "program"}, {.name = name, .data = "bad", .mode = mode}});
    };
    one("parent", "../evil.txt");
    one("parent inside", "a/../../evil.txt");
    one("absolute", "/evil.txt");
    one("drive", "C:/evil.txt");
    one("backslash", "..\\evil.txt");
    one("data folder", "config-qt/settings.json");
    one("link", "link", symbolicLink);
    one("twice", "ASYNCAO.EXE");
    one("file below a file", "asyncao.exe/x");
    QTest::newRow("no zip") << QByteArray("not a zip file");
    QTest::newRow("empty zip") << zipOf({});
    QTest::newRow("cut off") << zipOf({{.name = "asyncao.exe", .data = "program"}}).first(40);
}

void InstallTest::hostileArchivesAreRefused()
{
    QFETCH(const QByteArray, zip);

    const auto files = unpacked(zip);

    QVERIFY(!files);
    QVERIFY(!files.error().isEmpty());
    QCOMPARE(readFile(inFolder(u"config-qt/settings.json"_s)), "the player's");
    QVERIFY(!QFile::exists(m_folder->filePath(u"evil.txt"_s)));
}

void InstallTest::unpackingStopsWhenCancelled()
{
    const QString file = m_folder->filePath(u"archive.zip"_s);
    QVERIFY(writeFile(file, zipOf({{.name = "a", .data = "1"}, {.name = "b", .data = "2"}})));
    int asked = 0;

    const auto files = unpack(file, staged({}), u"config-qt"_s, [&asked] { return ++asked > 1; });

    QVERIFY(!files && files.error().isEmpty());
    QVERIFY(!QFile::exists(staged(u"b"_s)));
}

void InstallTest::filesAreSwapped()
{
    QVERIFY(writeFile(staged(u"asyncao.exe"_s), "new program"));
    QVERIFY(writeFile(staged(u"platforms/q.dll"_s), "new plugin"));
    QVERIFY(writeFile(staged(u"new/folder/added.dll"_s), "added"));

    const auto swapped
        = swapIn(staged({}), {u"asyncao.exe"_s, u"platforms/q.dll"_s, u"new/folder/added.dll"_s}, m_installation);

    QVERIFY(swapped.has_value());
    QCOMPARE(readFile(inFolder(u"asyncao.exe"_s)), "new program");
    QCOMPARE(readFile(inFolder(u"asyncao.exe.old"_s)), "old program");
    QCOMPARE(readFile(inFolder(u"platforms/q.dll"_s)), "new plugin");
    QCOMPARE(readFile(inFolder(u"platforms/q.dll.old"_s)), "old plugin");
    QCOMPARE(readFile(inFolder(u"new/folder/added.dll"_s)), "added");
    QCOMPARE(readFile(inFolder(u"asyncao-replaced.txt"_s)), "asyncao.exe.old\nplatforms/q.dll.old\n");
}

void InstallTest::aFailedSwapIsUndone_data()
{
    QTest::addColumn<QString>("blocked");
    // A file where a folder has to be, and a folder that cannot make way for the old file.
    QTest::newRow("folder") << u"blocker/added.dll"_s;
    QTest::newRow("old name") << u"second.dll"_s;
    QTest::newRow("folder as target") << u"taken"_s;
}

void InstallTest::aFailedSwapIsUndone()
{
    QFETCH(const QString, blocked);
    QVERIFY(writeFile(inFolder(u"blocker"_s), "a file"));
    QVERIFY(writeFile(inFolder(u"taken/kept"_s), "x"));
    QVERIFY(writeFile(inFolder(u"second.dll"_s), "old second"));
    QVERIFY(writeFile(inFolder(u"second.dll.old/in use"_s), "x"));
    const QStringList files{u"asyncao.exe"_s, u"made/here.dll"_s, u"platforms/q.dll"_s, blocked};
    for (const QString &file : files) {
        QVERIFY(writeFile(staged(file), "new"));
    }
    const auto before = contentsOf(m_installation.folder);

    const auto swapped = swapIn(staged({}), files, m_installation);

    QVERIFY(!swapped);
    QCOMPARE(contentsOf(m_installation.folder), before);
}

void InstallTest::theDataFolderIsNeverATarget()
{
    QVERIFY(writeFile(staged(u"config-qt/settings.json"_s), "evil"));
    const auto before = contentsOf(m_installation.folder);

    QVERIFY(!swapIn(staged({}), {u"config-qt/settings.json"_s}, m_installation));

    QCOMPARE(contentsOf(m_installation.folder), before);
}

void InstallTest::laterStartsRemoveWhatWasReplaced()
{
    QVERIFY(writeFile(staged(u"asyncao.exe"_s), "new program"));
    QVERIFY(writeFile(staged(u"platforms/q.dll"_s), "new plugin"));
    QVERIFY(swapIn(staged({}), {u"asyncao.exe"_s, u"platforms/q.dll"_s}, m_installation));
    QVERIFY(writeFile(inFolder(u".asyncao-update/download"_s), "half"));
    // One of them cannot be removed yet: its new file is missing, so it is the only copy.
    QVERIFY(QFile::remove(inFolder(u"platforms/q.dll"_s)));

    removeLeftovers(m_installation);

    QVERIFY(!QFile::exists(inFolder(u"asyncao.exe.old"_s)));
    QVERIFY(!QFile::exists(inFolder(u".asyncao-update"_s)));
    QVERIFY(!QFile::exists(inFolder(u".asyncao-update.lock"_s)));
    QCOMPARE(readFile(inFolder(u"platforms/q.dll.old"_s)), "old plugin");
    QCOMPARE(readFile(inFolder(u"asyncao-replaced.txt"_s)), "platforms/q.dll.old\n");

    QVERIFY(writeFile(inFolder(u"platforms/q.dll"_s), "back"));
    removeLeftovers(m_installation);
    QVERIFY(!QFile::exists(inFolder(u"platforms/q.dll.old"_s)));
    QVERIFY(!QFile::exists(inFolder(u"asyncao-replaced.txt"_s)));
}

void InstallTest::onlyWhatTheUpdaterNamesIsRemoved()
{
    QVERIFY(writeFile(inFolder(u"notes.old"_s), "the player's"));
    QVERIFY(writeFile(inFolder(u"notes"_s), "x"));
    QVERIFY(writeFile(inFolder(u"platforms/mine.old"_s), "the player's"));
    QVERIFY(writeFile(inFolder(u"config-qt/settings.json.old"_s), "the player's"));
    QVERIFY(writeFile(m_folder->filePath(u"outside"_s), "x"));
    QVERIFY(writeFile(m_folder->filePath(u"outside.old"_s), "not ours"));
    const auto before = contentsOf(m_installation.folder);

    removeLeftovers(m_installation);
    QCOMPARE(contentsOf(m_installation.folder), before);

    QVERIFY(writeFile(inFolder(u"asyncao-replaced.txt"_s),
                      "../outside.old\nconfig-qt/settings.json.old\nasyncao.exe\nnotes\n"));
    removeLeftovers(m_installation);

    QCOMPARE(readFile(m_folder->filePath(u"outside.old"_s)), "not ours");
    QCOMPARE(contentsOf(m_installation.folder), before);
}

void InstallTest::cleaningWaitsForARunningUpdate()
{
    QVERIFY(writeFile(inFolder(u".asyncao-update/download"_s), "half"));
    QLockFile lock(inFolder(u".asyncao-update.lock"_s));
    QVERIFY(lock.tryLock());

    removeLeftovers(m_installation);

    QVERIFY(QFile::exists(inFolder(u".asyncao-update/download"_s)));
}

void InstallTest::damagedArchivesDoNoHarm()
{
    constexpr quint32 seed = 20261223;
    constexpr int rounds = 1500;
    constexpr int mostChanges = 4;
    QRandomGenerator random(seed);
    const QByteArray zip = zipOf({{.name = "asyncao.exe", .data = "program"}, {.name = "a/b.dll", .data = "plugin"}});

    for (int round = 0; round < rounds; ++round) {
        QByteArray damaged = zip;
        const int changes = random.bounded(1, mostChanges + 1);
        for (int change = 0; change < changes; ++change) {
            damaged[random.bounded(damaged.size())] = static_cast<char>(random.bounded(256));
        }
        const auto files = unpacked(damaged);
        for (const QString &file : files.value_or(QStringList())) {
            QVERIFY(isSafePath(file, u"config-qt"_s));
        }
        QCOMPARE(readFile(inFolder(u"config-qt/settings.json"_s)), "the player's");
    }
}

void InstallTest::theFirstStartUnpacksTheFolders()
{
    const QByteArray zip
        = zipOf({{.name = "platforms/q.dll", .data = "new plugin"}, {.name = "licenses/Qt.txt", .data = "licence"}});
    QVERIFY(writeFile(inFolder(u"asyncao.files"_s), zip));

    QVERIFY(unpackFolders(m_installation));
    removeLeftovers(m_installation);

    const QMap<QString, QByteArray> expected{{u"asyncao.exe"_s, "old program"},
                                             {u"config-qt/settings.json"_s, "the player's"},
                                             {u"licenses/Qt.txt"_s, "licence"},
                                             {u"platforms/q.dll"_s, "new plugin"}};
    QCOMPARE(contentsOf(m_installation.folder), expected);

    // Later starts have nothing to do.
    QVERIFY(unpackFolders(m_installation));
    QCOMPARE(contentsOf(m_installation.folder), expected);
}

void InstallTest::aDamagedFoldersArchiveIsTriedAgain()
{
    QVERIFY(writeFile(inFolder(u"asyncao.files"_s), "no zip"));
    const auto before = contentsOf(m_installation.folder);

    QVERIFY(!unpackFolders(m_installation));

    QCOMPARE(contentsOf(m_installation.folder), before);
}

void InstallTest::aDamagedListRemovesNothingElse()
{
    constexpr quint32 seed = 20261223;
    constexpr int rounds = 500;
    QRandomGenerator random(seed);
    const QByteArray list = "asyncao.exe.old\n../program/asyncao.exe.old\nplatforms/q.dll.old\n";

    for (int round = 0; round < rounds; ++round) {
        QByteArray damaged = list;
        damaged[random.bounded(damaged.size())] = static_cast<char>(random.bounded(256));
        damaged.insert(random.bounded(damaged.size()), static_cast<char>(random.bounded(256)));
        QVERIFY(writeFile(inFolder(u"asyncao-replaced.txt"_s), damaged));
        removeLeftovers(m_installation);
        QCOMPARE(readFile(inFolder(u"asyncao.exe"_s)), "old program");
        QCOMPARE(readFile(inFolder(u"platforms/q.dll"_s)), "old plugin");
        QCOMPARE(readFile(inFolder(u"config-qt/settings.json"_s)), "the player's");
    }
}

QTEST_GUILESS_MAIN(InstallTest)
#include "tst_install.moc"
