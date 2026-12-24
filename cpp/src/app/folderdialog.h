#pragma once

#include <QObject>
#include <QString>
#include <QWindow>

#include <memory>

class QPlatformFileDialogHelper;

namespace ao::app {

// The system's own dialog to choose a folder. Qt only offers it with widgets or QML, which nothing else here needs.
class FolderDialog : public QObject
{
    Q_OBJECT

public:
    explicit FolderDialog(QObject *parent = nullptr);
    Q_DISABLE_COPY_MOVE(FolderDialog)
    ~FolderDialog() override;

    // Not every system has one.
    [[nodiscard]] static bool isAvailable();
    void open(QWindow *window);

Q_SIGNALS:
    void chosen(const QString &folder);

private:
    std::unique_ptr<QPlatformFileDialogHelper> m_dialog;
};

} // namespace ao::app
