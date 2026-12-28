# SPDX-FileCopyrightText: 2026 SyntaxNyah
# SPDX-License-Identifier: GPL-3.0-or-later

qt_add_library(ao_update STATIC
    install.cpp install.h
    release.cpp release.h
    updater.cpp updater.h
    version.cpp version.h
    version2.cpp version2.h)
target_include_directories(ao_update PUBLIC "${PROJECT_SOURCE_DIR}/src")
target_link_libraries(ao_update
    PUBLIC ao_network Qt6::Core Qt6::Network
    PRIVATE asyncao_options ao_archive ao_values)
# An object that moves to the update thread cannot have a parent.
asyncao_clazy(ao_update DISABLE ctor-missing-parent-argument)
