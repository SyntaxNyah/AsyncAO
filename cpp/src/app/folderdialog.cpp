#include "app/folderdialog.h"

#include <QUrl>
#include <qpa/qplatformdialoghelper.h>
#include <qpa/qplatformtheme.h>

#include <private/qguiapplication_p.h>

namespace ao::app {

FolderDialog::FolderDialog(QObject *parent) : QObject(parent) { }

FolderDialog::~FolderDialog() = default;

bool FolderDialog::isAvailable()
{
    const QPlatformTheme *system = QGuiApplicationPrivate::platformTheme();
    return system != nullptr && system->usePlatformNativeDialog(QPlatformTheme::FileDialog);
}

void FolderDialog::open(QWindow *window)
{
    if (!isAvailable()) {
        return;
    }
    if (m_dialog == nullptr) {
        m_dialog.reset(static_cast<QPlatformFileDialogHelper *>(
            QGuiApplicationPrivate::platformTheme()->createPlatformDialogHelper(QPlatformTheme::FileDialog)));
        if (m_dialog == nullptr) {
            return;
        }
        const QSharedPointer<QFileDialogOptions> options = QFileDialogOptions::create();
        options->setFileMode(QFileDialogOptions::Directory);
        options->setOption(QFileDialogOptions::ShowDirsOnly);
        m_dialog->setOptions(options);
        connect(m_dialog.get(), &QPlatformDialogHelper::accept, this, [this] {
            const QList<QUrl> folders = m_dialog->selectedFiles();
            m_dialog->hide();
            if (!folders.isEmpty() && folders.constFirst().isLocalFile()) {
                Q_EMIT chosen(folders.constFirst().toLocalFile());
            }
        });
        connect(m_dialog.get(), &QPlatformDialogHelper::reject, this, [this] { m_dialog->hide(); });
    }
    m_dialog->show(Qt::Dialog, Qt::WindowModal, window);
}

} // namespace ao::app

#include "moc_folderdialog.cpp"
