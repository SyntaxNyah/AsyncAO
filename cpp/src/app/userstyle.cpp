#include "app/userstyle.h"

#include <QDir>
#include <QFile>
#include <QFileInfo>
#include <QLoggingCategory>
#include <QMap>
#include <QRegularExpression>
#include <QSaveFile>

#include <chrono>
#include <utility>

namespace ao::app {

using namespace Qt::StringLiterals;
using namespace std::chrono_literals;

namespace {

Q_STATIC_LOGGING_CATEGORY(lcUserStyle, "ao.app.userstyle", QtInfoMsg)

constexpr auto saveDelay = 500ms;
constexpr QLatin1StringView blockStart{"/* Sizes that AsyncAO saves. It writes this part anew. */\n:root {\n"};
constexpr QLatin1StringView blockEnd{"}\n/* The end of what AsyncAO writes. */\n"};

void saveInto(const QString &path, const QHash<QString, QString> &changes)
{
    QString css;
    if (QFile file(path); file.exists()) {
        if (!file.open(QIODevice::ReadOnly)) {
            // What the player has written there must not be lost.
            qCWarning(lcUserStyle).noquote() << path << "cannot be read:" << file.errorString();
            return;
        }
        css = QString::fromUtf8(file.readAll());
    }
    const QByteArray text = withSavedVariables(css, changes).toUtf8();
    QSaveFile file(path);
    if (!QDir().mkpath(QFileInfo(path).path()) || !file.open(QIODevice::WriteOnly) || file.write(text) != text.size()
        || !file.commit()) {
        qCWarning(lcUserStyle).noquote() << path << "cannot be saved:" << file.errorString();
    }
}

} // namespace

QString withSavedVariables(const QString &css, const QHash<QString, QString> &changes)
{
    // Whatever kind of line ends an editor has left there.
    QString text = css;
    text.replace(u"\r\n"_s, u"\n"_s);
    QMap<QString, QString> variables;
    const qsizetype start = text.indexOf(blockStart);
    const qsizetype end = start < 0 ? -1 : text.indexOf(blockEnd, start);
    if (end >= 0) {
        const qsizetype inside = start + blockStart.size();
        static const QRegularExpression declaration(uR"((--[\w-]+)\s*:\s*([^;{}]+);)"_s);
        for (const auto &match : declaration.globalMatch(text.sliced(inside, end - inside))) {
            variables.insert(match.captured(1), match.captured(2).trimmed());
        }
        text.remove(start, end + blockEnd.size() - start);
    }
    for (const auto &[name, value] : changes.asKeyValueRange()) {
        if (value.isEmpty()) {
            variables.remove(name);
        } else {
            variables.insert(name, value);
        }
    }
    if (variables.isEmpty()) {
        return text;
    }
    if (!text.isEmpty() && !text.endsWith(u'\n')) {
        text += u'\n';
    }
    text += blockStart;
    for (const auto &[name, value] : variables.asKeyValueRange()) {
        text += u"  %1: %2;\n"_s.arg(name, value);
    }
    return text + blockEnd;
}

UserStyle::UserStyle(QString file, QObject *parent) : QObject(parent), m_file(std::move(file))
{
    m_writer.setMaxThreadCount(1);
    m_saveTimer.setSingleShot(true);
    m_saveTimer.setInterval(saveDelay);
    connect(&m_saveTimer, &QTimer::timeout, this, &UserStyle::save);
}

UserStyle::~UserStyle()
{
    if (m_saveTimer.isActive()) {
        save();
    }
    m_writer.waitForDone();
}

void UserStyle::setVariable(const QString &name, const QString &value)
{
    if (const auto known = m_changes.constFind(name); known != m_changes.cend() && *known == value) {
        return;
    }
    m_changes.insert(name, value);
    m_saveTimer.start();
    Q_EMIT changed();
}

void UserStyle::save()
{
    m_saveTimer.stop();
    m_writer.start([file = m_file, changes = m_changes] { saveInto(file, changes); });
}

} // namespace ao::app

#include "moc_userstyle.cpp"
