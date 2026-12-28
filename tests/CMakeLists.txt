# SPDX-FileCopyrightText: 2026 SyntaxNyah
# SPDX-License-Identifier: GPL-3.0-or-later

# One QTest executable per test file; a test links the library it tests, never the app.

find_package(Qt6 6.12 REQUIRED COMPONENTS Test)

qt_add_library(test_without_desktop OBJECT nodesktop.cpp)
target_link_libraries(test_without_desktop PRIVATE asyncao_options Qt6::Core)
# The only fonts of the system that a test sees. The other fonts of the theme must not be among them.
file(COPY "${PROJECT_SOURCE_DIR}/src/app/themes/default/fonts/Inter-Regular.ttf"
          "${PROJECT_SOURCE_DIR}/src/app/themes/default/fonts/Inter-Bold.ttf"
     DESTINATION "${CMAKE_CURRENT_BINARY_DIR}/fonts")
target_compile_definitions(test_without_desktop PRIVATE FONTS_FOLDER="${CMAKE_CURRENT_BINARY_DIR}/fonts")

function(asyncao_add_test name)
    cmake_parse_arguments(PARSE_ARGV 1 test "" "" "LIBRARIES")
    qt_add_executable(tst_${name} tst_${name}.cpp)
    target_link_libraries(tst_${name} PRIVATE asyncao_options test_without_desktop Qt6::Test ${test_LIBRARIES})
    # QTest creates the test class itself, without a parent, and a test outlives the lambdas it connects.
    asyncao_clazy(tst_${name} DISABLE ctor-missing-parent-argument lambda-in-connect)
    add_test(NAME ${name} COMMAND tst_${name})
endfunction()

add_subdirectory(app)
add_subdirectory(archive)
add_subdirectory(audio)
add_subdirectory(config)
add_subdirectory(courtroom)
add_subdirectory(demo)
add_subdirectory(identity)
add_subdirectory(images)
add_subdirectory(look)
add_subdirectory(media)
add_subdirectory(network)
add_subdirectory(passwords)
add_subdirectory(presence)
add_subdirectory(protocol)
add_subdirectory(stage)
add_subdirectory(timing)
add_subdirectory(ui)
add_subdirectory(update)
add_subdirectory(values)
add_subdirectory(viewport)
add_subdirectory(wardrobe)
