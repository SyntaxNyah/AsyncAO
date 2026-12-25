#include "app/pathdialog.h"

#include <QUrl>
#include <qpa/qplatformdialoghelper.h>
#include <qpa/qplatformtheme.h>

#include <private/qguiapplication_p.h>
#include <utility>

namespace ao::app {

PathDialog::PathDialog(QObject *parent, QString fileFilter) : QObject(parent), m_fileFilter(std::move(fileFilter)) { }

PathDialog::~PathDialog() = default;

bool PathDialog::isAvailable()
{
    const QPlatformTheme *system = QGuiApplicationPrivate::platformTheme();
    return system != nullptr && system->usePlatformNativeDialog(QPlatformTheme::FileDialog);
}

void PathDialog::open(QWindow *window)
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
        if (m_fileFilter.isEmpty()) {
            options->setFileMode(QFileDialogOptions::Directory);
            options->setOption(QFileDialogOptions::ShowDirsOnly);
        } else {
            options->setFileMode(QFileDialogOptions::ExistingFile);
            options->setNameFilters({m_fileFilter});
        }
        m_dialog->setOptions(options);
        connect(m_dialog.get(), &QPlatformDialogHelper::accept, this, [this] {
            const QList<QUrl> paths = m_dialog->selectedFiles();
            m_dialog->hide();
            if (!paths.isEmpty() && paths.constFirst().isLocalFile()) {
                Q_EMIT chosen(paths.constFirst().toLocalFile());
            }
        });
        connect(m_dialog.get(), &QPlatformDialogHelper::reject, this, [this] { m_dialog->hide(); });
    }
    m_dialog->show(Qt::Dialog, Qt::WindowModal, window);
}

} // namespace ao::app

#include "moc_pathdialog.cpp"
