#pragma once

#include "config/settings.h"

#include <QKeyCombination>
#include <QKeyEvent>
#include <QObject>
#include <QString>

#include <array>

namespace ao::app {

// Keys that do what a click in the theme does, in every window and while the player writes.
class Hotkeys : public QObject
{
    Q_OBJECT

public:
    struct Hotkey
    {
        QLatin1StringView name;
        // As in an on-click of a theme.
        QLatin1StringView action;
        QLatin1StringView usualKey;
    };
    static const std::array<Hotkey, 15> all;

    explicit Hotkeys(config::Settings &settings);
    Q_DISABLE_COPY_MOVE(Hotkeys)
    ~Hotkeys() override;

    // For the player to read; empty for none.
    [[nodiscard]] QString keyOf(const QString &name) const;
    // The next key belongs to it, instead of doing something. Escape leaves everything as it is.
    void change(const QString &name);
    [[nodiscard]] const QString &changing() const { return m_changing; }
    void clear(const QString &name);
    void reset();

Q_SIGNALS:
    void changed();
    void pressed(const QString &action);

protected:
    bool eventFilter(QObject *watched, QEvent *event) override;

private:
    [[nodiscard]] QKeyCombination keysOf(const Hotkey &hotkey) const;
    void take(const QKeyEvent &event);
    void save(const QString &name, QKeyCombination keys);

    config::Settings &m_settings;
    // Its name; empty while no key is asked for.
    QString m_changing;
};

} // namespace ao::app
