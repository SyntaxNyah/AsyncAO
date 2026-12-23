qt_add_library(ao_update STATIC
    install.cpp install.h
    release.cpp release.h
    updater.cpp updater.h
    version.cpp version.h)
target_include_directories(ao_update PUBLIC "${PROJECT_SOURCE_DIR}/src")
# QZipReader is in Qt's private headers; it is only given archives whose checksum is right.
target_link_libraries(ao_update
    PUBLIC ao_network Qt6::Core Qt6::Network
    PRIVATE asyncao_options Qt6::CorePrivate)
# An object that moves to the update thread cannot have a parent.
asyncao_clazy(ao_update DISABLE ctor-missing-parent-argument)
