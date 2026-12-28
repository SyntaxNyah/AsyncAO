// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "app/demoplayer.h"
#include "demo/demofile.h"
#include "demo/scriptchanges.h"

#include <QObject>
#include <QString>
#include <QUndoStack>

#include <functional>
#include <memory>
#include <optional>

namespace ao::app {

// Changes the demo that plays: the words of a line, the pause before it, its place among the others, and which lines
// there are. The file stays as it is until the player saves.
class DemoEditor : public QObject
{
    Q_OBJECT

public:
    // What the player writes about the line.
    struct Form
    {
        demo::Words words;
        // In seconds, since the line before.
        QString pause;

        bool operator==(const Form &) const = default;
    };

    // The path is that of the demo.
    DemoEditor(QString path, std::shared_ptr<DemoPlayer> player);
    Q_DISABLE_COPY_MOVE(DemoEditor)
    ~DemoEditor() override;

    [[nodiscard]] bool isOpen() const { return m_isOpen; }
    // What was changed stays either way.
    void setOpen(bool isOpen);

    // Of the line that the demo is at; nothing before the first one.
    [[nodiscard]] const std::optional<Form> &form() const { return m_form; }
    [[nodiscard]] bool isPausePossible() const;
    void setName(const QString &name);
    void setText(const QString &text);
    void setPause(const QString &seconds);
    // The demo gets what the form has. This also happens when the player goes to another line.
    void apply();

    // It changes places with the line before (-1) or after it (1). The pauses stay where they are.
    [[nodiscard]] bool canMove(int steps) const;
    void move(int steps);

    // It goes, with the pause before it. One line always stays.
    [[nodiscard]] bool canRemove() const { return canMove(-1) || canMove(1); }
    void remove();
    // These read the whole demo in the background. Then everything before the line is gone,
    void removeEarlier();
    // or everything behind it,
    void removeLater();
    // or the out-of-character chat.
    [[nodiscard]] bool canRemoveOoc() const;
    void removeOoc();
    // The name in the form goes to every line that shows the same one as this line did.
    [[nodiscard]] bool isNameChanged() const;
    void renameEverywhere();

    [[nodiscard]] bool canUndo() const { return isFormChanged() || m_changes.canUndo(); }
    [[nodiscard]] bool canRedo() const { return !isFormChanged() && m_changes.canRedo(); }
    void undo();
    void redo();

    [[nodiscard]] bool isUnsaved() const { return isFormChanged() || !m_changes.isClean(); }
    // Beside the demo, and never in the place of another file.
    [[nodiscard]] QString usualFile() const;
    // Writes in the background. If the player wants to leave, that happens afterwards.
    void save(const QString &file);
    // The last one that was saved.
    [[nodiscard]] const QString &savedFile() const { return m_savedFile; }
    // Why something did not work.
    [[nodiscard]] const QString &problem() const { return m_problem; }

    // Runs this at once if nothing gets lost, otherwise when the player has decided so. That is a moment after their
    // answer, because the page it comes from can go with it.
    void askBeforeLeaving(const std::function<void()> &go);
    // The player has yet to decide.
    [[nodiscard]] bool isLeaving() const { return m_go != nullptr && isUnsaved(); }
    void stay();
    // Leaves without saving.
    void discard();

Q_SIGNALS:
    void changed();

private:
    class Change;

    [[nodiscard]] bool isFormChanged() const { return m_form != m_formBefore; }
    // The form is about the line that the demo is at.
    void onRecordChanged();
    void load();
    void write(const Form &form);
    void push(const demo::Records &changed, qsizetype next);
    // The line is at the nearest one that is left. Without any, nothing happens.
    void push(const demo::Records &changed);
    void changeMany(const std::function<demo::Records(const demo::Script &)> &find);

    QString m_path;
    std::shared_ptr<DemoPlayer> m_player;
    QUndoStack m_changes;
    bool m_isOpen = false;
    // What the form is about.
    std::optional<qsizetype> m_record;
    std::optional<Form> m_form;
    // The form without the changes that are not applied yet.
    std::optional<Form> m_formBefore;
    // What the player wanted to do when something was not saved.
    std::function<void()> m_go;
    QString m_savedFile;
    QString m_problem;
};

} // namespace ao::app
