# SPDX-FileCopyrightText: 2026 SyntaxNyah
# SPDX-License-Identifier: GPL-3.0-or-later

# Open in Qt Creator with a Qt 6.12 kit, which tells CMake where Qt and the compiler are.

cmake_minimum_required(VERSION 3.30)

project(AsyncAO
    VERSION 2.9.9
    DESCRIPTION "Attorney Online 2 client"
    HOMEPAGE_URL "https://github.com/SyntaxNyah/AsyncAO"
    LANGUAGES CXX)

set(CMAKE_CXX_STANDARD 23)
set(CMAKE_CXX_STANDARD_REQUIRED ON)
set(CMAKE_CXX_EXTENSIONS OFF)

find_package(Qt6 6.12 REQUIRED COMPONENTS Concurrent Core Gui Multimedia Network Quick QuickPrivate ShaderTools WebSockets)
qt_standard_project_setup(REQUIRES 6.12)


# Build options, set in Qt Creator's CMake settings or with -D.

option(ASYNCAO_PORTABLE "Keep data next to the program; OFF uses the user's data folder, for read-only packages" ON)
option(ASYNCAO_CLANG_TIDY "Run clang-tidy on every file while compiling" OFF)
option(ASYNCAO_QT_CHECKS "Stop at an index out of range in Qt's containers; for the build that runs the tests" OFF)
set(ASYNCAO_SANITIZERS "" CACHE STRING "Sanitizers to build with, for example address;undefined")
set(ASYNCAO_RELEASE_VERSION "" CACHE STRING "The version of a release, for example 3.0.0-rc.1; empty for development")
# 2.9.9 stands for the end of AsyncAO 2 and only has pre-releases; the first stable version is 3.0.0.
if(ASYNCAO_RELEASE_VERSION
        AND NOT ASYNCAO_RELEASE_VERSION MATCHES "^2\\.9\\.9-[0-9A-Za-z.-]+$"
        AND NOT ASYNCAO_RELEASE_VERSION MATCHES "^([3-9]|[1-9][0-9]+)\\.[0-9]+\\.[0-9]+(-[0-9A-Za-z.-]+)?$")
    message(FATAL_ERROR "ASYNCAO_RELEASE_VERSION has to look like 3.0.0, 3.0.0-rc.1 or 2.9.9-rc.1; others are AsyncAO 1 and 2")
endif()


# Every target links asyncao_options to get the warnings and definitions below.

add_library(asyncao_options INTERFACE)

if(CMAKE_CXX_COMPILER_ID MATCHES "Clang|GNU")
    target_compile_options(asyncao_options INTERFACE
        -Wall -Wextra -Wpedantic -Werror=delete-incomplete
        -Wshadow                # a name hides another one in an outer scope
        -Wnon-virtual-dtor      # a class with virtual functions has a non-virtual destructor
        -Wold-style-cast        # (int)x instead of static_cast<int>(x)
        -Wimplicit-fallthrough  # a switch case runs into the next one without [[fallthrough]]
        -Wconversion            # a number silently loses bits or precision
        -Wsign-conversion       # a signed number silently becomes unsigned, or back
        -Wcast-qual             # a cast drops const
        -Wmissing-declarations  # a function used in one file is not in an anonymous namespace
        -Wextra-semi            # stray semicolons
        -Wformat=2              # printf-style format strings that cannot be checked
        -Wundef)                # #if on a macro that is not defined
    target_compile_options(asyncao_options INTERFACE
        -ftrivial-auto-var-init=zero  # uninitialised locals start at zero, not at leftover memory
        -fstack-protector-strong)     # a function whose stack was overwritten stops instead of returning
    target_link_options(asyncao_options INTERFACE -fstack-protector-strong)
    # Bounds checks in the standard library: the first for libc++, the second for libstdc++.
    target_compile_definitions(asyncao_options INTERFACE
        _LIBCPP_HARDENING_MODE=_LIBCPP_HARDENING_MODE_FAST
        _GLIBCXX_ASSERTIONS)
