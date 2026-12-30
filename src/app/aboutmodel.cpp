// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/aboutmodel.h"

#include <QCoreApplication>
#include <QStringView>

#include <algorithm>
#include <initializer_list>

namespace ao::app {

using namespace Qt::StringLiterals;

namespace {

struct Link
{
    QStringView label;
    QStringView url;
};

QList<ui::Model::Entry> entries(std::initializer_list<Link> links)
{
    QList<ui::Model::Entry> list;
    for (const Link &link : links) {
        list.append({{u"label"_s, link.label.toString()}, {u"url"_s, link.url.toString()}});
    }
    return list;
}

} // namespace

ui::Model aboutModel()
{
    ui::Model model;
    model.texts.insert(u"about.version"_s, QCoreApplication::applicationVersion());
    model.lists.insert(
        u"about.links.asyncao"_s,
        entries({
            {.label = u"AsyncAO — source & pull requests (GPL-3.0)", .url = u"https://github.com/SyntaxNyah/AsyncAO"},
        }));
    model.lists.insert(
        u"about.links.ao"_s,
        entries({
            {.label = u"AO2-Client — the original client (GPLv3)",
             .url = u"https://github.com/AttorneyOnline/AO2-Client"},
            {.label = u"DRO-Client — the Danganronpa client (loop-point .ini convention)",
             .url = u"https://github.com/Killing-Fever-Online/DRO-Client"},
            {.label = u"KFO-Client — Killing Fever Online's client (music/loop conventions)",
             .url = u"https://github.com/Killing-Fever-Online/KFO-Client"},
            {.label = u"webAO — AO in the browser (asset URL conventions)",
             .url = u"https://github.com/AttorneyOnline/webAO"},
            {.label = u"AO-SDL — an AO client with SDL2", .url = u"https://github.com/AttorneyOnline/AO-SDL"},
            {.label = u"aceattorneyonline.com — the AO community", .url = u"https://aceattorneyonline.com"},
        }));
    model.lists.insert(u"about.links.art"_s,
                       entries({
                           {.label = u"hlenbchan — Mayo mascot & app icon artist (Instagram)",
                            .url = u"https://www.instagram.com/hlenbchan2"},
                       }));
    model.lists.insert(
        u"about.links.framework"_s,
        entries({
            {.label = u"Qt 6 — windows, text, images, networking & threads (LGPL-3.0)", .url = u"https://www.qt.io"},
            {.label = u"Qt Quick — the scene graph the interface is drawn with (LGPL-3.0)",
             .url = u"https://doc.qt.io/qt-6/qtquick-index.html"},
            {.label = u"Qt Multimedia — sound & music (LGPL-3.0)",
             .url = u"https://doc.qt.io/qt-6/qtmultimedia-index.html"},
            {.label = u"Qt WebSockets — the connection to servers (LGPL-3.0)",
             .url = u"https://doc.qt.io/qt-6/qtwebsockets-index.html"},
        }));
    model.lists.insert(
        u"about.links.libraries"_s,
        entries({
            {.label = u"AO-Underground/aolib — AO2 wire protocol codec, FantaCode + JSON (MIT)",
             .url = u"https://github.com/AO-Underground/aolib"},
            {.label = u"FFmpeg — decodes sound & music for Qt Multimedia (LGPL-2.1)", .url = u"https://ffmpeg.org"},
            {.label = u"QtKeychain — passwords in the system's password store (BSD-3)",
             .url = u"https://github.com/frankosterfeld/qtkeychain"},
            {.label = u"QtApng — animated PNG for Qt, by jurplel (BSD-3)", .url = u"https://github.com/jurplel/QtApng"},
            {.label = u"Inter — the font of the interface, by the Inter Project Authors (SIL OFL 1.1)",
             .url = u"https://rsms.me/inter/"},
            {.label = u"OpenDyslexic — a font that is easier to read for some, by Abbie Gonzalez (SIL OFL 1.1)",
             .url = u"https://opendyslexic.org"},
            {.label = u"LLVM libc++ — the C++ standard library on Windows (Apache-2.0 with LLVM exception)",
             .url = u"https://libcxx.llvm.org"},
        }));
    model.lists.insert(
        u"about.links.qt"_s,
        entries({
            {.label = u"FreeType — font rasterizer (FreeType License)", .url = u"https://freetype.org"},
            {.label = u"HarfBuzz — text shaping (MIT)", .url = u"https://harfbuzz.github.io"},
            {.label = u"libwebp — WebP image codec (BSD-3)", .url = u"https://chromium.googlesource.com/webm/libwebp"},
            {.label = u"libpng / zlib — PNG & deflate (libpng / zlib licences)", .url = u"https://www.libpng.org"},
            {.label = u"libjpeg-turbo — JPEG image codec (IJG / BSD-3)", .url = u"https://libjpeg-turbo.org"},
            {.label = u"PCRE2 — regular expressions (BSD-3)", .url = u"https://www.pcre.org"},
        }));
    return model;
}

bool isAboutLink(const QString &address)
{
    const ui::Model model = aboutModel();
    return std::ranges::any_of(model.lists.cbegin(), model.lists.cend(),
                               [&address](const QList<ui::Model::Entry> &links) {
                                   return std::ranges::any_of(links, [&address](const ui::Model::Entry &link) {
                                       return link.value(u"url"_s) == address;
                                   });
                               });
}

} // namespace ao::app
