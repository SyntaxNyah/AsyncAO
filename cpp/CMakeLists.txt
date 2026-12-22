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

# Qt Quick draws the interface. qt_standard_project_setup turns on moc for QObject classes
# and puts the executables in the root of the build folder.
find_package(Qt6 6.12 REQUIRED COMPONENTS Gui Quick)
qt_standard_project_setup(REQUIRES 6.12)

# Standard install folder names (bin, lib, ...), used by install() in src/app.
include(GNUInstallDirs)


# Build options. Set them in Qt Creator's CMake settings or with -D on the command line.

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
        -Wimplicit-fallthrough) # a switch case runs into the next one without [[fallthrough]]
elseif(MSVC)
    target_compile_options(asyncao_options INTERFACE /W4 /permissive-)
endif()

# Qt converts between text types silently by default. These make every conversion explicit,
# so the encoding is always chosen on purpose, and forbid connect() without a receiver object,
# whose lambda would outlive what it captures.
target_compile_definitions(asyncao_options INTERFACE
    QT_NO_CAST_FROM_ASCII
    QT_NO_CAST_TO_ASCII
    QT_NO_CAST_FROM_BYTEARRAY
    QT_NO_URL_CAST_FROM_STRING
    QT_NO_CONTEXTLESS_CONNECT
    QT_NO_FOREACH)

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


# Tests.

enable_testing()

# On Windows a program finds its DLLs through PATH. Qt Creator adds the kit's folders when it runs
# a test, but plain ctest does not, so every test gets Qt's and the compiler's runtime folders here.
set(ASYNCAO_TEST_ENVIRONMENT "")
if(WIN32)
    get_target_property(qt_core_dll Qt6::Core IMPORTED_LOCATION_RELEASE)
    cmake_path(GET qt_core_dll PARENT_PATH qt_runtime_folder)
    cmake_path(GET CMAKE_CXX_COMPILER PARENT_PATH compiler_runtime_folder)
    list(APPEND ASYNCAO_TEST_ENVIRONMENT
        "PATH=path_list_prepend:${qt_runtime_folder}"
        "PATH=path_list_prepend:${compiler_runtime_folder}")
endif()


add_subdirectory(src/app)
