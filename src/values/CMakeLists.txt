# SPDX-FileCopyrightText: 2026 SyntaxNyah
# SPDX-License-Identifier: GPL-3.0-or-later

# Checks and conversions of values that come from outside, such as files and text fields.

qt_add_library(ao_values STATIC
    check.cpp check.h
    convert.cpp convert.h
    delayedsaver.cpp delayedsaver.h
    savefile.cpp savefile.h
    search.cpp search.h
    webaddress.cpp webaddress.h)
target_include_directories(ao_values PUBLIC "${PROJECT_SOURCE_DIR}/src")
target_link_libraries(ao_values
    PUBLIC Qt6::Core
    PRIVATE asyncao_options)
asyncao_clazy(ao_values)
