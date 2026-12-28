# SPDX-FileCopyrightText: 2026 SyntaxNyah
# SPDX-License-Identifier: GPL-3.0-or-later

qt_add_library(ao_viewport STATIC
    frametextures.cpp frametextures.h
    layer.cpp layer.h
    movement.cpp movement.h
    scene.cpp scene.h
    scenerenderer.cpp scenerenderer.h
    shownlook.cpp shownlook.h
    viewport.cpp viewport.h)
target_include_directories(ao_viewport PUBLIC "${PROJECT_SOURCE_DIR}/src")
target_link_libraries(ao_viewport
    PUBLIC ao_images ao_look ao_timing Qt6::Quick
    PRIVATE asyncao_options Qt6::GuiPrivate)

qt_add_shaders(ao_viewport viewport_shaders
    PREFIX /viewport
    FILES
        shaders/layer.frag
        shaders/layer.vert
        shaders/look.frag
        shaders/look.vert)
asyncao_clazy(ao_viewport)
