#pragma once

#include "app/courtroom.h"
#include "app/handlers.h"
#include "ui/screen.h"

#include <QObject>
#include <QString>
#include <QTimer>

#include <optional>

namespace ao::app {

// The evidence of the area or of the player: looking at it, presenting and changing it, and picking pictures for it.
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
    void handleWriting();
    void handlePictures();
    void handleFiles();
    void show(const std::optional<qsizetype> &looked);
    void followDraft();
    [[nodiscard]] QString pictureOf(const QString &image) const;
    void addPictures(ui::Model &model) const;

    ui::Screen &m_screen;
    Courtroom &m_courtroom;
    Handlers m_handlers{m_screen, this};
    // The one under the mouse, which is shown instead of the chosen one.
    std::optional<qsizetype> m_looked;
    // The name of the open piece's picture. It follows what is typed after a pause, as every name is searched for.
    QString m_draftPicture;
    QTimer m_typed;
    bool m_picksPicture = false;
    QString m_search;
    // Saving the player's own evidence under a name, and loading it.
    bool m_showsFiles = false;
    QString m_fileName;
    // The one that could not be read or written.
    QString m_failedFile;
};

} // namespace ao::app
