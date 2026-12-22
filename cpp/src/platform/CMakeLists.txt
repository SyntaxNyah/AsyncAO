# ao_platform: where the client keeps its data, and the log file.

qt_add_library(ao_platform STATIC
    datafolder.cpp datafolder.h
    logfile.cpp logfile.h
    loghandler.cpp loghandler.h)

target_include_directories(ao_platform PUBLIC "${PROJECT_SOURCE_DIR}/src")
target_link_libraries(ao_platform
    PUBLIC Qt6::Core
    PRIVATE asyncao_options)
asyncao_clazy(ao_platform)
