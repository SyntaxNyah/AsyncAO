#pragma once

#include "app/courtroom.h"
#include "app/handlers.h"
#include "app/pairpreview.h"
#include "ui/screen.h"

#include <QList>
#include <QObject>
#include <QString>
#include <QStringList>
#include <QUrl>

#include <optional>

namespace ao::app {

// Who stands next to the player, and where both of them stand.
class PairPanel : public QObject
{
    Q_OBJECT

public:
    PairPanel(ui::Screen &screen, Courtroom &courtroom, QObject *page);
    Q_DISABLE_COPY_MOVE(PairPanel)
    ~PairPanel() override;

    // Adds what this part of the page shows.
    void addTo(ui::Model &model) const;

Q_SIGNALS:
    void changed();
    void playerChosen(int player);

private:
    // What the list shown depends on, apart from the characters themselves.
    struct View
    {
        std::optional<int> partner;
        std::optional<int> own;
        QString search;

        bool operator==(const View &) const = default;
    };

    void handleInput();
    // Servers with pair groups pair players, the others characters.
    [[nodiscard]] bool pairsPlayers() const;
    // False when the list stays as it is.
    bool updateList();
    bool updateCharacters();
    bool updatePlayers();
    void sortCharacters();

    ui::Screen &m_screen;
    Courtroom &m_courtroom;
    Handlers m_handlers{m_screen, this};
    PairPreview m_preview{m_screen, m_courtroom, this};
    QString m_search;
    // Every character by name, made once for each list of the server.
    QList<ui::Model::Entry> m_sorted;
    QStringList m_characters;
    QUrl m_assetBase;
    QList<ui::Model::Entry> m_shown;
    View m_view;
};

} // namespace ao::app
