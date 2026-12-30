# SPDX-FileCopyrightText: 2026 SyntaxNyah
# SPDX-License-Identifier: GPL-3.0-or-later

qt_add_library(ao_network STATIC
    proxy.cpp proxy.h
    proxybypass.cpp proxybypass.h
    request.cpp request.h
    serverconnection.cpp serverconnection.h
    serverlist.cpp serverlist.h)
target_include_directories(ao_network PUBLIC "${PROJECT_SOURCE_DIR}/src")
target_link_libraries(ao_network
    PUBLIC ao_protocol Qt6::Core Qt6::Network Qt6::WebSockets
    PRIVATE asyncao_options Qt6::Concurrent)
# An object that moves to the network thread cannot have a parent.
asyncao_clazy(ao_network DISABLE ctor-missing-parent-argument)
