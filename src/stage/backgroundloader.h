// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "courtroom/assetaddresses.h"
#include "courtroom/backgroundfile.h"
#include "courtroom/picturescaling.h"
#include "stage/sprites.h"
#include "viewport/layer.h"

#include <QSizeF>
#include <QString>

#include <optional>

namespace ao::stage {

// What a position of a background looks like.
struct BackgroundView
{
    courtroom::BackgroundFile file;
    QString position;
    SpritePointer picture;
    // Set once the picture is found, because the picture decides which desk belongs to it.
    SpritePointer desk{}; // NOLINT(readability-redundant-member-init)
};

// The background of the area, for everything that shows a part of it.
class BackgroundLoader
{
public:
    explicit BackgroundLoader(Sprites &sprites) : m_sprites(sprites) { }
    Q_DISABLE_COPY_MOVE(BackgroundLoader)
    ~BackgroundLoader() = default;

    [[nodiscard]] const courtroom::AssetAddresses &assets() const { return m_assets; }
    void setAssets(const courtroom::AssetAddresses &assets) { m_assets = assets; }
    [[nodiscard]] const QString &name() const { return m_name; }
    // Its file is on its way.
    void setName(const QString &name);
    [[nodiscard]] const std::optional<courtroom::BackgroundFile> &file() const { return m_file; }
    void setFile(const courtroom::BackgroundFile &file) { m_file = file; }

    // Asks for its picture. Nothing while the file is on its way.
    [[nodiscard]] std::optional<BackgroundView> at(const QString &position) const;
    // Whether there is something to show, or nothing to wait for. False while the desk may still come.
    [[nodiscard]] bool isReady(BackgroundView &place) const;

private:
    Sprites &m_sprites;
    courtroom::AssetAddresses m_assets;
    QString m_name;
    std::optional<courtroom::BackgroundFile> m_file = courtroom::BackgroundFile();
};

// How far a wide picture is moved so that the position is in the middle, as a share of the stage.
[[nodiscard]] double shiftFor(const BackgroundView &place, const QString &position, QSizeF stage);

// The picture or the desk of a place.
[[nodiscard]] viewport::Layer layerOf(const BackgroundView &place, const SpritePointer &picture, QSizeF stage,
                                      courtroom::PictureScaling usualScaling);

} // namespace ao::stage