endif()
if(CMAKE_CXX_COMPILER_ID MATCHES "Clang")
    target_compile_options(asyncao_options INTERFACE
        -Wunsafe-buffer-usage   # arithmetic or [] on raw pointers and C arrays; use std::span and std::array
        -Wshorten-64-to-32      # a 64-bit number such as qsizetype goes into an int
        -Wdeprecated            # a class with its own destructor relies on a compiler-made copy
        -Wmissing-prototypes    # as -Wmissing-declarations, for clang
        -Wcomma                 # the comma operator where a semicolon was meant
        -Wunreachable-code-aggressive)
elseif(MSVC)
    target_compile_options(asyncao_options INTERFACE /W4 /permissive- /GS)
    target_compile_definitions(asyncao_options INTERFACE _MSVC_STL_HARDENING=1)
endif()

target_compile_definitions(asyncao_options INTERFACE
    QT_ENABLE_STRICT_MODE_UP_TO=0x060C00
    QT_NO_CAST_FROM_ASCII
    QT_NO_KEYWORDS
    QT_USE_QSTRINGBUILDER
    QT_MESSAGELOGCONTEXT
    QT_STRICT_QLIST_ITERATORS)

# Every target has to agree, because they share Qt's inline functions.
if(ASYNCAO_QT_CHECKS)
    add_compile_definitions(QT_FORCE_ASSERTS)
endif()

# Sanitizers apply to every target, aolib included: checked code next to unchecked code gives false reports.
if(ASYNCAO_SANITIZERS)
    list(JOIN ASYNCAO_SANITIZERS "," sanitizers)
    add_compile_options(-fsanitize=${sanitizers} -fno-omit-frame-pointer)
    add_link_options(-fsanitize=${sanitizers})
endif()

if(ASYNCAO_CLANG_TIDY)
    cmake_path(GET CMAKE_CXX_COMPILER PARENT_PATH compiler_folder)
    find_program(CLANG_TIDY_PROGRAM clang-tidy HINTS "${compiler_folder}" REQUIRED)
    set(CMAKE_CXX_CLANG_TIDY "${CLANG_TIDY_PROGRAM}")
endif()


# The clazy target runs Qt's static analyzer, which ships with Qt Creator, on every source file.
cmake_path(GET CMAKE_CXX_COMPILER PARENT_PATH compiler_folder)
find_program(CLAZY_PROGRAM clazy-standalone
    HINTS "${compiler_folder}" "${QT6_INSTALL_PREFIX}/../../Tools/QtCreator/bin/clang/bin")
if(CLAZY_PROGRAM)
    set(CMAKE_EXPORT_COMPILE_COMMANDS ON)
    set(clazy_checks
        level1
        ctor-missing-parent-argument copyable-polymorphic rule-of-three missing-qobject-macro
        function-args-by-ref virtual-call-ctor
        heap-allocated-small-trivial-type use-arrow-operator-instead-of-data qbytearray-conversion-to-c-style)
    set(clazy_arguments -p "${CMAKE_BINARY_DIR}"
        "--header-filter=${PROJECT_SOURCE_DIR}/src/.*" "--ignore-dirs=${QT6_INSTALL_PREFIX}" --extra-arg=-Werror)
    if(CMAKE_CXX_COMPILER_ID MATCHES "Clang")
        # clazy finds the standard library next to itself; point it at the compiler's own.
        cmake_path(GET compiler_folder PARENT_PATH compiler_root)
        execute_process(COMMAND "${CMAKE_CXX_COMPILER}" -dumpmachine
            OUTPUT_VARIABLE compiler_target OUTPUT_STRIP_TRAILING_WHITESPACE)
        list(APPEND clazy_arguments --extra-arg-before=--target=${compiler_target}
            --extra-arg=--sysroot=${compiler_root})
    endif()
    add_custom_target(clazy)
endif()

