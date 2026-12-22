#include "courtroom/serverstate.h"

#include <QString>
#include <QStringList>

#include <algorithm>

namespace ao::courtroom {

using namespace Qt::StringLiterals;

std::chrono::milliseconds ServerClock::remaining(Clock::time_point now) const
{
    if (!end) {
        return rest;
    }
    return std::max(std::chrono::milliseconds(0), std::chrono::duration_cast<std::chrono::milliseconds>(*end - now));
}

bool isAudioFile(const std::string &name)
{
    static const QStringList endings{u".wav"_s, u".mp3"_s, u".mp4"_s, u".ogg"_s, u".opus"_s};
    const QString text = QString::fromStdString(name);
    return std::ranges::any_of(endings,
                               [&text](const QString &ending) { return text.endsWith(ending, Qt::CaseInsensitive); });
}

AreasAndMusic splitAreasAndMusic(const std::vector<aolib::SMMusicListItem> &list)
{
    auto firstSong = std::ranges::find_if(list, isAudioFile, &aolib::SMMusicListItem::name);
    // What stands right before the first song is the heading of the first category.
    if (firstSong != list.begin() && firstSong != list.end()) {
        --firstSong;
    }
    AreasAndMusic result;
    std::ranges::transform(list.begin(), firstSong, std::back_inserter(result.areas), &aolib::SMMusicListItem::name);
    std::ranges::transform(firstSong, list.end(), std::back_inserter(result.music), &aolib::SMMusicListItem::name);
    return result;
}

} // namespace ao::courtroom
