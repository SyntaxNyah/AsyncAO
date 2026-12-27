# Animated PNG for Qt: the QtApng plugin, linked into the program, with the current libpng.
# Qt's own libpng cannot read these files, and the one that comes with the plugin lacks security fixes.
enable_language(C)  # libpng is written in C
find_package(Git REQUIRED)

# Our checks are for our own code.
set(CMAKE_CXX_CLANG_TIDY "")
set(CMAKE_COMPILE_WARNING_AS_ERROR OFF)

# "git apply" does nothing in a folder that it takes for a part of our own repository, so it must not find that.
set(apply_patch "${CMAKE_COMMAND}" -E env "GIT_CEILING_DIRECTORIES=${FETCHCONTENT_BASE_DIR}"
    "${GIT_EXECUTABLE}" apply)

FetchContent_Declare(libpng_apng
    URL https://github.com/pnggroup/libpng/archive/refs/tags/v1.6.59.tar.gz
    URL_HASH SHA256=2540302a1844ad2b2b501977abecfa850f265f97b78f065a712ab4074a89f5b5
    PATCH_COMMAND ${apply_patch} -p0 "${CMAKE_CURRENT_SOURCE_DIR}/libpng-apng.patch"
    SOURCE_SUBDIR not-used)  # we build the few files that are needed ourselves
FetchContent_Declare(qtapng
    URL https://github.com/jurplel/QtApng/archive/refs/tags/1.3.0.tar.gz
    URL_HASH SHA256=f1d3be3489f758efe1a8f12118a212febbe611aa670af32e0159fa3c1feab2a6
    PATCH_COMMAND ${apply_patch} "${CMAKE_CURRENT_SOURCE_DIR}/qtapng.patch"
    SOURCE_SUBDIR not-used)
FetchContent_MakeAvailable(libpng_apng qtapng)

# Git reports nothing when it skips a patch, so look for a line of each in the sources.
function(require_patched file line)
    file(STRINGS "${file}" found REGEX "${line}")
    if(NOT found)
        message(FATAL_ERROR "Our patch is missing in ${file}. Delete ${FETCHCONTENT_BASE_DIR} and configure again.")
    endif()
endfunction()
require_patched("${libpng_apng_SOURCE_DIR}/pngread.c" "png_read_frame_head")
require_patched("${qtapng_SOURCE_DIR}/src/plugins/imageformats/apng/apngreader.cpp" "allocationLimit")

add_library(png_apng STATIC)
foreach(file png pngerror pngget pngmem pngpread pngread pngrio pngrtran pngrutil pngset pngtrans pngwio pngwrite
        pngwtran pngwutil arm/arm_init arm/filter_neon_intrinsics arm/palette_neon_intrinsics
        intel/intel_init intel/filter_sse2_intrinsics)
    target_sources(png_apng PRIVATE "${libpng_apng_SOURCE_DIR}/${file}.c")
endforeach()
configure_file("${libpng_apng_SOURCE_DIR}/scripts/pnglibconf.h.prebuilt" "${CMAKE_CURRENT_BINARY_DIR}/pnglibconf.h"
    COPYONLY)
target_include_directories(png_apng PUBLIC "${libpng_apng_SOURCE_DIR}" "${CMAKE_CURRENT_BINARY_DIR}")
target_compile_definitions(png_apng PRIVATE PNG_INTEL_SSE)
# Hidden, so that Qt never finds these functions in place of those in its own libpng.
set_target_properties(png_apng PROPERTIES C_VISIBILITY_PRESET hidden)

target_link_libraries(png_apng PUBLIC asyncao_zlib)

set(plugin "${qtapng_SOURCE_DIR}/src/plugins/imageformats/apng")
add_library(qapng STATIC
    "${plugin}/apngimagehandler.cpp" "${plugin}/apngimagehandler_p.h"
    "${plugin}/apngimageplugin.cpp" "${plugin}/apngimageplugin.h"
    "${plugin}/apngreader.cpp" "${plugin}/apngreader_p.h")
set_target_properties(qapng PROPERTIES AUTOMOC ON)
target_compile_definitions(qapng PRIVATE QT_STATICPLUGIN)
target_link_libraries(qapng PRIVATE Qt6::Gui png_apng)