# Adds a target's source files to the "clazy" target; DISABLE names checks that do not apply to it.
function(asyncao_clazy target)
    if(NOT CLAZY_PROGRAM)
        return()
    endif()
    cmake_parse_arguments(PARSE_ARGV 1 clazy "" "" "DISABLE")
    set(checks ${clazy_checks})
    foreach(check IN LISTS clazy_DISABLE)
        list(APPEND checks no-${check})
    endforeach()
    list(JOIN checks "," checks)
    get_target_property(sources ${target} SOURCES)
    list(FILTER sources EXCLUDE REGEX "qrc_")  # files that Qt generates
    list(TRANSFORM sources PREPEND "${CMAKE_CURRENT_SOURCE_DIR}/")
    add_custom_target(clazy_${target}
        COMMAND "${CLAZY_PROGRAM}" ${clazy_arguments} --checks=${checks} ${sources}
        COMMENT "clazy: ${target}"
        VERBATIM)
    add_dependencies(clazy clazy_${target})
endfunction()


include(FetchContent)

# aolib, the AO2 wire protocol. It is built without our checks, and its warnings stay out of ours because its headers
# count as system headers.
FetchContent_Declare(aolib
    URL https://github.com/AO-Underground/aolib/archive/refs/tags/v2.7.0.tar.gz
    URL_HASH SHA256=f2e05534d07f669934bcfb34e6ec32b48293c64673e092b07e9a1914b3fea3a6
    SOURCE_SUBDIR qt
    EXCLUDE_FROM_ALL
    SYSTEM)

block(SCOPE_FOR VARIABLES PROPAGATE aolib_SOURCE_DIR)
    set(CMAKE_CXX_CLANG_TIDY "")
    set(CMAKE_COMPILE_WARNING_AS_ERROR OFF)
    FetchContent_MakeAvailable(aolib)
endblock()


# QtKeychain keeps passwords in the system's password store. It is built as a static library, without our checks,
# its tests, example program or translations.
FetchContent_Declare(qtkeychain
    URL https://github.com/frankosterfeld/qtkeychain/archive/refs/tags/0.18.0.tar.gz
    URL_HASH SHA256=837af59f2b950760a73eff81ccae817f7d3051183b447438dc610bb984a41691
    EXCLUDE_FROM_ALL
    SYSTEM)

block(SCOPE_FOR VARIABLES PROPAGATE qtkeychain_SOURCE_DIR)
    set(BUILD_TESTING OFF)
    set(BUILD_SHARED_LIBS OFF)
    set(BUILD_TEST_APPLICATION OFF)
    set(BUILD_TRANSLATIONS OFF)
    set(CMAKE_CXX_CLANG_TIDY "")
    set(CMAKE_COMPILE_WARNING_AS_ERROR OFF)
    FetchContent_MakeAvailable(qtkeychain)
endblock()


# On a Windows command line, run tests from Qt's bin\qtenv2.bat environment so the Qt DLLs are found.
enable_testing()


# Qt brings its own zlib, except where it was built to use the system's.
add_library(asyncao_zlib INTERFACE)
find_package(Qt6 QUIET OPTIONAL_COMPONENTS ZlibPrivate)
if(TARGET Qt6::ZlibPrivate)
    target_link_libraries(asyncao_zlib INTERFACE Qt6::ZlibPrivate Qt6::Core)
else()
    find_package(ZLIB REQUIRED)
    target_link_libraries(asyncao_zlib INTERFACE ZLIB::ZLIB)
endif()


add_subdirectory(src/values)
add_subdirectory(src/timing)
add_subdirectory(src/archive)
add_subdirectory(src/config)
add_subdirectory(src/protocol)
add_subdirectory(src/look)
add_subdirectory(src/courtroom)
add_subdirectory(src/network)
add_subdirectory(src/media)
add_subdirectory(src/audio)
add_subdirectory(src/passwords)
add_subdirectory(src/identity)
add_subdirectory(src/presence)
add_subdirectory(src/update)
add_subdirectory(src/wardrobe)
add_subdirectory(third_party/apng EXCLUDE_FROM_ALL SYSTEM)
add_subdirectory(src/images)
add_subdirectory(src/ui)
add_subdirectory(src/viewport)
add_subdirectory(src/stage)
add_subdirectory(src/demo)
add_subdirectory(src/app)
add_subdirectory(tests)
