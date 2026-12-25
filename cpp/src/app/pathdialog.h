#pragma once

#include <QObject>
#include <QString>
#include <QWindow>

#include <memory>

class QPlatformFileDialogHelper;

namespace ao::app {

// The system's own dialog to choose a folder or a file. Qt only offers it with widgets or QML, which nothing else here
// needs.
class PathDialog : public QObject
{
    Q_OBJECT

public:
    // For files the filter says which, as "Demos (*.demo)"; without one it is for folders.
    explicit PathDialog(QObject *parent, QString fileFilter = {});
    Q_DISABLE_COPY_MOVE(PathDialog)
    ~PathDialog() override;

    // Not every system has one.
    [[nodiscard]] static bool isAvailable();
    void open(QWindow *window);

Q_SIGNALS:
    void chosen(const QString &path);

private:
    QString m_fileFilter;
    std::unique_ptr<QPlatformFileDialogHelper> m_dialog;
};

} // namespace ao::app
