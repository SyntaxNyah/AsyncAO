# SPDX-FileCopyrightText: 2026 SyntaxNyah
# SPDX-License-Identifier: GPL-3.0-or-later

qt_add_library(ao_media STATIC
    archivemount.cpp archivemount.h
    diskcache.cpp diskcache.h
    foldermount.cpp foldermount.h
    folderpage.cpp folderpage.h
    formats.cpp formats.h
    growingfile.cpp growingfile.h
    mediamanager.cpp mediamanager.h
    mount.cpp mount.h
    webmount.cpp webmount.h)
target_include_directories(ao_media PUBLIC "${PROJECT_SOURCE_DIR}/src")
target_link_libraries(ao_media
    PUBLIC ao_network Qt6::Core Qt6::Network
    PRIVATE asyncao_options ao_archive ao_values Qt6::Concurrent)
# An object that moves to the media thread cannot have a parent.
asyncao_clazy(ao_media DISABLE ctor-missing-parent-argument)
