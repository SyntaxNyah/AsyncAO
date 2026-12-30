# SPDX-FileCopyrightText: 2026 SyntaxNyah
# SPDX-License-Identifier: GPL-3.0-or-later

qt_add_library(ao_ui STATIC
    background.cpp background.h
    borderimage.cpp borderimage.h
    boxnode.cpp boxnode.h
    boxshape.cpp boxshape.h
    colorspace.cpp colorspace.h
    colortransform.cpp colortransform.h
    condition.cpp condition.h
    clickcatcher.cpp clickcatcher.h
    controls.cpp controls.h
    culling.cpp culling.h
    effectlayer.cpp effectlayer.h
    elementitem.cpp elementitem.h
    embeddeditem.cpp embeddeditem.h
    entrymatch.cpp entrymatch.h
    flag.cpp flag.h
    fonts.cpp fonts.h
    layernode.cpp layernode.h
    layers.cpp layers.h
    inlinetext.cpp inlinetext.h
    layout.cpp layout.h
    layoutparts.h
    loaderror.h
    markup.cpp markup.h
    mediaquery.cpp mediaquery.h
    motion.cpp motion.h
    movingpictures.cpp movingpictures.h
    nodelist.cpp nodelist.h
    page.cpp page.h
    pageassets.cpp pageassets.h
    pagecontrols.cpp pagecontrols.h
    pageelements.cpp pageelements.h
    pagelazy.cpp pagelazy.h
    pagescrolling.cpp pagescrolling.h
    placement.cpp placement.h
    pageselection.cpp pageselection.h
    pagestates.cpp pagestates.h
    pagestyles.cpp pagestyles.h
    pageupdate.cpp pageupdate.h
    picturenode.cpp picturenode.h
    quads.h
    range.cpp range.h
    request.cpp request.h
    screen.cpp screen.h
    scrollaxis.cpp scrollaxis.h
    scroller.cpp scroller.h
    selector.cpp selector.h
    shadernode.cpp shadernode.h
    shorthands.cpp shorthands.h
    state.h
    style.cpp style.h
    styleditem.cpp styleditem.h
    stylesheet.cpp stylesheet.h
    textpicture.cpp textpicture.h
    theme.cpp theme.h
    tiling.cpp tiling.h
    values.cpp values.h)
target_include_directories(ao_ui PUBLIC "${PROJECT_SOURCE_DIR}/src")
target_link_libraries(ao_ui
    PUBLIC ao_images ao_timing Qt6::Quick
    PRIVATE asyncao_options Qt6::Concurrent Qt6::QuickPrivate)

# Without fxc from the Windows SDK, Direct3D compiles the shaders on the first start, which takes a moment.
find_program(FXC fxc)
if(FXC)
    set(precompile PRECOMPILE)
elseif(WIN32)
    message(STATUS "fxc not found in PATH: Direct3D shaders are compiled on the first start")
endif()

qt_add_shaders(ao_ui shaders
    ${precompile}
    BATCHABLE
    ZORDER_LOC 11 # the first vertex input that box.vert leaves free
    GLSL "300es,130,150" # the default is 100es,120,150, but the oldest two know neither flat nor %
    PREFIX /
    FILES
        shaders/blur.frag
        shaders/box.frag
        shaders/box.vert
        shaders/composite.frag
        shaders/dropshadow.frag
        shaders/gradient.frag
        shaders/pass.vert
        shaders/picture.frag
        shaders/picture.vert)

# A scene graph node belongs to its parent node, not to a QObject.
asyncao_clazy(ao_ui DISABLE ctor-missing-parent-argument)
