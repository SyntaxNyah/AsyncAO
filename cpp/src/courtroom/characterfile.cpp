#include "courtroom/characterfile.h"

#include "courtroom/chatmessage.h"

#include <algorithm>

namespace ao::courtroom {

using namespace Qt::StringLiterals;

QString CharacterFile::option(const QString &name) const
{
    return m_file.value(u"Options"_s, name);
}

QString CharacterFile::emoteOption(const QString &emote, const QString &name) const
{
    const QString own = m_file.value(name, emote);
    return own.isEmpty() ? option(name) : own;
}

QString CharacterFile::showname(const QString &folder) const
{
    if (option(u"needs_showname"_s).startsWith(u"false")) {
        return {};
    }
    const QString name = option(u"showname"_s);
    return name.isEmpty() ? folder : name;
}

QString CharacterFile::blips() const
{
    for (const QString &name : {option(u"blips"_s), option(u"gender"_s)}) {
        if (!name.isEmpty()) {
            return name;
        }
    }
    return u"male"_s;
}

QString CharacterFile::chatbox() const
{
    return option(u"chat"_s);
}

QString CharacterFile::realizationSound() const
{
    return option(u"realization"_s);
}

PictureScaling CharacterFile::scaling(const QString &emote) const
{
    const QString name = emoteOption(emote, u"scaling"_s);
    if (name == u"smooth") {
        return PictureScaling::Smooth;
    }
    return name == u"pixel" || name == u"fast" ? PictureScaling::Pixels : PictureScaling::Automatic;
}

bool CharacterFile::isStretched(const QString &emote) const
{
    return emoteOption(emote, u"stretch"_s).startsWith(u"true");
}

std::optional<std::chrono::milliseconds> CharacterFile::longestPreanimation(const QString &name) const
{
    // Milliseconds, although old guides say otherwise.
    const int time = m_file.value(u"Time"_s, name).toInt();
    return time > 0 ? std::optional(std::chrono::milliseconds(time)) : std::nullopt;
}

std::optional<std::chrono::milliseconds> CharacterFile::textDelay(const QString &preanimation) const
{
    bool isNumber = false;
    const int steps = m_file.value(u"stay_time"_s, preanimation).toInt(&isNumber);
    if (!isNumber || steps < 0) {
        return std::nullopt;
    }
    // Nobody waits longer than this.
    constexpr int mostSteps = 1500;
    return soundDelayStep * std::min(steps, mostSteps);
}

} // namespace ao::courtroom
