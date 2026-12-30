// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "app/courtroompart.h"
#include "app/pairpreview.h"
#include "app/searchtext.h"

#include <QList>
#include <QString>
#include <QStringList>
#include <QUrl>

#include <optional>

namespace ao::app {

// Who stands next to the player, and where both of them stand.
class PairPart : public CourtroomPart
{
    Q_OBJECT

public:
    PairPart(ui::Screen &screen, Courtroom &courtroom, QObject *page);

    void addTo(ui::Model &model) const override;

Q_SIGNALS:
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

    PairPreview m_preview{m_screen, m_courtroom, this};
    SearchText m_search{m_handlers, m_screen, QStringLiteral("pairing"), this};
    // Every character by name, made once for each list of the server.
    QList<ui::Model::Entry> m_sorted;
    QStringList m_characters;
    QUrl m_assetBase;
    QList<ui::Model::Entry> m_shown;
    View m_view;
};

} // namespace ao::app
