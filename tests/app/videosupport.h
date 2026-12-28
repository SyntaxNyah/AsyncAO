// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "app/videofile.h"

#include <QTest>

namespace ao::app::stubs {

// Whether tests can make videos. Only Linux may lack H.264; elsewhere that is a failure, not a test to leave out.
[[nodiscard]] inline bool canMakeVideos()
{
    const bool can = VideoFile::isSupported();
#ifndef Q_OS_LINUX
    if (!can) {
        QTest::qFail("This computer has no H.264.", __FILE__, __LINE__);
    }
#endif
    return can;
}

} // namespace ao::app::stubs
