#include "config/settings.h"

#include "config/damagedfile.h"
#include "config/jsonformat.h"

#include <QEvent>
#include <QLoggingCategory>

#include <chrono>

namespace ao::config {

using namespace Qt::StringLiterals;

namespace {

Q_STATIC_LOGGING_CATEGORY(lcSettings, "ao.config", QtInfoMsg)

// Moving a slider changes a setting many times, but is only worth one file.
constexpr std::chrono::milliseconds saveDelay{500};

// QSettings would write over a file it cannot read.
QString withDamagedFileKept(const QString &file)
{
    if (QSettings(file, jsonFormat()).status() == QSettings::FormatError) {
        const QString kept = keepDamagedFile(file);
        qCWarning(lcSettings).noquote() << "the settings in" << file << "are damaged and start over; the old file"
                                        << (kept.isEmpty() ? u"could not be kept"_s : u"is now "_s + kept);
    }
    return file;
}

// All QSettings for one file share their values in this program, so this one has everything to save.
void saveFile(const QString &file)
{
    QSettings settings(file, jsonFormat());
    settings.sync();
    if (settings.status() != QSettings::NoError) {
        qCWarning(lcSettings).noquote() << "the settings could not be saved to" << file;
    }
}

} // namespace

bool Settings::Store::event(QEvent *event)
{
    return event->type() == QEvent::UpdateRequest || QSettings::event(event);
}

Settings::Settings(const QString &file, QObject *parent)
    : QObject(parent), m_store(withDamagedFileKept(file), jsonFormat())
{
    // One thread, so that two saves never wait for each other.
    m_writer.setMaxThreadCount(1);
    m_saveTimer.setSingleShot(true);
    m_saveTimer.setInterval(saveDelay);
    connect(&m_saveTimer, &QTimer::timeout, this, &Settings::save);
}

Settings::~Settings()
{
    if (m_saveTimer.isActive()) {
        save();
    }
    m_writer.waitForDone();
}

QVariant Settings::value(const QString &key) const
{
    const auto declaration = m_declarations.constFind(key);
    if (declaration == m_declarations.cend()) {
        qCWarning(lcSettings) << "there is no setting" << key;
        return {};
    }
    const QVariant stored = m_store.value(key);
    if (!stored.isValid()) {
        return declaration->defaultValue;
    }
    const auto usable = values::fitted(stored, declaration->defaultValue.metaType(), declaration->check);
    if (!usable) {
        qCWarning(lcSettings) << "the setting" << key << "cannot be" << stored << "so the default is used";
    }
    return usable.value_or(declaration->defaultValue);
}

void Settings::setValue(const QString &key, const QVariant &value)
{
    const auto declaration = m_declarations.constFind(key);
    const auto usable = declaration != m_declarations.cend()
        ? values::fitted(value, declaration->defaultValue.metaType(), declaration->check)
        : std::nullopt;
    if (!usable) {
        qCWarning(lcSettings) << "the setting" << key << "cannot be" << value;
        return;
    }
    if (*usable == this->value(key)) {
        return;
    }
    // Later versions can improve a default for everyone who never touched the setting.
    if (*usable == declaration->defaultValue) {
        m_store.remove(key);
    } else {
        const bool isEnum = usable->metaType().flags().testFlag(QMetaType::IsEnumeration);
        m_store.setValue(key, isEnum ? usable->toString() : *usable);
    }
    m_saveTimer.start();
    Q_EMIT valueChanged(key);
}

void Settings::declare(const QString &key, const Declaration &declaration)
{
    Q_ASSERT_X(!m_declarations.contains(key), "Settings", "two settings have the same key");
    m_declarations.insert(key, declaration);
}

void Settings::save()
{
    m_saveTimer.stop();
    m_writer.start([file = m_store.fileName()] { saveFile(file); });
}

} // namespace ao::config

#include "moc_settings.cpp"
