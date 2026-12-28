// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "files.h"
#include "update/version2.h"

#include <QFile>
#include <QSettings>
#include <QTemporaryDir>
#include <QTest>

#include <memory>

using namespace Qt::StringLiterals;
using ao::update::removeVersion2;
using ao::update::Version2Remains;
using namespace ao::update::stubs;

class Version2Test : public QObject
{
    Q_OBJECT

private Q_SLOTS:
    void init();

    void theProgramGoesAndThePlayersFilesAreKept();
    void onAMac();
    void withoutAsyncAO2NothingIsTouched();
    void nothingIsOverwritten();
    void anotherProgramKeepsItsLibraries();
    void whatIsInUseStaysForTheNextStart();
    void theNameForNotificationsGoes();

private:
    [[nodiscard]] QString path(const QString &name) const { return m_folder->filePath(name); }

    std::unique_ptr<QTemporaryDir> m_folder;
    Version2Remains m_remains;
};

void Version2Test::init()
{
    m_folder = std::make_unique<QTemporaryDir>();
    QVERIFY(m_folder->isValid());
    m_remains = {.folder = path(u"program"_s),
                 .program = u"asyncao.exe"_s,
                 .settings = path(u"roaming/AsyncAO"_s),
                 .cache = path(u"local/AsyncAO"_s),
                 .registryParent = {},
                 .registryKey = {}};
    // This program and what it keeps.
    for (const char *name :
         {"asyncao.exe", "Qt6Core.dll", "libc++.dll", "config-qt/settings.json", "packages/mine/char.ini"}) {
        QVERIFY(writeFile(path(u"program/"_s + QLatin1StringView(name)), "qt"));
    }
    QVERIFY(writeFile(path(u"program/asyncao.exe.old"_s), "go"));
    QVERIFY(writeFile(path(u"program/SDL3.dll"_s), "go"));
}

void Version2Test::theProgramGoesAndThePlayersFilesAreKept()
{
    for (const char *name :
         {"libaom.dll", "SDL2_mixer.dll", "vulkan_lvp.dll", "zlib1.dll", "zlib1.dll.old", "SDL3_ttf.dll"}) {
        QVERIFY(writeFile(path(u"program/"_s + QLatin1StringView(name)), "go"));
    }
    QMap<QString, QByteArray> expected{{u"program/asyncao.exe"_s, "qt"},
                                       {u"program/Qt6Core.dll"_s, "qt"},
                                       {u"program/libc++.dll"_s, "qt"},
                                       {u"program/config-qt/settings.json"_s, "qt"},
                                       {u"program/packages/mine/char.ini"_s, "qt"},
                                       {u"program/notes.txt"_s, "mine"},
                                       {u"roaming/"_s, {}},
                                       {u"local/AsyncAO/cache/qt"_s, "qt"}};
    for (const char *name : {"config/asset_preferences.json", "config/wardrobe-icons/a.png", "themes/x/a.ini",
                             "logs/server/today.log", "recordings/a.aorec", "screenshots/a.png",
                             "jukebox-playlists.json", "asyncao-debug.log", "asyncao-settings-20261227-120000.json"}) {
        const QByteArray text = QByteArray("the player's ") + name;
        QVERIFY(writeFile(path(u"program/"_s + QLatin1StringView(name)), text));
        expected.insert(u"program/asyncao-2-data/"_s + QLatin1StringView(name), text);
    }
    QVERIFY(writeFile(path(u"program/notes.txt"_s), "mine"));
    QVERIFY(writeFile(path(u"roaming/AsyncAO/wardrobe.json"_s), "favourites"));
    expected.insert(u"program/asyncao-2-data/settings/wardrobe.json"_s, "favourites");
    QVERIFY(writeFile(path(u"local/AsyncAO/asyncao-crash.log"_s), "crash"));
    expected.insert(u"program/asyncao-2-data/asyncao-crash.log"_s, "crash");
    for (const char *name : {"assets/ab/abcd", "thumbs/a", "notification.ico"}) {
        QVERIFY(writeFile(path(u"local/AsyncAO/"_s + QLatin1StringView(name)), "download"));
    }
    QVERIFY(writeFile(path(u"local/AsyncAO/cache/qt"_s), "qt"));

    removeVersion2(m_remains);
    QCOMPARE(contentsOf(m_folder->path()), expected);

    removeVersion2(m_remains);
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

    removeVersion2(m_remains);

    const QMap<QString, QByteArray> expected{{u"asyncao-macos-arm64"_s, "qt"},
                                             {u"asyncao.app/Contents/MacOS/asyncao"_s, "qt"},
                                             {u"asyncao-2-data/logs/a.log"_s, "said"}};
    QCOMPARE(contentsOf(m_remains.folder), expected);
}

