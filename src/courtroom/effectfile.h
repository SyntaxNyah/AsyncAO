// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "courtroom/inifile.h"
#include "courtroom/picturescaling.h"

#include <QByteArray>
#include <QHash>
#include <QList>
#include <QString>
#include <QStringList>

#include <chrono>

namespace ao::courtroom {

// How the picture of an effect is shown.
struct EffectLook
{
    enum class Layer {
        BehindSpeaker,
        BehindDesk,
        OverStage,
        OverChatbox,
    };

    Layer layer = Layer::OverChatbox;
    PictureScaling scaling = PictureScaling::Automatic;
    bool isStretched = false;
    bool isMirroredWithSpeaker = false;
    bool isMovedWithSpeaker = false;
    bool loops = false;
    // Goes away once it has played; otherwise its last frame stays until the next message.
    bool goesAway = false;
    // No frame stays longer; 0 for no limit.
    std::chrono::milliseconds longestFrame{0};
};

// The list of effects in a folder of a theme or a character, the file effects.ini.
class EffectFile
{
public:
    EffectFile() = default;
    // Also reads those from before AO2-Client 2.11, which have one line for each property.
    explicit EffectFile(const QByteArray &file);

    // In the order of the file.
    [[nodiscard]] const QStringList &names() const { return m_names; }
    // Empty when it is not there.
    [[nodiscard]] QString property(const QString &effect, const QString &name) const;

private:
    void readOld(const IniFile &file);

    QStringList m_names;
    // By the effect and the property, in small letters.
    QHash<std::pair<QString, QString>, QString> m_properties;
};

// Of several files, the first that says something about a property decides.
[[nodiscard]] QString effectProperty(const QList<EffectFile> &files, const QString &effect, const QString &name);
[[nodiscard]] EffectLook effectLook(const QList<EffectFile> &files, const QString &effect);

} // namespace ao::courtroom
