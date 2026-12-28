// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "courtroom/effectfile.h"

#include "values/convert.h"

#include <algorithm>
#include <array>
#include <utility>

namespace ao::courtroom {

using namespace Qt::StringLiterals;

namespace {

// No theme has as many, but a file can claim anything.
constexpr qsizetype mostEffects = 500;

} // namespace

EffectFile::EffectFile(const QByteArray &file)
{
    const IniFile ini(file);
    constexpr int numberedFormat = 2;
    if (ini.value(u"version"_s, u"major"_s).toInt() < numberedFormat) {
        readOld(ini);
        return;
    }
    QList<std::pair<int, QString>> numbered;
    const QStringList sections = ini.sections();
    for (const QString &section : sections) {
        const QString effect = ini.value(section, u"name"_s);
        if (effect.isEmpty()) {
            continue;
        }
        const QStringList keys = ini.keys(section);
        for (const QString &key : keys) {
            m_properties.insert({effect.toLower(), key.toLower()}, ini.value(section, key));
        }
        const std::optional<int> number = values::numberIn(section);
        if (number && numbered.size() < mostEffects) {
            numbered.append({*number, effect});
        }
    }
    std::ranges::stable_sort(numbered, {}, &std::pair<int, QString>::first);
    for (const auto &[number, effect] : std::as_const(numbered)) {
        m_names.append(effect);
    }
}

// As AO2-Client brings them to the new form (aoutils.cpp, migrateEffects).
void EffectFile::readOld(const IniFile &file)
{
    constexpr std::array endings{"_sound"_L1, "_scaling"_L1, "_stretch"_L1, "_ignore_offset"_L1, "_under_chatbox"_L1};
    const QStringList keys = file.keys(QString());
    for (const QString &key : keys) {
        const QString effect = key.toLower();
        if (m_names.size() == mostEffects
            || std::ranges::any_of(endings, [&effect](QLatin1StringView ending) { return effect.endsWith(ending); })) {
            continue;
        }
        m_names.append(key);
        const bool isFlash = effect == u"realization";
        const auto set = [this, &effect](const QString &name, const QString &value) {
            m_properties.insert({effect, name}, value);
        };
        set(u"sound"_s, file.value(QString(), key));
        set(u"cull"_s, u"true"_s);
        set(u"layer"_s, isFlash ? u"chat"_s : u"character"_s);
        if (isFlash) {
            set(u"stretch"_s, u"true"_s);
        }
        for (const QString &name : {u"sound"_s, u"scaling"_s, u"stretch"_s}) {
            if (const QString value = file.value(QString(), key + u'_' + name); !value.isEmpty()) {
                set(name, value);
            }
        }
        if (!file.value(QString(), key + u"_under_chatbox"_s).isEmpty()) {
            set(u"layer"_s, u"character"_s);
        }
    }
}

QString EffectFile::property(const QString &effect, const QString &name) const
{
    return m_properties.value({effect.toLower(), name});
}

QString effectProperty(const QList<EffectFile> &files, const QString &effect, const QString &name)
{
    for (const EffectFile &file : files) {
        if (const QString value = file.property(effect, name); !value.isEmpty()) {
            return value;
        }
    }
    return {};
}

// AO2-Client's do_effect (courtroom.cpp).
EffectLook effectLook(const QList<EffectFile> &files, const QString &effect)
{
    const auto property = [&](const QString &name) { return effectProperty(files, effect, name); };
    const auto isOn = [&](const QString &name) { return property(name).startsWith(u"true"); };
    const QString layer = property(u"layer"_s).toLower();
    EffectLook look{.scaling = pictureScaling(property(u"scaling"_s)),
                    .isStretched = isOn(u"stretch"_s),
                    .isMirroredWithSpeaker = isOn(u"respect_flip"_s),
                    .isMovedWithSpeaker = isOn(u"respect_offset"_s),
                    .loops = isOn(u"loop"_s),
                    .goesAway = isOn(u"cull"_s),
                    .longestFrame = std::chrono::milliseconds(std::max(property(u"max_duration"_s).toInt(), 0))};
    if (layer == u"behind") {
        look.layer = EffectLook::Layer::BehindSpeaker;
    } else if (layer == u"character") {
        look.layer = EffectLook::Layer::BehindDesk;
    } else if (layer == u"over") {
        look.layer = EffectLook::Layer::OverStage;
    }
    return look;
}

} // namespace ao::courtroom
