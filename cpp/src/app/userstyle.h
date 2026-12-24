#pragma once

#include <QHash>
#include <QObject>
#include <QString>
#include <QThreadPool>
#include <QTimer>

namespace ao::app {

// The style sheet with new values for the variables that AsyncAO writes. They have a block of their own at its end, and
// everything else in it is the player's and stays as it is. An empty value takes a variable out.
[[nodiscard]] QString withSavedVariables(const QString &css, const QHash<QString, QString> &changes);

// The player's own style sheet for a theme, user.css, where the sizes go that they give to the parts of a screen by
// dragging. The theme reads it when it is loaded. Until then this knows what has changed since.
class UserStyle : public QObject
{
    Q_OBJECT

public:
    explicit UserStyle(QString file, QObject *parent = nullptr);
    Q_DISABLE_COPY_MOVE(UserStyle)
    // Waits until everything is saved.
    ~UserStyle() override;

    [[nodiscard]] const QString &file() const { return m_file; }

    // For ui::Screen::setVariables().
    [[nodiscard]] const QHash<QString, QString> &changes() const { return m_changes; }
    // An empty value is the theme's own again.
    void setVariable(const QString &name, const QString &value);

Q_SIGNALS:
    void changed();

private:
    void save();

    QString m_file;
    QHash<QString, QString> m_changes;
    QTimer m_saveTimer;
    // One thread, so that the last save is the last to be written.
    QThreadPool m_writer;
};

} // namespace ao::app
