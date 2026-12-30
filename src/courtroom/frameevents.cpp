// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "courtroom/frameevents.h"

#include "values/convert.h"

#include <QStringList>

#include <algorithm>
#include <array>
#include <utility>

namespace ao::courtroom {

using namespace Qt::StringLiterals;

namespace {

// Pictures seldom have more frames; whoever sends more must not keep the client busy.
constexpr qsizetype mostEvents = 256;

} // namespace

// AO2-Client's setFrameEffects (animationlayer.cpp).
QList<FrameEvent> readFrameEffects(const FrameEffects &effects)
{
    QList<FrameEvent> events;
    for (const auto &[text, kind] :
         {std::pair{effects.shake, FrameEvent::Kind::Shake}, std::pair{effects.realization, FrameEvent::Kind::Flash},
          std::pair{effects.sound, FrameEvent::Kind::Sound}}) {
        const QStringList pictures = text.split(u'^');
        for (const QString &picture : pictures) {
            QStringList parts = picture.split(u'|');
            const QString name = parts.takeFirst();
            for (const QString &part : std::as_const(parts)) {
                const qsizetype equals = part.indexOf(u'=');
                const int frame = values::numberIn(part.first(std::max<qsizetype>(equals, 0))).value_or(-1);
                if (frame < 0) {
                    continue;
                }
                if (events.size() == mostEvents) {
                    return events;
                }
                events.append({.picture = name,
                               .frame = frame,
                               .kind = kind,
                               .sound = kind == FrameEvent::Kind::Sound
                                   ? part.sliced(equals + 1).trimmed().section(u'=', 0, 0)
                                   : QString()});
            }
        }
    }
    return events;
}

// AO2-Client's on_chat_return_pressed (courtroom.cpp).
FrameEffects frameEffectsOf(const Emote &emote, const IniFile &characterFile, bool areWanted)
{
    const std::array<QString, 3> pictures{emote.preanimation, u"(b)"_s + emote.picture, u"(a)"_s + emote.picture};
    const auto write = [&](const QString &ending) {
        QString text;
        for (const QString &picture : pictures) {
            text += picture;
            const QString section = picture + ending;
            const QStringList frames = areWanted ? characterFile.keys(section) : QStringList();
            for (const QString &frame : frames) {
                text += u'|' + frame + u'=' + characterFile.value(section, frame);
            }
            text += u'^';
        }
        return text;
    };
    return {.shake = write(u"_FrameScreenshake"_s),
            .realization = write(u"_FrameRealization"_s),
            .sound = write(u"_FrameSFX"_s)};
}

} // namespace ao::courtroom
