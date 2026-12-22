#include "platform/logfile.h"
#include "platform/loghandler.h"

#include <QByteArray>
#include <QDir>
#include <QFile>
#include <QList>
#include <QObject>
#include <QTemporaryDir>
#include <QTest>

#include <thread>
#include <vector>

using namespace Qt::StringLiterals;
using ao::platform::LogFile;
using ao::platform::LogHandler;

namespace {

QByteArray readAll(const QString &path)
{
    QFile file(path);
    if (!file.open(QIODevice::ReadOnly)) {
        return {};
    }
    return file.readAll();
}

} // namespace

class TestLogFile : public QObject
{
    Q_OBJECT

private Q_SLOTS:
    void init()
    {
        QVERIFY(m_folder.isValid());
        m_path = QDir(m_folder.path()).filePath(u"test.log"_s);
        m_previousPath = QDir(m_folder.path()).filePath(u"test.previous.log"_s);
        QFile::remove(m_path);
        QFile::remove(m_previousPath);
    }

    void everyLineFromEveryThreadArrivesInItsThreadsOrder()
    {
        constexpr int threadCount = 8;
        constexpr int linesPerThread = 1000;
        {
            LogFile log(m_path, m_previousPath);
            std::vector<std::jthread> threads;
            threads.reserve(threadCount);
            for (int thread = 0; thread < threadCount; ++thread) {
                threads.emplace_back([&log, thread] {
                    for (int line = 0; line < linesPerThread; ++line) {
                        const QByteArray text = QByteArray::number(thread) + ' ' + QByteArray::number(line) + '\n';
                        log.append(text);
                    }
                });
            }
        }

        QList<int> nextLine(threadCount, 0);
        const QList<QByteArray> lines = readAll(m_path).trimmed().split('\n');
        QCOMPARE(lines.size(), threadCount * linesPerThread);
        for (const QByteArray &line : lines) {
            const QList<QByteArray> parts = line.split(' ');
            const int thread = parts.at(0).toInt();
            QCOMPARE(parts.at(1).toInt(), nextLine.at(thread));
            ++nextLine[thread];
        }
    }

    void thePreviousRunsLogIsKept()
    {
        {
            LogFile log(m_path, m_previousPath);
            log.append("first run\n");
        }
        {
            LogFile log(m_path, m_previousPath);
            log.append("second run\n");
        }
        QCOMPARE(readAll(m_previousPath), "first run\n");
        QCOMPARE(readAll(m_path), "second run\n");
    }

    void appendedBytesAreInTheFileWhenAppendReturns()
    {
        LogFile log(m_path, m_previousPath);
        log.append("first\n");
        log.append("second\n");
        QCOMPARE(readAll(m_path), "first\nsecond\n");
    }

    void qtMessagesReachTheFileWithTheirSeverity()
    {
        {
            LogFile log(m_path, m_previousPath);
            const LogHandler handler(log);
            QTest::ignoreMessage(QtWarningMsg, "something went wrong");
            qWarning("something went wrong");
        }
        const QByteArray written = readAll(m_path);
        QVERIFY2(written.contains("warning"), written.constData());
        QVERIFY2(written.contains("something went wrong"), written.constData());
        QVERIFY2(written.contains("tst_logfile.cpp"), written.constData());
    }

    void messagesAfterTheHandlerIsGoneDoNotReachTheFile()
    {
        {
            LogFile log(m_path, m_previousPath);
            {
                const LogHandler handler(log);
            }
            QTest::ignoreMessage(QtWarningMsg, "after");
            qWarning("after");
        }
        QVERIFY(!readAll(m_path).contains("after"));
    }

private:
    QTemporaryDir m_folder;
    QString m_path;
    QString m_previousPath;
};

QTEST_GUILESS_MAIN(TestLogFile)
#include "tst_logfile.moc"
