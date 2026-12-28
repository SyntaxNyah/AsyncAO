# SPDX-FileCopyrightText: 2026 SyntaxNyah
# SPDX-License-Identifier: GPL-3.0-or-later

qt_add_library(ao_wardrobe STATIC
    wardrobe.cpp wardrobe.h
    wardrobelist.cpp wardrobelist.h)
target_include_directories(ao_wardrobe PUBLIC "${PROJECT_SOURCE_DIR}/src")
target_link_libraries(ao_wardrobe
    PUBLIC ao_values Qt6::Core
    PRIVATE asyncao_options Qt6::Concurrent)
asyncao_clazy(ao_wardrobe)
