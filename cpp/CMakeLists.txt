cmake_minimum_required(VERSION 3.30)

project(AsyncAO
    VERSION 0.1.0
    DESCRIPTION "Attorney Online 2 client"
    HOMEPAGE_URL "https://github.com/SyntaxNyah/AsyncAO"
    LANGUAGES CXX)

set(CMAKE_CXX_EXTENSIONS OFF)

find_package(Qt6 6.12 REQUIRED COMPONENTS Gui Quick)
qt_standard_project_setup(REQUIRES 6.12)

include(GNUInstallDirs)

set(ASYNCAO_SANITIZERS "" CACHE STRING "Sanitizers to build with, e.g. address;undefined")
option(ASYNCAO_CLANG_TIDY "Run clang-tidy on every file as it compiles" OFF)

if(ASYNCAO_CLANG_TIDY)
    cmake_path(GET CMAKE_CXX_COMPILER PARENT_PATH compiler_dir)
    find_program(ASYNCAO_CLANG_TIDY_EXE NAMES clang-tidy HINTS "${compiler_dir}" REQUIRED)
    set(CMAKE_CXX_CLANG_TIDY "${ASYNCAO_CLANG_TIDY_EXE}")
endif()

# Every target links this: the language rules all AsyncAO code follows.
add_library(asyncao_options INTERFACE)
target_compile_features(asyncao_options INTERFACE cxx_std_23)
set(gcc_like "$<CXX_COMPILER_ID:Clang,AppleClang,GNU>")
target_compile_options(asyncao_options INTERFACE
    "$<${gcc_like}:-Wall;-Wextra;-Wpedantic;-Wshadow;-Wnon-virtual-dtor;-Wold-style-cast;-Wimplicit-fallthrough>"
    "$<$<CXX_COMPILER_ID:MSVC>:/W4;/permissive->")
target_compile_definitions(asyncao_options INTERFACE
    QT_NO_CAST_FROM_ASCII
    QT_NO_CAST_TO_ASCII
    QT_NO_CAST_FROM_BYTEARRAY
    QT_NO_URL_CAST_FROM_STRING
    QT_NO_CONTEXTLESS_CONNECT
    QT_NO_FOREACH)
if(ASYNCAO_SANITIZERS)
    list(JOIN ASYNCAO_SANITIZERS "," sanitizer_list)
    target_compile_options(asyncao_options INTERFACE
        "$<${gcc_like}:-fsanitize=${sanitizer_list};-fno-omit-frame-pointer>")
    target_link_options(asyncao_options INTERFACE "$<${gcc_like}:-fsanitize=${sanitizer_list}>")
endif()

# Tests run from the build tree: Windows finds the Qt and compiler runtime DLLs through PATH.
set(ASYNCAO_TEST_ENVIRONMENT "")
if(WIN32)
    cmake_path(GET CMAKE_CXX_COMPILER PARENT_PATH compiler_runtime_dir)
    set(ASYNCAO_TEST_ENVIRONMENT
        "PATH=path_list_prepend:$<TARGET_FILE_DIR:Qt6::Core>"
        "PATH=path_list_prepend:${compiler_runtime_dir}")
endif()

enable_testing()

add_subdirectory(src/app)
