# SPDX-FileCopyrightText: 2026 SyntaxNyah
# SPDX-License-Identifier: GPL-3.0-or-later

qt_add_library(ao_look STATIC
    look.cpp look.h
    texteffects.cpp texteffects.h)
target_include_directories(ao_look PUBLIC "${PROJECT_SOURCE_DIR}/src")
target_link_libraries(ao_look
    PUBLIC Qt6::Core Qt6::Gui
    PRIVATE asyncao_options ao_values)
asyncao_clazy(ao_look)
