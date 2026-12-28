# SPDX-FileCopyrightText: 2026 SyntaxNyah
# SPDX-License-Identifier: GPL-3.0-or-later

qt_add_library(ao_images STATIC
    animation.cpp animation.h
    areas.cpp areas.h
    decoder.cpp decoder.h)
target_include_directories(ao_images PUBLIC "${PROJECT_SOURCE_DIR}/src")
target_link_libraries(ao_images
    PUBLIC Qt6::Core Qt6::Gui
    PRIVATE Qt6::Concurrent asyncao_options qapng)
asyncao_clazy(ao_images)