void Version2Test::withoutAsyncAO2NothingIsTouched()
{
    QVERIFY(QFile::remove(path(u"program/SDL3.dll"_s)));
    QVERIFY(writeFile(path(u"program/logs/a.log"_s), "another program's"));
    QVERIFY(writeFile(path(u"program/zlib1.dll"_s), "another program's"));
    QVERIFY(writeFile(path(u"roaming/AsyncAO/asset_preferences.json"_s), "of a copy elsewhere"));
    QVERIFY(writeFile(path(u"local/AsyncAO/assets/a"_s), "of a copy elsewhere"));
    const auto before = contentsOf(m_folder->path());

    removeVersion2(m_remains);
    removeVersion2({});

    QCOMPARE(contentsOf(m_folder->path()), before);
}

void Version2Test::nothingIsOverwritten()
{
    QVERIFY(writeFile(path(u"program/asyncao-2-data/logs/a.log"_s), "first"));
    QVERIFY(writeFile(path(u"program/logs/a.log"_s), "second"));

    removeVersion2(m_remains);

    QCOMPARE(readFile(path(u"program/asyncao-2-data/logs/a.log"_s)), "first");
    QCOMPARE(readFile(path(u"program/asyncao-2-data/logs (2)/a.log"_s)), "second");
}

void Version2Test::anotherProgramKeepsItsLibraries()
{
    QVERIFY(writeFile(path(u"program/Attorney_Online.exe"_s), "another"));
    QVERIFY(writeFile(path(u"program/config/asset_preferences.json"_s), "settings"));

    removeVersion2(m_remains);

    QCOMPARE(readFile(path(u"program/SDL3.dll"_s)), "go");
    QCOMPARE(readFile(path(u"program/asyncao-2-data/config/asset_preferences.json"_s)), "settings");
}

void Version2Test::whatIsInUseStaysForTheNextStart()
{
#ifndef Q_OS_WIN
    QSKIP("Only Windows keeps a file that is in use.");
#endif
    QVERIFY(writeFile(path(u"program/libaom.dll"_s), "go"));
    QFile used(path(u"program/libaom.dll"_s));
    QVERIFY(used.open(QIODevice::ReadOnly));

    removeVersion2(m_remains);
    QVERIFY(used.exists());
    QVERIFY(QFile::exists(path(u"program/SDL3.dll"_s)));

    used.close();
    removeVersion2(m_remains);
    QVERIFY(!used.exists());
    QVERIFY(!QFile::exists(path(u"program/SDL3.dll"_s)));
}

void Version2Test::theNameForNotificationsGoes()
{
#ifdef Q_OS_WIN
    m_remains.registryParent = uR"(HKEY_CURRENT_USER\Software\AsyncAO test)"_s;
    m_remains.registryKey = u"io.github.SyntaxNyah.AsyncAO"_s;
    {
        QSettings registry(m_remains.registryParent, QSettings::NativeFormat);
        registry.setValue(u"io.github.SyntaxNyah.AsyncAO/DisplayName"_s, u"AsyncAO"_s);
        registry.setValue(u"io.github.SyntaxNyah.AsyncAO.Qt/DisplayName"_s, u"AsyncAO"_s);
    }

    removeVersion2(m_remains);

    QSettings registry(m_remains.registryParent, QSettings::NativeFormat);
    const QStringList left = registry.childGroups();
    registry.clear();
    QCOMPARE(left, QStringList{u"io.github.SyntaxNyah.AsyncAO.Qt"_s});
#else
    QSKIP("Only Windows has a registry.");
#endif
}

QTEST_GUILESS_MAIN(Version2Test)
#include "tst_version2.moc"
