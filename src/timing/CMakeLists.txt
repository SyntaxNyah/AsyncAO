# SPDX-FileCopyrightText: 2026 SyntaxNyah
# SPDX-License-Identifier: GPL-3.0-or-later

qt_add_library(ao_timing STATIC
    timesource.cpp timesource.h)
target_include_directories(ao_timing PUBLIC "${PROJECT_SOURCE_DIR}/src")
target_link_libraries(ao_timing
    PUBLIC Qt6::Core
    PRIVATE asyncao_options)
asyncao_clazy(ao_timing)
