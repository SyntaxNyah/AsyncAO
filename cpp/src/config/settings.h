#pragma once

#include "config/jsonvalue.h"
#include "config/setting.h"

#include <QJsonObject>
#include <QObject>
#include <QThreadPool>
#include <QTimer>

#include <concepts>
#include <type_traits>

namespace ao::config {

// What the player has changed. Only the GUI thread reads and writes settings; whatever runs on another thread is
// handed the values it needs.
class Settings : public QObject
{
    Q_OBJECT

public:
    // Reads the file at once, because the first window already depends on it.
    explicit Settings(QString file, QObject *parent = nullptr);
    Q_DISABLE_COPY_MOVE(Settings)
    // Waits until everything is saved.
    ~Settings() override;

    template<typename T> [[nodiscard]] T get(const Setting<T> &setting) const
    {
        const QJsonValue json = m_changed.value(setting.name());
        if (json.isUndefined()) {
            return setting.defaultValue();
        }
        const auto value = JsonValue<T>::read(json);
        if (!value) {
            warnAboutValue(setting.name());
        }
        return value.value_or(setting.defaultValue());
    }

    // The type has to be exactly that of the setting.
    template<typename T, typename Value>
        requires std::same_as<T, std::remove_cvref_t<Value>>
    void set(const Setting<T> &setting, const Value &value)
    {
        // Later versions can improve a default for everyone who never touched the setting.
        const bool isDefault = value == setting.defaultValue();
        store(setting.name(), isDefault ? QJsonValue(QJsonValue::Undefined) : JsonValue<T>::write(value));
    }

Q_SIGNALS:
    // The name of a setting that has a new value.
    void changed(QLatin1StringView name);

private Q_SLOTS:
    void save();

private:
    void load();
    void store(QLatin1StringView name, const QJsonValue &value);
    static void warnAboutValue(QLatin1StringView name);

    QString m_file;
    // By name. Settings of other versions stay in it untouched.
    QJsonObject m_changed;
    // A file that could not be read is not overwritten either.
    bool m_canSave = true;
    QTimer m_saveTimer{this};
    // One thread, so that an older state never overwrites a newer one.
    QThreadPool m_writer;
};

} // namespace ao::config
