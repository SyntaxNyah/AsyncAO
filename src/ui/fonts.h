// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include <QByteArray>
#include <QFont>
#include <QList>
#include <QString>

#include <expected>
#include <memory>

namespace ao::ui {

// One @font-face of a theme. The font is registered under a family name of its own, so that the theme's name for it
// means nothing outside the theme, and it is gone from the program with the last copy of this.
class FontFace
{
public:
    // The text says what is wrong with the font. TrueType and OpenType fonts can be read. Any thread can do this.
    [[nodiscard]] static std::expected<FontFace, QString> read(const QByteArray &font, const QString &name, int weight,
                                                               bool isItalic);
    // Before that, nothing can be written with it. Only in the GUI thread, as Qt tells the application of it. Returns
    // whether Qt can read the font.
    [[nodiscard]] bool registerFont();

    [[nodiscard]] const QString &name() const { return m_name; }
    [[nodiscard]] const QString &family() const;
    [[nodiscard]] int weight() const { return m_weight; }
    [[nodiscard]] bool isItalic() const { return m_isItalic; }

private:
    struct Font;

    std::shared_ptr<Font> m_font;
    QString m_name;
    int m_weight = QFont::Normal;
    bool m_isItalic = false;
};

// Puts the theme's faces in place of their names in the font's families, and asks them only for what they lack.
[[nodiscard]] QFont withFaces(const QFont &font, const QList<FontFace> &faces);

} // namespace ao::ui
