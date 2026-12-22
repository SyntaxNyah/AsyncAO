#include "platform/datafolder.h"

#include <QDir>
#include <QFile>
#include <QObject>
#include <QTemporaryDir>
#include <QTest>

using namespace Qt::StringLiterals;
using ao::platform::portableFolderName;
using ao::platform::resolveDataFolder;
using ao::platform::systemFolderName;

class TestDataFolder : public QObject
{
    Q_OBJECT

private Q_SLOTS:
    void init()
    {
        QVERIFY(m_root.isValid());
        m_program = QDir(m_root.path()).filePath(u"program"_s);
        m_system = QDir(m_root.path()).filePath(u"system"_s);
        QVERIFY(QDir().mkpath(m_program));
        QVERIFY(QDir().mkpath(m_system));
    }

    void cleanup()
    {
        QVERIFY(QDir(m_program).removeRecursively());
        QVERIFY(QDir(m_system).removeRecursively());
    }

    void freshStartIsPortableWhenTheProgramFolderIsWritable()
    {
        const auto folder = resolveDataFolder(m_program, m_system);
        QVERIFY(folder);
        QCOMPARE(folder->path, QDir(m_program).filePath(portableFolderName));
        QVERIFY(folder->portable);
        QVERIFY(QFileInfo(folder->path).isDir());
    }

    void freshStartUsesTheSystemFolderWhenTheProgramFolderIsNotWritable()
    {
        const QString programIsAFile = QDir(m_program).filePath(u"file"_s);
        QFile file(programIsAFile);
        QVERIFY(file.open(QIODevice::WriteOnly));
        file.close();

        const auto folder = resolveDataFolder(programIsAFile, m_system);
        QVERIFY(folder);
        QCOMPARE(folder->path, QDir(m_system).filePath(systemFolderName));
        QVERIFY(!folder->portable);
        QVERIFY(QFileInfo(folder->path).isDir());
    }

    void anExistingSystemFolderKeepsItsUser()
    {
        QVERIFY(QDir(m_system).mkpath(systemFolderName));

        const auto folder = resolveDataFolder(m_program, m_system);
        QVERIFY(folder);
        QCOMPARE(folder->path, QDir(m_system).filePath(systemFolderName));
        QVERIFY(!QFileInfo::exists(QDir(m_program).filePath(portableFolderName)));
    }

    void anExistingPortableFolderWins()
    {
        QVERIFY(QDir(m_system).mkpath(systemFolderName));
        QVERIFY(QDir(m_program).mkpath(portableFolderName));

        const auto folder = resolveDataFolder(m_program, m_system);
        QVERIFY(folder);
        QCOMPARE(folder->path, QDir(m_program).filePath(portableFolderName));
        QVERIFY(folder->portable);
    }

    void noUsableFolderIsAnError()
    {
        const auto folder = resolveDataFolder(QString(), QString());
        QVERIFY(!folder);
        QVERIFY(!folder.error().isEmpty());
    }

private:
    QTemporaryDir m_root;
    QString m_program;
    QString m_system;
};

QTEST_GUILESS_MAIN(TestDataFolder)
#include "tst_datafolder.moc"
