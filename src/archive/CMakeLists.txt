qt_add_library(ao_archive STATIC
    ziparchive.cpp ziparchive.h)
target_include_directories(ao_archive PUBLIC "${PROJECT_SOURCE_DIR}/src")
target_link_libraries(ao_archive
    PUBLIC Qt6::Core
    PRIVATE asyncao_options asyncao_zlib)
asyncao_clazy(ao_archive)
