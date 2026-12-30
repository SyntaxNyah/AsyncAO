// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include <QByteArrayView>
#include <QtEnvironmentVariables>
#include <QtGlobal>

// Every test runs without a desktop, as CI has none. QT_QPA_PLATFORM=windows shows the windows of a test.
static void useNoDesktop()
{
    if (!qEnvironmentVariableIsSet("QT_QPA_PLATFORM")) {
        qputenv("QT_QPA_PLATFORM", "offscreen");
    }
    // Without a desktop, Qt finds none of the fonts of Windows.
    if (!qEnvironmentVariableIsSet("QT_QPA_FONTDIR")) {
        qputenv("QT_QPA_FONTDIR", FONTS_FOLDER);
    }
}
Q_CONSTRUCTOR_FUNCTION(useNoDesktop)
