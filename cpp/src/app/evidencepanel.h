#pragma once

#include "app/courtroom.h"
#include "app/handlers.h"
#include "ui/screen.h"

#include <QObject>
#include <QString>

namespace ao::app {

// The evidence of the area: reading, presenting and changing it.
class EvidencePanel : public QObject
{
    Q_OBJECT

public:
    EvidencePanel(ui::Screen &screen, Courtroom &courtroom, QObject *page);
    Q_DISABLE_COPY_MOVE(EvidencePanel)
    ~EvidencePanel() override;

    // Adds what this part of the page shows.
    void addTo(ui::Model &model) const;

Q_SIGNALS:
    void changed();

private:
    void handleInput();
    void handleFiles();
    [[nodiscard]] QString pictureOf(const Evidence::Item &item) const;

    ui::Screen &m_screen;
    Courtroom &m_courtroom;
    Handlers m_handlers{m_screen, this};
    // Saving the player's own evidence under a name, and loading it.
    bool m_showsFiles = false;
    QString m_fileName;
    // The one that could not be read or written.
    QString m_failedFile;
};

} // namespace ao::app
