#pragma once

#include "config/settings.h"

#include <QByteArray>
#include <QHash>
#include <QList>
#include <QObject>
#include <QSet>
#include <QString>
#include <QStringList>

namespace ao::app {

// The fonts that the player can choose: those of the system, and as in AO2-Client those in "fonts" next to the program
// and in their folders and packages.
class Fonts : public QObject
{
    Q_OBJECT

public:
    // Reads the files in the background.
    Fonts(config::Settings &settings, QString folder, QString packagesFolder);
    Q_DISABLE_COPY_MOVE(Fonts)
    ~Fonts() override;

    // The families from files, and then those of the system, each by name.
    [[nodiscard]] QStringList own() const;
    [[nodiscard]] QStringList ofSystem() const;
    // What the player has chosen, for ui::Screen::setVariables().
    [[nodiscard]] QHash<QString, QString> variables() const;

Q_SIGNALS:
    void changed();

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
    QStringList m_own;
};

} // namespace ao::app
