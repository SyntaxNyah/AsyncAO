// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "files.h"
#include "update/version2.h"

#include <QFile>
#include <QTemporaryDir>
#include <QTest>

#include <memory>

using namespace Qt::StringLiterals;
using ao::update::keepVersion2;
using ao::update::Version2Remains;
using namespace ao::update::stubs;

class Version2Test : public QObject
{
    Q_OBJECT

private Q_SLOTS:
    void init();

    void everythingMovesIntoOneFolder();
    void onAMac();
    void withoutAsyncAO2NothingIsTouched();
    void nothingIsOverwritten();
    void besideAnotherProgramNothingMoves();
    void whatIsInUseStaysForTheNextStart();

private:
    [[nodiscard]] QString path(const QString &name) const { return m_folder->filePath(name); }

    std::unique_ptr<QTemporaryDir> m_folder;
    Version2Remains m_remains;
};

void Version2Test::init()
{
    m_folder = std::make_unique<QTemporaryDir>();
    QVERIFY(m_folder->isValid());
    m_remains = {.folder = path(u"program"_s), .program = u"asyncao.exe"_s};
    // This program and what it keeps.
    for (const char *name :
         {"asyncao.exe", "Qt6Core.dll", "libc++.dll", "config-qt/settings.json", "packages/mine/char.ini"}) {
        QVERIFY(writeFile(path(u"program/"_s + QLatin1StringView(name)), "qt"));
    }
    QVERIFY(writeFile(path(u"program/asyncao.exe.old"_s), "go"));
    QVERIFY(writeFile(path(u"program/SDL3.dll"_s), "go"));
}

void Version2Test::everythingMovesIntoOneFolder()
{
    QMap<QString, QByteArray> expected{{u"program/asyncao.exe"_s, "qt"},
                                       {u"program/Qt6Core.dll"_s, "qt"},
                                       {u"program/libc++.dll"_s, "qt"},
                                       {u"program/config-qt/settings.json"_s, "qt"},
                                       {u"program/packages/mine/char.ini"_s, "qt"},
                                       {u"program/notes.txt"_s, "mine"},
                                       {u"program/asyncao-2/asyncao.exe"_s, "go"},
                                       {u"program/asyncao-2/SDL3.dll"_s, "go"}};
    for (const char *name : {"libaom.dll", "SDL2_mixer.dll", "vulkan_lvp.dll", "zlib1.dll", "SDL3_ttf.dll",
                             "config/asset_preferences.json", "config/wardrobe-icons/a.png", "themes/x/a.ini",
                             "logs/server/today.log", "recordings/a.aorec", "screenshots/a.png",
                             "jukebox-playlists.json", "asyncao-debug.log", "asyncao-settings-20261227-120000.json"}) {
        const QByteArray text = QByteArray("version 2's ") + name;
        QVERIFY(writeFile(path(u"program/"_s + QLatin1StringView(name)), text));
        expected.insert(u"program/asyncao-2/"_s + QLatin1StringView(name), text);
    }
    QVERIFY(writeFile(path(u"program/notes.txt"_s), "mine"));

    keepVersion2(m_remains);
    QCOMPARE(contentsOf(m_folder->path()), expected);

    // An update of this program leaves such a file too.
    QVERIFY(writeFile(path(u"program/asyncao.exe.old"_s), "qt"));
    expected.insert(u"program/asyncao.exe.old"_s, "qt");
    keepVersion2(m_remains);
    QCOMPARE(contentsOf(m_folder->path()), expected);
}

void Version2Test::onAMac()
{
    m_remains.folder = path(u"mac"_s);
    m_remains.program = u"asyncao-macos-arm64"_s;
    for (const char *name : {"asyncao-macos-arm64", "asyncao.app/Contents/MacOS/asyncao"}) {
        QVERIFY(writeFile(path(u"mac/"_s + QLatin1StringView(name)), "qt"));
    }
    for (const char *name : {"asyncao-macos-arm64.old", "INSTALL.txt", "lib/libSDL3.0.dylib", "lib/libaom.3.dylib"}) {
        QVERIFY(writeFile(path(u"mac/"_s + QLatin1StringView(name)), "go"));
    }
    QVERIFY(writeFile(path(u"mac/logs/a.log"_s), "said"));

    keepVersion2(m_remains);

    const QMap<QString, QByteArray> expected{
        {u"asyncao-macos-arm64"_s, "qt"},           {u"asyncao.app/Contents/MacOS/asyncao"_s, "qt"},
        {u"asyncao-2/asyncao-macos-arm64"_s, "go"}, {u"asyncao-2/INSTALL.txt"_s, "go"},
        {u"asyncao-2/lib/libSDL3.0.dylib"_s, "go"}, {u"asyncao-2/lib/libaom.3.dylib"_s, "go"},
        {u"asyncao-2/logs/a.log"_s, "said"}};
    QCOMPARE(contentsOf(m_remains.folder), expected);
}

void Version2Test::withoutAsyncAO2NothingIsTouched()
{
    QVERIFY(QFile::remove(path(u"program/SDL3.dll"_s)));
    QVERIFY(writeFile(path(u"program/logs/a.log"_s), "another program's"));
    QVERIFY(writeFile(path(u"program/zlib1.dll"_s), "another program's"));
    const auto before = contentsOf(m_folder->path());

    keepVersion2(m_remains);
    keepVersion2({});

    QCOMPARE(contentsOf(m_folder->path()), before);
}

void Version2Test::nothingIsOverwritten()
{
    QVERIFY(writeFile(path(u"program/asyncao-2/logs/a.log"_s), "first"));
    QVERIFY(writeFile(path(u"program/logs/a.log"_s), "second"));

    keepVersion2(m_remains);

    QCOMPARE(readFile(path(u"program/asyncao-2/logs/a.log"_s)), "first");
    QCOMPARE(readFile(path(u"program/asyncao-2/logs (2)/a.log"_s)), "second");
}

void Version2Test::besideAnotherProgramNothingMoves()
{
    for (const char *name : {"Attorney_Online.exe", "logs/server/today.log", "config/asset_preferences.json"}) {
        QVERIFY(writeFile(path(u"program/"_s + QLatin1StringView(name)), "another"));
    }
    auto expected = contentsOf(m_folder->path());
    expected.insert(u"program/asyncao-2.exe"_s, expected.take(u"program/asyncao.exe.old"_s));

    keepVersion2(m_remains);
    keepVersion2(m_remains);

    QCOMPARE(contentsOf(m_folder->path()), expected);
}

void Version2Test::whatIsInUseStaysForTheNextStart()
{
#ifndef Q_OS_WIN
    QSKIP("Only Windows keeps a file that is in use.");
#endif
    QVERIFY(writeFile(path(u"program/libaom.dll"_s), "go"));
    QFile used(path(u"program/libaom.dll"_s));
    QVERIFY(used.open(QIODevice::ReadOnly));

    keepVersion2(m_remains);
    QVERIFY(used.exists());
    QVERIFY(QFile::exists(path(u"program/SDL3.dll"_s)));

    used.close();
    keepVersion2(m_remains);
    QVERIFY(!used.exists());
    QVERIFY(!QFile::exists(path(u"program/SDL3.dll"_s)));
}

QTEST_GUILESS_MAIN(Version2Test)
#include "tst_version2.moc"
