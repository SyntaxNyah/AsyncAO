qt_add_library(ao_config STATIC
    damagedfile.cpp damagedfile.h
    jsonformat.cpp jsonformat.h
    settings.cpp settings.h)
target_include_directories(ao_config PUBLIC "${PROJECT_SOURCE_DIR}/src")
target_link_libraries(ao_config
    PUBLIC ao_network ao_values Qt6::Core
    PRIVATE asyncao_options)
asyncao_clazy(ao_config)
