// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include <QObject>
#include <QString>
#include <QWindow>

#include <memory>

class QPlatformFileDialogHelper;

namespace ao::app {

// The system's own dialog to choose a folder, a file, or where to save one. Qt only offers it with widgets or QML,
// which nothing else here needs.
class PathDialog : public QObject
{
    Q_OBJECT

public:
    enum class Kind { Folder, File, NewFile };

    // For files the filter says which, as "Demos (*.demo)".
    explicit PathDialog(QObject *parent, Kind kind = Kind::Folder, QString fileFilter = {});
    Q_DISABLE_COPY_MOVE(PathDialog)
    ~PathDialog() override;

    // Not every system has one.
    [[nodiscard]] static bool isAvailable();
    // For a new file, the place and name that it has unless the player chooses others.
    void open(QWindow *window, const QString &proposal = {});

Q_SIGNALS:
    void chosen(const QString &path);

private:
    Kind m_kind;
    QString m_fileFilter;
    std::unique_ptr<QPlatformFileDialogHelper> m_dialog;
};

} // namespace ao::app
