// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "config/settings.h"
#include "ui/request.h"
#include "ui/theme.h"

#include <QKeyCombination>
#include <QKeyEvent>
#include <QList>
#include <QObject>
#include <QPointF>
#include <QString>
#include <QTimer>

#include <functional>
#include <optional>

namespace ao::app {

// Keys that the player has given something to do. They work in every window and while the player writes.
class Hotkeys : public QObject
{
    Q_OBJECT

public:
    struct Action
    {
        // Written like in the on-click of a theme.
        QString id;
        QString title;
        // What the player has to write for it; empty when nothing.
        QString hint;
    };
    // One action of a hotkey. The steps run one after the other.
    struct Step
    {
        QString action;
        QString text;
        bool operator==(const Step &) const = default;
    };
    struct Hotkey
    {
        // Qt::Key_unknown for none.
        QKeyCombination keys{Qt::Key_unknown};
        QList<Step> steps;
        // Of its button in the courtroom; empty for none.
        QString name = {};
        // Where the player has put the button, in percent of the room that it has.
        std::optional<QPointF> place = std::nullopt;
    };
    static constexpr qsizetype mostHotkeys = 100;
    static constexpr qsizetype mostSteps = 20;
    static constexpr qsizetype longestName = 40;

    explicit Hotkeys(config::Settings &settings);
    Q_DISABLE_COPY_MOVE(Hotkeys)
    ~Hotkeys() override;

    // Everything that a step can do, with the panels of the theme.
    [[nodiscard]] static QList<Action> actions(const QList<ui::PanelInfo> &panels);
    [[nodiscard]] QList<Hotkey> list() const;
    // The keys as a text for the player; empty for no keys.
    [[nodiscard]] static QString textOf(QKeyCombination keys);

    // Asks for its key at once.
    void add();
    void remove(qsizetype hotkey);
    // The next key belongs to it, instead of doing something. Escape leaves everything as it is.
    void change(qsizetype hotkey);
    void stopChanging();
    [[nodiscard]] std::optional<qsizetype> changing() const { return m_changing; }
    // The key that was pressed for it is needed for writing.
    [[nodiscard]] bool wasRefused() const { return m_wasRefused; }

    void addStep(qsizetype hotkey);
    void removeStep(qsizetype hotkey, qsizetype step);
    void moveStepUp(qsizetype hotkey, qsizetype step);
    void setAction(qsizetype hotkey, qsizetype step, const QString &action);
    void setText(qsizetype hotkey, qsizetype step, const QString &text);

    void setName(qsizetype hotkey, const QString &name);
    // Nothing for the place that it has at first.
    void setPlace(qsizetype hotkey, std::optional<QPointF> place);

    // Again from the start, if it still runs.
    void run(qsizetype hotkey);
    // What is left of the one that runs is not done.
    void stop();

Q_SIGNALS:
    void changed();
    void requested(const ao::ui::Request &request);

protected:
    bool eventFilter(QObject *watched, QEvent *event) override;

private:
    void assignKey(const QKeyEvent &event);
    void save(const QList<Hotkey> &hotkeys);
    // Only when there is such a step.
    void changeSteps(qsizetype hotkey, qsizetype step, const std::function<void(QList<Step> &)> &change);
    void goOn();

    config::Settings &m_settings;
    std::optional<qsizetype> m_changing;
    bool m_wasRefused = false;
    QList<Step> m_left;
    QTimer m_wait;
};

} // namespace ao::app
