// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "courtroom/backgroundfile.h"

#include "values/convert.h"

#include <algorithm>
#include <array>

namespace ao::courtroom {

using namespace Qt::StringLiterals;

namespace {

constexpr QChar partSeparator = u':';

// The names that backgrounds had before each position could have a picture of its own name.
struct OldNames
{
    QLatin1StringView position;
    QLatin1StringView picture;
    QLatin1StringView desk;
};
constexpr std::array oldNames{
    OldNames{.position = "def"_L1, .picture = "defenseempty"_L1, .desk = "defensedesk"_L1},
    OldNames{.position = "pro"_L1, .picture = "prosecutorempty"_L1, .desk = "prosecutiondesk"_L1},
    OldNames{.position = "wit"_L1, .picture = "witnessempty"_L1, .desk = "stand"_L1},
    OldNames{.position = "jud"_L1, .picture = "judgestand"_L1, .desk = "judgedesk"_L1},
    OldNames{.position = "hld"_L1, .picture = "helperstand"_L1, .desk = "helperdesk"_L1},
    OldNames{.position = "hlp"_L1, .picture = "prohelperstand"_L1, .desk = "prohelperdesk"_L1},
    OldNames{.position = "jur"_L1, .picture = "jurystand"_L1, .desk = "jurydesk"_L1},
    OldNames{.position = "sea"_L1, .picture = "seancestand"_L1, .desk = "seancedesk"_L1},
};

} // namespace

QString BackgroundFile::section(const QString &position) const
{
    const QString onCourt = u"court:"_s + position;
    return m_file.value(onCourt, u"origin"_s).isEmpty() ? position : onCourt;
}

QStringList BackgroundFile::ownPictures(const QString &position) const
{
    QStringList names{section(position).section(partSeparator, 0, 0), position.section(partSeparator, 0, 0)};
    const auto *const old = std::ranges::find(oldNames, position, &OldNames::position);
    if (old != oldNames.end()) {
        names.append(old->picture);
    }
    names.removeAll(QString());
    names.removeDuplicates();
    return names;
}

QStringList BackgroundFile::pictures(const QString &position) const
{
    QStringList names = ownPictures(position);
    names.append({u"witnessempty"_s, u"wit"_s});
    names.removeDuplicates();
    return names;
}

QStringList BackgroundFile::positions() const
{
    QStringList names;
    for (const OldNames &usual : oldNames) {
        names.append(usual.position);
    }
    const QStringList listed = m_file.value(QString(), u"positions"_s).split(u',');
    for (const QString &name : listed) {
        // Without a name before the part, there is no picture.
        if (!name.trimmed().section(partSeparator, 0, 0).isEmpty()) {
            names.append(name.trimmed());
        }
    }
    names.removeDuplicates();
    return names;
}

QString BackgroundFile::desk(const QString &picture) const
{
    QString overlay = m_file.value(u"overlays"_s, picture);
    if (!overlay.isEmpty()) {
        return overlay;
    }
    const auto *const old = std::ranges::find(oldNames, picture, &OldNames::picture);
    return old != oldNames.end() ? QString(old->desk) : picture + u"_overlay"_s;
}

bool BackgroundFile::isJudge(const QString &position) const
{
    const QString judges = m_file.value(QString(), u"judges"_s);
    if (judges.isEmpty()) {
        return position == u"jud";
    }
    const QStringList names = judges.split(u',');
    return std::ranges::any_of(names,
                               [&position](const QString &name) { return name.trimmed() == position.trimmed(); });
}

std::optional<int> BackgroundFile::origin(const QString &position) const
{
    return values::numberIn(m_file.value(section(position), u"origin"_s));
}

std::optional<std::chrono::milliseconds> BackgroundFile::slideTime(const QString &from, const QString &to) const
{
    const QString start = section(from);
    const QString end = section(to);
    const bool isOnePicture
        = start.section(partSeparator, 0, 0) == end.section(partSeparator, 0, 0) && end.contains(partSeparator);
    if (start == end || !isOnePicture || !origin(from) || !origin(to)) {
        return std::nullopt;
    }
    const auto time = values::numberIn(m_file.value(start, u"slide_ms_"_s + end.section(partSeparator, 1, 1)));
    // A file from elsewhere must not stop the courtroom for minutes.
    constexpr int longest = 10000;
    return time && *time >= 0 ? std::optional(std::chrono::milliseconds(std::min(*time, longest))) : std::nullopt;
}

} // namespace ao::courtroom
