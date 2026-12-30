// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "courtroom/characterfile.h"

#include "courtroom/chatmessage.h"
#include "courtroom/frameevents.h"
#include "values/convert.h"

#include <algorithm>
#include <array>

namespace ao::courtroom {

using namespace Qt::StringLiterals;

QString CharacterFile::option(const QString &name) const
{
    return m_file.value(u"Options"_s, name);
}

QString CharacterFile::emoteOption(const QString &emote, const QString &name) const
{
    const QString ofEmote = m_file.value(name, emote);
    return ofEmote.isEmpty() ? option(name) : ofEmote;
}

QString CharacterFile::showname(const QString &folder, const Emote &emote) const
{
    if (option(u"needs_showname"_s).startsWith(u"false")) {
        return {};
    }
    const QString name = emote.showname.isEmpty() ? option(u"showname"_s) : emote.showname;
    return name.isEmpty() ? folder : name;
}

QString CharacterFile::blips(const Emote &emote) const
{
    for (const QString &name : {emote.blips, option(u"blips"_s), option(u"gender"_s)}) {
        if (!name.isEmpty()) {
            return name;
        }
    }
    return u"male"_s;
}

QString CharacterFile::position() const
{
    const QString position = option(u"side"_s);
    return position.isEmpty() ? u"wit"_s : position;
}

QList<CustomShout> CharacterFile::customShouts() const
{
    // No character has as many, but a file can claim anything.
    constexpr qsizetype mostShouts = 100;
    constexpr QLatin1StringView nameEnding{"_name"};
    constexpr std::array usual{"holdit"_L1, "objection"_L1, "takethat"_L1};
    const QString section = u"Shouts"_s;
    const QStringList keys = m_file.keys(section);

    QList<CustomShout> shouts;
    for (const QString &key : keys) {
        if (!key.endsWith(nameEnding, Qt::CaseInsensitive)) {
            continue;
        }
        const QString file = key.chopped(nameEnding.size());
        const auto isThis = [&file](QLatin1StringView other) { return file.compare(other, Qt::CaseInsensitive) == 0; };
        // A file is in one folder, so a name with a path in it is none.
        if (file.isEmpty() || file.contains(u'/') || file.contains(u'\\') || isThis("custom"_L1)
            || std::ranges::any_of(usual, isThis)) {
            continue;
        }
        const QString name = m_file.value(section, key);
        shouts.append({.file = file, .name = name.isEmpty() ? file : name});
        if (shouts.size() == mostShouts) {
            break;
        }
    }
    std::ranges::sort(shouts, [](const CustomShout &first, const CustomShout &second) {
        return first.file.compare(second.file, Qt::CaseInsensitive) < 0;
    });
    const auto isOwn = [](const QString &key) {
        return key.compare("custom_name"_L1, Qt::CaseInsensitive) == 0
            || key.compare("custom_message"_L1, Qt::CaseInsensitive) == 0;
    };
    if (std::ranges::any_of(keys, isOwn)) {
        shouts.prepend({.file = {}, .name = m_file.value(section, u"custom_name"_s)});
    }
    return shouts;
}

// As in AO2-Client (courtroom.cpp, log_chatmessage).
QString CharacterFile::shoutText(ao2::ShoutModifier shout, const QString &customShout) const
{
    const auto text = [this](const QString &name, const QString &usual) {
        const QString ownMessage = m_file.value(u"Shouts"_s, name + u"_message");
        return ownMessage.isEmpty() ? usual : ownMessage;
    };
    switch (shout) {
    case ao2::ShoutModifier::hold_it:
        return text(u"holdit"_s, u"HOLD IT!"_s);
    case ao2::ShoutModifier::objection:
        return text(u"objection"_s, u"OBJECTION!"_s);
    case ao2::ShoutModifier::take_that:
        return text(u"takethat"_s, u"TAKE THAT!"_s);
    case ao2::ShoutModifier::custom: {
        const QString name = customShout.section(u'.', 0, 0);
        return name.isEmpty() ? text(u"custom"_s, u"CUSTOM OBJECTION!"_s) : text(name, name);
    }
    case ao2::ShoutModifier::none:
        break;
    }
    return {};
}

QString CharacterFile::chatbox() const
{
    return option(u"chat"_s);
}

QString CharacterFile::effects() const
{
    return option(u"effects"_s);
}

FrameEffects CharacterFile::frameEffects(const Emote &emote, bool areWanted) const
{
    return frameEffectsOf(emote, m_file, areWanted);
}

QString CharacterFile::realizationSound() const
{
    return option(u"realization"_s);
}

PictureScaling CharacterFile::scaling(const QString &emote) const
{
    return pictureScaling(emoteOption(emote, u"scaling"_s));
}

bool CharacterFile::isStretched(const QString &emote) const
{
    return emoteOption(emote, u"stretch"_s).startsWith(u"true");
}

std::optional<std::chrono::milliseconds> CharacterFile::textDelay(const QString &preanimation) const
{
    const std::optional<int> steps = values::numberIn(m_file.value(u"stay_time"_s, preanimation));
    if (!steps || *steps < 0) {
        return std::nullopt;
    }
    // Nobody waits longer than this.
    constexpr int mostSteps = 1500;
    return soundDelayStep * std::min(*steps, mostSteps);
}

} // namespace ao::courtroom
