# SPDX-FileCopyrightText: 2026 SyntaxNyah
# SPDX-License-Identifier: GPL-3.0-or-later

# The protocol module has no GUI, so it can be tested and reused without one.

add_library(ao_protocol STATIC
    serverprotocol.cpp serverprotocol.h)
target_include_directories(ao_protocol PUBLIC "${PROJECT_SOURCE_DIR}/src")
target_link_libraries(ao_protocol
    PUBLIC aolib::qt Qt6::Core
    PRIVATE asyncao_options)
asyncao_clazy(ao_protocol)
