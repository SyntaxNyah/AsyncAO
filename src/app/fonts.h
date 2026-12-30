// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "config/settings.h"

#include <QByteArray>
#include <QList>
#include <QObject>
#include <QSet>
#include <QString>

namespace ao::app {

// Makes the fonts usable that are in "fonts" next to the program and in the player's folders and packages, as in
// AO2-Client. Chatboxes of characters and themes name them.
class Fonts : public QObject
{
    Q_OBJECT

public:
    // Reads the files in the background.
    Fonts(config::Settings &settings, QString folder, QString packagesFolder);
    Q_DISABLE_COPY_MOVE(Fonts)
    ~Fonts() override;

private:
    struct File
    {
        QString path;
        QByteArray content;
    };

    void look();
    void add(const QList<File> &files);

    config::Settings &m_settings;
    QString m_folder;
    QString m_packagesFolder;
    // They stay until the program ends, even when their folder is taken out.
    QSet<QString> m_files;
};

} // namespace ao::app
