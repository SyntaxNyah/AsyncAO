# SPDX-FileCopyrightText: 2026 SyntaxNyah
# SPDX-License-Identifier: GPL-3.0-or-later

qt_add_library(ao_presence STATIC
    activity.h
    discordconnection.cpp discordconnection.h)
target_include_directories(ao_presence PUBLIC "${PROJECT_SOURCE_DIR}/src")
target_link_libraries(ao_presence
    PUBLIC Qt6::Core Qt6::Network
    PRIVATE asyncao_options)
# An object that moves to a thread of its own cannot have a parent.
asyncao_clazy(ao_presence DISABLE ctor-missing-parent-argument)
