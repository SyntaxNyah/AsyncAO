#pragma once

#include "config/settings.h"
#include "passwords/passwordstore.h"
#include "ui/theme.h"

#include <QFutureWatcher>
#include <QQuickWindow>

namespace ao::app {

// The application's window. It opens once its theme is loaded, so nothing pops in later.
class MainWindow : public QQuickWindow
{
    Q_OBJECT

public:
    MainWindow(config::Settings &settings, passwords::PasswordStore &passwords);

    // Shows the screen of that name from the theme in the folder.
    void open(const QString &themeFolder, const QString &screenName);

protected:
    void resizeEvent(QResizeEvent *event) override;

private Q_SLOTS:
    void showLoadedTheme();
    void runAction(const QString &action);

private:
    config::Settings &m_settings;
    passwords::PasswordStore &m_passwords;
    QString m_screenName;
    QFutureWatcher<ui::LoadedTheme> m_loading;
    QQuickItem *m_screen = nullptr;
};

} // namespace ao::app
