qt_add_library(ao_media STATIC
    archivemount.cpp archivemount.h
    foldermount.cpp foldermount.h
    mount.cpp mount.h)
target_include_directories(ao_media PUBLIC "${PROJECT_SOURCE_DIR}/src")
target_link_libraries(ao_media
    PUBLIC Qt6::Core
    PRIVATE asyncao_options ao_archive Qt6::Concurrent)
# An object that moves to the media thread cannot have a parent.
asyncao_clazy(ao_media DISABLE ctor-missing-parent-argument)
