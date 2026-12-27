qt_add_library(ao_identity STATIC
    hardwareid.cpp hardwareid.h)
target_include_directories(ao_identity PUBLIC "${PROJECT_SOURCE_DIR}/src")
target_link_libraries(ao_identity
    PUBLIC Qt6::Core
    PRIVATE asyncao_options)
asyncao_clazy(ao_identity)
