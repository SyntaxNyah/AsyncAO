cmake_minimum_required(VERSION 3.30)

project(AsyncAO
    VERSION 0.1.0
    DESCRIPTION "Attorney Online 2 client"
    HOMEPAGE_URL "https://github.com/SyntaxNyah/AsyncAO"
    LANGUAGES CXX)

set(CMAKE_CXX_STANDARD 23)
set(CMAKE_CXX_STANDARD_REQUIRED ON)
set(CMAKE_CXX_EXTENSIONS OFF)

find_package(Qt6 6.12 REQUIRED COMPONENTS Gui Quick)
qt_standard_project_setup(REQUIRES 6.12)

include(GNUInstallDirs)

option(ASYNCAO_WARNINGS_AS_ERRORS "Treat compiler warnings as errors" OFF)
set(ASYNCAO_SANITIZERS "" CACHE STRING "Sanitizers to build with, e.g. address;undefined")

# Every target links this: one place for the language rules all AsyncAO code follows.
add_library(asyncao_options INTERFACE)
target_compile_options(asyncao_options INTERFACE
    -Wall -Wextra -Wpedantic -Wshadow -Wnon-virtual-dtor -Wold-style-cast -Wimplicit-fallthrough
    $<$<BOOL:${ASYNCAO_WARNINGS_AS_ERRORS}>:-Werror>)
target_compile_definitions(asyncao_options INTERFACE
    QT_NO_CAST_FROM_ASCII
    QT_NO_CAST_TO_ASCII
    QT_NO_CAST_FROM_BYTEARRAY
    QT_NO_URL_CAST_FROM_STRING
    QT_NO_CONTEXTLESS_CONNECT
    QT_NO_FOREACH)
if(ASYNCAO_SANITIZERS)
    list(JOIN ASYNCAO_SANITIZERS "," sanitizer_list)
    target_compile_options(asyncao_options INTERFACE -fsanitize=${sanitizer_list} -fno-omit-frame-pointer)
    target_link_options(asyncao_options INTERFACE -fsanitize=${sanitizer_list})
endif()

enable_testing()

add_subdirectory(src/app)
