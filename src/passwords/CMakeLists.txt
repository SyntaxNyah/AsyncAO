# SPDX-FileCopyrightText: 2026 SyntaxNyah
# SPDX-License-Identifier: GPL-3.0-or-later

qt_add_library(ao_passwords STATIC
    keychainbackend.cpp keychainbackend.h
    passwordbackend.h
    passwordstore.cpp passwordstore.h)
target_include_directories(ao_passwords PUBLIC "${PROJECT_SOURCE_DIR}/src")
target_link_libraries(ao_passwords
    PUBLIC Qt6::Core
    PRIVATE asyncao_options qt6keychain)
asyncao_clazy(ao_passwords)
