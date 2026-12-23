#include "ao2/codec.h"

#include <limits>

namespace ao2 {

namespace {

constexpr int decimalBase = 10;

} // namespace

MarkedFrame splitPlayerMark(QStringView frame)
{
    if (!frame.startsWith(u'@'))
        return {std::nullopt, frame.toString()};

    qint64 player = 0;
    qsizetype pos = 1;
    for (; pos < frame.size() && frame[pos] >= u'0' && frame[pos] <= u'9'; ++pos) {
        player = player * decimalBase + (frame[pos].unicode() - u'0');
        if (player > std::numeric_limits<int>::max())
            return {std::nullopt, frame.toString()};
    }
    if (pos == 1 || pos >= frame.size() || frame[pos] != u'#')
        return {std::nullopt, frame.toString()};
    return {static_cast<int>(player), frame.sliced(pos + 1).toString()};
}

std::optional<QString> addPlayerMark(int player, QStringView frame)
{
    if (player < 0)
        return std::nullopt;
    return QLatin1Char('@') + QString::number(player) + QLatin1Char('#') + frame;
}

} // namespace ao2
