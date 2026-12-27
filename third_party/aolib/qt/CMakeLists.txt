cmake_minimum_required(VERSION 3.21)

project(aolib_qt
    VERSION 2.6.9
    DESCRIPTION "Attorney Online 2 protocol for Qt (aolib-qt)"
    LANGUAGES CXX)

include(GNUInstallDirs)

set(CMAKE_CXX_STANDARD 23)
set(CMAKE_CXX_STANDARD_REQUIRED ON)
set(CMAKE_CXX_EXTENSIONS OFF)

find_package(Qt6 6.5 REQUIRED COMPONENTS Core)

set(CMAKE_AUTOMOC ON)

add_library(aolib-qt STATIC
    include/ao2/codec.h
    include/ao2/packets.h
    src/codec.cpp
    src/codecs.cpp
    src/fanta_text.cpp
    src/json_reader.cpp
    src/json_writer.cpp
    src/playermark.cpp
    src/status.cpp
    src/text_reader.cpp
    src/text_writer.cpp
    src/generated/read_json.cpp
    src/generated/read_text.cpp
    src/generated/write_json.cpp
    src/generated/write_text.cpp)
add_library(aolib::qt ALIAS aolib-qt)

target_include_directories(aolib-qt
    PUBLIC
        $<BUILD_INTERFACE:${CMAKE_CURRENT_SOURCE_DIR}/include>
        $<INSTALL_INTERFACE:${CMAKE_INSTALL_INCLUDEDIR}>
    PRIVATE
        ${CMAKE_CURRENT_SOURCE_DIR}/src)
target_link_libraries(aolib-qt PUBLIC Qt6::Core)
set_target_properties(aolib-qt PROPERTIES POSITION_INDEPENDENT_CODE ON EXPORT_NAME qt)

if(CMAKE_SOURCE_DIR STREQUAL CMAKE_CURRENT_SOURCE_DIR)
    option(AOLIB_QT_BUILD_TESTS "Build the aolib-qt tests" ON)
endif()

if(AOLIB_QT_BUILD_TESTS)
    enable_testing()
    add_subdirectory(tests)
endif()

install(TARGETS aolib-qt ARCHIVE DESTINATION ${CMAKE_INSTALL_LIBDIR})
install(DIRECTORY include/ DESTINATION ${CMAKE_INSTALL_INCLUDEDIR})
