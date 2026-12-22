# AsyncAO, the C++/Qt port.
# Open this file in Qt Creator with a Qt 6.12 kit; the kit tells CMake where Qt and the compiler are.

cmake_minimum_required(VERSION 3.30)

project(AsyncAO
    VERSION 0.1.0
    DESCRIPTION "Attorney Online 2 client"
    HOMEPAGE_URL "https://github.com/SyntaxNyah/AsyncAO"
    LANGUAGES CXX)

# Standard C++23, without compiler extensions (-std=c++23 rather than -std=gnu++23).
set(CMAKE_CXX_STANDARD 23)
set(CMAKE_CXX_STANDARD_REQUIRED ON)
set(CMAKE_CXX_EXTENSIONS OFF)

# Qt Quick draws the interface. qt_standard_project_setup turns on moc, includes GNUInstallDirs,
# puts Windows executables next to each other in the build folder and opts into Qt 6.12's CMake policies.
find_package(Qt6 6.12 REQUIRED COMPONENTS Core Gui Quick)
qt_standard_project_setup(REQUIRES 6.12)


# Build options. Set them in Qt Creator's CMake settings or with -D on the command line.

option(ASYNCAO_PORTABLE "Keep data next to the program; OFF uses the user's data folder, for read-only packages" ON)
option(ASYNCAO_CLANG_TIDY "Run clang-tidy on every file while compiling" OFF)
set(ASYNCAO_SANITIZERS "" CACHE STRING "Sanitizers to build with, for example address;undefined")


# Compiler settings for all AsyncAO code.
# asyncao_options builds nothing; a target that links it gets these warnings and definitions.

add_library(asyncao_options INTERFACE)

if(CMAKE_CXX_COMPILER_ID MATCHES "Clang|GNU")
    target_compile_options(asyncao_options INTERFACE
        -Wall -Wextra -Wpedantic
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

if(ASYNCAO_SANITIZERS)
    list(JOIN ASYNCAO_SANITIZERS "," sanitizers)
    target_compile_options(asyncao_options INTERFACE -fsanitize=${sanitizers} -fno-omit-frame-pointer)
    target_link_options(asyncao_options INTERFACE -fsanitize=${sanitizers})
endif()

if(ASYNCAO_CLANG_TIDY)
    # clang-tidy ships next to clang, so look in the compiler's folder first.
    cmake_path(GET CMAKE_CXX_COMPILER PARENT_PATH compiler_folder)
    find_program(CLANG_TIDY_PROGRAM clang-tidy HINTS "${compiler_folder}" REQUIRED)
    set(CMAKE_CXX_CLANG_TIDY "${CLANG_TIDY_PROGRAM}")
endif()


# clazy, Qt's own static analyzer, ships with Qt Creator (Analyze > Clang-Tidy and Clazy).
# Building the "clazy" target runs it on every AsyncAO source file with the checks below.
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
        "--header-filter=.*/cpp/src/.*" "--ignore-dirs=${QT6_INSTALL_PREFIX}" --extra-arg=-Werror)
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
    list(TRANSFORM sources PREPEND "${CMAKE_CURRENT_SOURCE_DIR}/")
    add_custom_target(clazy_${target}
        COMMAND "${CLAZY_PROGRAM}" ${clazy_arguments} --checks=${checks} ${sources}
        COMMENT "clazy: ${target}"
        VERBATIM)
    add_dependencies(clazy clazy_${target})
endfunction()


# Tests run through CTest; Qt Creator lists them in its test panel and runs them with the kit's environment.
# From a command line on Windows, run them from Qt's environment (bin\qtenv2.bat) so the Qt DLLs are found.
enable_testing()


add_subdirectory(src/app)
add_subdirectory(tests)
