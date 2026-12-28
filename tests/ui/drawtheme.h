// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "ui/screen.h"
#include "ui/theme.h"

#include <QColor>
#include <QFile>
#include <QImage>
#include <QQuickWindow>
#include <QTemporaryDir>

// What the tests that look at pixels share.
constexpr QSize pictureSize(100, 100);

inline bool isClose(const QColor &a, const QColor &b)
{
    // Graphics cards round differently.
    constexpr int tolerance = 3;
    return std::abs(a.red() - b.red()) <= tolerance && std::abs(a.green() - b.green()) <= tolerance
        && std::abs(a.blue() - b.blue()) <= tolerance;
}

// Draws a small theme with a blue page. It has half.png, which is red and half as wide as the page, and pixels.png,
// which is a red pixel left of a green one.
inline QImage draw(const QString &css, const QString &markup)
{
    using namespace Qt::StringLiterals;
    using namespace ao::ui;
    const QTemporaryDir folder;
    const auto write = [&folder](const QString &name, const QString &text) {
        QFile file(folder.filePath(name));
        return file.open(QIODevice::WriteOnly) && file.write(text.toUtf8()) > 0;
    };
    const QString page = u"screen { display: block; background-color: #0000ff; }"
                         ".box { position: absolute; left: 0; top: 0; width: 100px; height: 100px; }"_s;
    const QString layout = u"<html><head><link rel=\"stylesheet\" href=\"style.css\"></head><body>"
                           "<screen name=\"test\">%1</screen></body></html>"_s;
    QImage half(pictureSize.width() / 2, pictureSize.height(), QImage::Format_RGB32);
    half.fill(Qt::red);
    QImage pixels(2, 1, QImage::Format_RGB32);
    pixels.setPixelColor(0, 0, Qt::red);
    pixels.setPixelColor(1, 0, Qt::green);
    if (!write(u"style.css"_s, page + css) || !write(u"layout.html"_s, layout.arg(markup))
        || !half.save(folder.filePath(u"half.png"_s)) || !pixels.save(folder.filePath(u"pixels.png"_s))) {
        return {};
    }

    const LoadedTheme theme = loadTheme(folder.path());
    if (!theme) {
        qWarning() << theme.error().file << theme.error().line << theme.error().message;
        return {};
    }

    QQuickWindow window;
    window.resize(pictureSize);
    Screen screen(*theme, u"test"_s, {}, window.contentItem());
    screen.setSize(pictureSize);
    return window.grabWindow().scaled(pictureSize);
}
