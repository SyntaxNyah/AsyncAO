// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "audio/mixer.h"

#include <QObject>
#include <QTimer>

#include <memory>
#include <vector>

namespace ao::audio {

// Takes the place of an audio device while there is none: songs go on, and sounds pass unheard instead of all being
// played together once there is a device again.
class Silence : public QObject
{
    Q_OBJECT

public:
    explicit Silence(std::shared_ptr<Mixer> mixer, QObject *parent = nullptr);

    // Nothing else may use the mixer until stop().
    void start();
    void stop();

private:
    void mix();

    std::shared_ptr<Mixer> m_mixer;
    QTimer m_timer{this};
    Clock::time_point m_mixedUntil;
    std::vector<float> m_samples;
};

} // namespace ao::audio
