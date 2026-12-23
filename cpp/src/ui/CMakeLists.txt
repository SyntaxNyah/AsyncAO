qt_add_library(ao_ui STATIC
    background.cpp background.h
    borderimage.cpp borderimage.h
    boxnode.cpp boxnode.h
    colorspace.cpp colorspace.h
    colortransform.cpp colortransform.h
    condition.cpp condition.h
    controls.cpp controls.h
    culling.cpp culling.h
    effectlayer.cpp effectlayer.h
    elementitem.cpp elementitem.h
    embeddeditem.cpp embeddeditem.h
    entrymatch.cpp
    entrymatch.h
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
    picturenode.cpp picturenode.h
    range.cpp range.h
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
    PUBLIC ao_images Qt6::Quick
    PRIVATE asyncao_options Qt6::QuickPrivate)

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

# The About screen has the look of the Go client's benchmark, but names what this client is built with.
set(about_theme "${PROJECT_SOURCE_DIR}/../internal/uikit/testdata/bench/about")
set(about_page "${PROJECT_SOURCE_DIR}/src/app/themes/about.html")
set_source_files_properties("${about_page}" PROPERTIES QT_RESOURCE_ALIAS modules/about.html)
qt_add_resources(ao_ui about_theme
    PREFIX /themes/about
    BASE "${about_theme}"
    FILES
        "${about_theme}/base.css"
        "${about_theme}/images/mayo.png"
        "${about_theme}/layout.html"
        "${about_page}"
        "${about_theme}/style.css"
        "${about_theme}/tokens.css")

# A scene graph node belongs to its parent node, not to a QObject.
asyncao_clazy(ao_ui DISABLE ctor-missing-parent-argument)
