qt_add_library(ao_config STATIC
    jsonvalue.cpp jsonvalue.h
    setting.h
    settings.cpp settings.h)
target_include_directories(ao_config PUBLIC "${PROJECT_SOURCE_DIR}/src")
target_link_libraries(ao_config
    PUBLIC Qt6::Core
    PRIVATE asyncao_options Qt6::Concurrent)
asyncao_clazy(ao_config)
