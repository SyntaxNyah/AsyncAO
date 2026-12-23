// AUTO-GENERATED from spec/ by aolib-gen. Do not edit.
#pragma once

#include "tables.h"

namespace ao2::detail {

using namespace Qt::StringLiterals;

inline void constrain(Status &status, const HPToClient &packet)
{
    if (packet.value < 0 || packet.value > 10)
        status.failField("value"_L1, u"must be from 0 to 10"_s);
}

inline void constrain(Status &status, const HPToServer &packet)
{
    if (packet.value < 0 || packet.value > 10)
        status.failField("value"_L1, u"must be from 0 to 10"_s);
}

inline void constrain(Status &status, const RTToClient &packet)
{
    if ((packet.animation == RTAnimation::custom) && packet.name.isEmpty())
        status.failField("name"_L1, u"must not be empty when animation is custom"_s);
    if (!(packet.animation == RTAnimation::custom) && packet.name != QLatin1StringView(""))
        status.failField("name"_L1, u"must be empty unless animation is custom"_s);
}

inline void constrain(Status &status, const RTToServer &packet)
{
    if ((packet.animation == RTAnimation::custom) && packet.name.isEmpty())
        status.failField("name"_L1, u"must not be empty when animation is custom"_s);
    if (!(packet.animation == RTAnimation::custom) && packet.name != QLatin1StringView(""))
        status.failField("name"_L1, u"must be empty unless animation is custom"_s);
}

} // namespace ao2::detail
