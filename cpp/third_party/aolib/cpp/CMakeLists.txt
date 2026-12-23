cmake_minimum_required(VERSION 3.16)

project(aolib_cpp
    VERSION 2.6.9
    DESCRIPTION "Attorney Online 2 protocol in C++ (aolib-cpp)"
    LANGUAGES CXX)

include(GNUInstallDirs)
include(CTest)

set(CMAKE_CXX_STANDARD 17)
set(CMAKE_CXX_STANDARD_REQUIRED ON)
set(CMAKE_CXX_EXTENSIONS OFF)

if(NOT CMAKE_BUILD_TYPE)
    set(CMAKE_BUILD_TYPE Release)
endif()

# ---------------------------------------------------------------------------
# Dependencies (vendored under third_party/).
# ---------------------------------------------------------------------------

# nlohmann/json (header-only).
add_library(nlohmann_json INTERFACE)
target_include_directories(nlohmann_json INTERFACE
    $<BUILD_INTERFACE:${CMAKE_CURRENT_SOURCE_DIR}/third_party>
    $<INSTALL_INTERFACE:${CMAKE_INSTALL_INCLUDEDIR}/third_party>)
set_target_properties(nlohmann_json PROPERTIES EXPORT_NAME json)

# pboettch/json-schema-validator (draft-07, built from vendored sources).
add_library(nlohmann_json_schema STATIC
    third_party/json-schema-validator/json-validator.cpp
    third_party/json-schema-validator/json-uri.cpp
    third_party/json-schema-validator/json-schema-draft7.json.cpp
    third_party/json-schema-validator/json-patch.cpp
    third_party/json-schema-validator/smtp-address-validator.cpp
    third_party/json-schema-validator/string-format-check.cpp)
target_include_directories(nlohmann_json_schema PUBLIC
    $<BUILD_INTERFACE:${CMAKE_CURRENT_SOURCE_DIR}/third_party/json-schema-validator>
    $<INSTALL_INTERFACE:${CMAKE_INSTALL_INCLUDEDIR}/third_party/json-schema-validator>)
target_link_libraries(nlohmann_json_schema PUBLIC nlohmann_json)
set_target_properties(nlohmann_json_schema PROPERTIES
    POSITION_INDEPENDENT_CODE ON
    EXPORT_NAME json-schema)

# ---------------------------------------------------------------------------
# aolib-cpp library.
# ---------------------------------------------------------------------------

file(GLOB AOLIB_SOURCES CONFIGURE_DEPENDS ${CMAKE_CURRENT_SOURCE_DIR}/src/*.cpp)

add_library(aolib-cpp STATIC ${AOLIB_SOURCES})
target_include_directories(aolib-cpp PUBLIC
    $<BUILD_INTERFACE:${CMAKE_CURRENT_SOURCE_DIR}/include>
    $<INSTALL_INTERFACE:${CMAKE_INSTALL_INCLUDEDIR}>)
target_link_libraries(aolib-cpp PUBLIC nlohmann_json_schema)
set_target_properties(aolib-cpp PROPERTIES
    POSITION_INDEPENDENT_CODE ON
    EXPORT_NAME aolib)

# ---------------------------------------------------------------------------
# aolib-gen: code generator, reads ../spec and emits generated sources.
# ---------------------------------------------------------------------------

add_executable(aolib-gen ${CMAKE_CURRENT_SOURCE_DIR}/aolib-gen/main.cpp)
target_include_directories(aolib-gen PRIVATE ${CMAKE_CURRENT_SOURCE_DIR}/third_party)
target_link_libraries(aolib-gen PRIVATE nlohmann_json)

# ---------------------------------------------------------------------------
# Tests.
# ---------------------------------------------------------------------------

if(BUILD_TESTING)
    file(GLOB AOLIB_TEST_SOURCES CONFIGURE_DEPENDS ${CMAKE_CURRENT_SOURCE_DIR}/tests/*.cpp)
    add_executable(aolib-tests ${AOLIB_TEST_SOURCES})
    target_include_directories(aolib-tests PRIVATE ${CMAKE_CURRENT_SOURCE_DIR}/third_party)
    target_link_libraries(aolib-tests PRIVATE aolib-cpp)
    add_test(NAME aolib-tests COMMAND aolib-tests)
endif()

# ---------------------------------------------------------------------------
# Install: `cmake --install` publishes the static library, the headers, and a
# relocatable CMake package config, so consumers get
# `find_package(aolib CONFIG REQUIRED)` and the `aolib::aolib` target (plus its
# vendored deps) from any build.
# ---------------------------------------------------------------------------

install(TARGETS aolib-cpp nlohmann_json_schema nlohmann_json
    EXPORT aolib-targets
    ARCHIVE DESTINATION ${CMAKE_INSTALL_LIBDIR}
    LIBRARY DESTINATION ${CMAKE_INSTALL_LIBDIR}
    RUNTIME DESTINATION ${CMAKE_INSTALL_BINDIR})

install(DIRECTORY include/ DESTINATION ${CMAKE_INSTALL_INCLUDEDIR})

# Vendored headers that the public aolib headers may include.
install(DIRECTORY third_party/nlohmann
    DESTINATION ${CMAKE_INSTALL_INCLUDEDIR}/third_party
    FILES_MATCHING PATTERN "*.hpp")
install(DIRECTORY third_party/json-schema-validator
    DESTINATION ${CMAKE_INSTALL_INCLUDEDIR}/third_party
    FILES_MATCHING PATTERN "*.hpp")

install(EXPORT aolib-targets
    FILE aolib-targets.cmake
    NAMESPACE aolib::
    DESTINATION ${CMAKE_INSTALL_LIBDIR}/cmake/aolib)

include(CMakePackageConfigHelpers)

configure_package_config_file(
    cmake/aolibConfig.cmake.in
    ${CMAKE_CURRENT_BINARY_DIR}/aolibConfig.cmake
    INSTALL_DESTINATION ${CMAKE_INSTALL_LIBDIR}/cmake/aolib)

write_basic_package_version_file(
    ${CMAKE_CURRENT_BINARY_DIR}/aolibConfigVersion.cmake
    VERSION ${PROJECT_VERSION}
    COMPATIBILITY SameMajorVersion)

install(FILES
    ${CMAKE_CURRENT_BINARY_DIR}/aolibConfig.cmake
    ${CMAKE_CURRENT_BINARY_DIR}/aolibConfigVersion.cmake
    DESTINATION ${CMAKE_INSTALL_LIBDIR}/cmake/aolib)
