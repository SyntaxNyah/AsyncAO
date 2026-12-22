#include "platform/loghandler.h"

#include "platform/logfile.h"

#include <QByteArray>
#include <QString>

#include <atomic>

namespace ao::platform {

namespace {

// Time, severity and category on every line; where it was logged for warnings and worse.
constexpr const char *messagePattern = "%{time yyyy-MM-dd hh:mm:ss.zzz} %{type} %{category}: %{message}"
                                       "%{if-warning} (%{file}:%{line})%{endif}"
                                       "%{if-critical} (%{file}:%{line})%{endif}"
                                       "%{if-fatal} (%{file}:%{line})%{endif}";

// qInstallMessageHandler takes a plain function, so what it writes to has to be reachable without an object.
std::atomic<LogFile *> activeFile = nullptr;
std::atomic<QtMessageHandler> previousHandler = nullptr;

void handleMessage(QtMsgType type, const QMessageLogContext &context, const QString &message)
{
    if (LogFile *file = activeFile.load()) {
        QByteArray line = qFormatLogMessage(type, context, message).toUtf8();
        line.append('\n');
        if (type == QtFatalMsg) {
            file->appendNow(line);
        } else {
            file->append(line);
        }
    }
    if (const QtMessageHandler previous = previousHandler.load()) {
        previous(type, context, message);
    }
}

} // namespace

LogHandler::LogHandler(LogFile &file)
{
    Q_ASSERT(activeFile.load() == nullptr);
    qSetMessagePattern(QString::fromLatin1(messagePattern));
    activeFile.store(&file);
    m_previous = qInstallMessageHandler(handleMessage);
    previousHandler.store(m_previous);
}

LogHandler::~LogHandler()
{
    qInstallMessageHandler(m_previous);
    activeFile.store(nullptr);
}

} // namespace ao::platform
