#pragma once

#include "ui/theme.h"

#include <QFutureWatcher>
#include <QQuickWindow>

namespace ao::app {

// The application's window. It opens once its theme is loaded, so nothing pops in later.
class MainWindow : public QQuickWindow
{
    Q_OBJECT

public:
    MainWindow();

    void openWithTheme(const QString &folder);

protected:
    void resizeEvent(QResizeEvent *event) override;

private Q_SLOTS:
    void showLoadedTheme();
    void runAction(const QString &action);

private:
    QFutureWatcher<ui::LoadedTheme> m_loading;
    QQuickItem *m_screen = nullptr;
};

} // namespace ao::app
