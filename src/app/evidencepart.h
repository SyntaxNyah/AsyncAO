// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "app/courtroompart.h"
#include "app/searchtext.h"

#include <QString>
#include <QTimer>

#include <optional>

namespace ao::app {

// The evidence of the area or of the player: looking at it, presenting and changing it, and picking pictures for it.
class EvidencePart : public CourtroomPart
{
    Q_OBJECT

public:
    EvidencePart(ui::Screen &screen, Courtroom &courtroom, QObject *page);

    void addTo(ui::Model &model) const override;
    // Of a picture that the page asks for. The one of the open piece has a name that does not say what is typed.
    [[nodiscard]] QString addressOf(const QString &picture) const;

private:
    void handleInput();
    void handleWriting();
    void handlePictures();
    void handleFiles();
    void show(const std::optional<qsizetype> &looked);
    void updateDraftPicture();
    [[nodiscard]] QString pictureOf(const QString &image) const;
    [[nodiscard]] QString draftPicture() const;
    void addPictures(ui::Model &model) const;

    // The one under the mouse, which is shown instead of the chosen one.
    std::optional<qsizetype> m_looked;
    // The name of the open piece's picture. It follows what is typed after a pause, as every name is searched for.
    QString m_draftPicture;
    QTimer m_typed;
    bool m_picksPicture = false;
    SearchText m_search{m_handlers, m_screen, QStringLiteral("evidence"), this};
    // Saving the player's own evidence under a name, and loading it.
    bool m_showsFiles = false;
    QString m_fileName;
    // The one that could not be read or written.
    QString m_failedFile;
};

} // namespace ao::app
