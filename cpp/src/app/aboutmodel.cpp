#include "app/aboutmodel.h"

#include <QCoreApplication>
#include <QStringView>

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
    model.texts.insert(u"about.mayo_angle"_s, u"0deg"_s);
    model.lists.insert(
        u"about.links.asyncao"_s,
        entries({
            {.label = u"AsyncAO — source & pull requests (AGPL-3.0)", .url = u"https://github.com/SyntaxNyah/AsyncAO"},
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
            {.label = u"AO-SDL — an SDL2 AO client (thread-model reference)",
             .url = u"https://github.com/AttorneyOnline/AO-SDL"},
            {.label = u"aceattorneyonline.com — the AO community", .url = u"https://aceattorneyonline.com"},
        }));
    model.lists.insert(u"about.links.art"_s,
                       entries({
                           {.label = u"hlenbchan — Mayo mascot & app icon artist (Instagram)",
                            .url = u"https://www.instagram.com/hlenbchan2"},
                       }));
    model.lists.insert(
        u"about.links.go"_s,
        entries({
            {.label = u"coder/websocket — WebSocket client (ISC)", .url = u"https://github.com/coder/websocket"},
            {.label = u"golang.org/x/image — image scaling & codecs (BSD-3)",
             .url = u"https://pkg.go.dev/golang.org/x/image"},
            {.label = u"golang.org/x/sync — concurrency primitives (BSD-3)",
             .url = u"https://pkg.go.dev/golang.org/x/sync"},
            {.label = u"golang.org/x/text — text encoding (BSD-3)", .url = u"https://pkg.go.dev/golang.org/x/text"},
            {.label = u"cespare/xxhash — fast hashing for cache keys (MIT)",
             .url = u"https://github.com/cespare/xxhash"},
            {.label = u"hashicorp/golang-lru — LRU caches (MPL-2.0)",
             .url = u"https://github.com/hashicorp/golang-lru"},
            {.label = u"AO-Underground/aolib (go/v2) — AO2 wire protocol codec, FantaCode + JSON (MIT)",
             .url = u"https://github.com/AO-Underground/aolib"},
            {.label = u"santhosh-tekuri/jsonschema (v6) — JSON Schema validation (Apache-2.0)",
             .url = u"https://github.com/santhosh-tekuri/jsonschema"},
        }));
    model.lists.insert(
        u"about.links.native"_s,
        entries({
            {.label = u"SDL3 and SDL3_ttf — windowing, rendering, text & audio (zlib)",
             .url = u"https://www.libsdl.org"},
            {.label = u"SDL3_mixer — music & sound mixing (zlib)", .url = u"https://github.com/libsdl-org/SDL_mixer"},
            {.label = u"libwebp — WebP image codec (BSD)", .url = u"https://chromium.googlesource.com/webm/libwebp"},
            {.label = u"libavif — AVIF image codec (BSD)", .url = u"https://github.com/AOMediaCodec/libavif"},
            {.label = u"dav1d / libaom — AV1 decoders (BSD)", .url = u"https://code.videolan.org/videolan/dav1d"},
            {.label = u"FreeType — font rasterizer (FreeType License)", .url = u"https://freetype.org"},
            {.label = u"HarfBuzz — text shaping (MIT)", .url = u"https://harfbuzz.github.io"},
            {.label = u"Opus / Ogg — audio codecs (BSD, Xiph.Org)", .url = u"https://xiph.org"},
            {.label = u"libpng / zlib — PNG & deflate (libpng / zlib licences)", .url = u"https://www.libpng.org"},
        }));
    model.lists.insert(
        u"about.links.font"_s,
        entries({
            {.label = u"OpenDyslexic — the dyslexia-friendly font (SIL OFL 1.1)", .url = u"https://opendyslexic.org"},
        }));
    return model;
}

} // namespace ao::app
