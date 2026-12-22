#include "config/settings.h"

#include <QFile>
#include <QJsonDocument>
#include <QJsonParseError>
#include <QLoggingCategory>
#include <QSaveFile>
#include <QtConcurrentRun>

#include <chrono>
#include <utility>

namespace ao::config {

using namespace Qt::StringLiterals;

namespace {

Q_STATIC_LOGGING_CATEGORY(lcSettings, "ao.config", QtInfoMsg)

// Moving a slider changes a setting many times, but is only worth one file.
constexpr std::chrono::milliseconds saveDelay{500};

void write(const QString &path, const QByteArray &content)
{
    // It replaces the old file only once the new one is complete.
    QSaveFile file(path);
    if (!file.open(QIODevice::WriteOnly) || file.write(content) != content.size() || !file.commit()) {
        qCWarning(lcSettings).noquote() << "the settings could not be saved to" << path << ':' << file.errorString();
    }
}

// The first free name, so that no earlier backup is lost.
QString backupName(const QString &file)
{
    int number = 1;
    while (QFile::exists(u"%1.broken%2"_s.arg(file).arg(number))) {
        ++number;
    }
    return u"%1.broken%2"_s.arg(file).arg(number);
}

} // namespace

Settings::Settings(QString file, QObject *parent) : QObject(parent), m_file(std::move(file))
{
    m_writer.setMaxThreadCount(1);
    m_saveTimer.setSingleShot(true);
    m_saveTimer.setInterval(saveDelay);
    connect(&m_saveTimer, &QTimer::timeout, this, &Settings::save);
    load();
}

Settings::~Settings()
{
    if (m_saveTimer.isActive()) {
        save();
    }
    m_writer.waitForDone();
}

void Settings::load()
{
    QFile file(m_file);
    if (!file.exists()) {
        return;
    }
    if (!file.open(QIODevice::ReadOnly)) {
        m_canSave = false;
        qCWarning(lcSettings).noquote() << "the settings in" << m_file
                                        << "cannot be read, so changes will not be saved:" << file.errorString();
        return;
    }
    QJsonParseError error;
    const QJsonDocument document = QJsonDocument::fromJson(file.readAll(), &error);
    file.close();
    if (document.isObject()) {
        m_changed = document.object();
        return;
    }
    const QString backup = backupName(m_file);
    m_canSave = QFile::rename(m_file, backup);
    qCWarning(lcSettings).noquote() << "the settings in" << m_file << "are damaged and start over; the old file is"
                                    << (m_canSave ? backup : m_file) << ':' << error.errorString();
}

void Settings::store(QLatin1StringView name, const QJsonValue &value)
{
    if (m_changed.value(name) == value) {
        return;
    }
    if (value.isUndefined()) {
        m_changed.remove(name);
    } else {
        m_changed.insert(name, value);
    }
    if (m_canSave) {
        m_saveTimer.start();
    }
    Q_EMIT changed(name);
}

void Settings::save()
{
    m_saveTimer.stop();
    m_writer.start([path = m_file, content = QJsonDocument(m_changed).toJson()] { write(path, content); });
}

void Settings::warnAboutValue(QLatin1StringView name)
{
    qCWarning(lcSettings) << "the setting" << name << "has a value that cannot be read; the default is used";
}

} // namespace ao::config

#include "moc_settings.cpp"
