// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/pathdialog.h"

#include <QFileInfo>
#include <QUrl>
#include <qpa/qplatformdialoghelper.h>
#include <qpa/qplatformtheme.h>

#include <private/qguiapplication_p.h>
#include <utility>

namespace ao::app {

PathDialog::PathDialog(QObject *parent, Kind kind, QString fileFilter)
    : QObject(parent), m_kind(kind), m_fileFilter(std::move(fileFilter))
{
}

PathDialog::~PathDialog() = default;

bool PathDialog::isAvailable()
{
    const QPlatformTheme *system = QGuiApplicationPrivate::platformTheme();
    return system != nullptr && system->usePlatformNativeDialog(QPlatformTheme::FileDialog);
}

void PathDialog::open(QWindow *window, const QString &proposal)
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
        if (m_kind == Kind::Folder) {
            options->setFileMode(QFileDialogOptions::Directory);
            options->setOption(QFileDialogOptions::ShowDirsOnly);
        } else {
            const bool isNew = m_kind == Kind::NewFile;
            options->setFileMode(isNew ? QFileDialogOptions::AnyFile : QFileDialogOptions::ExistingFile);
            options->setAcceptMode(isNew ? QFileDialogOptions::AcceptSave : QFileDialogOptions::AcceptOpen);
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
    if (!proposal.isEmpty()) {
        const QFileInfo file(proposal);
        m_dialog->setDirectory(QUrl::fromLocalFile(file.absolutePath()));
        m_dialog->selectFile(QUrl::fromLocalFile(file.absoluteFilePath()));
    }
    m_dialog->show(Qt::Dialog, Qt::WindowModal, window);
}

} // namespace ao::app

#include "moc_pathdialog.cpp"
