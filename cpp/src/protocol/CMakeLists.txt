# The protocol module is plain C++ without Qt, so it can be tested and reused without a GUI.

add_library(ao_protocol STATIC
    serverprotocol.cpp serverprotocol.h)
target_include_directories(ao_protocol PUBLIC "${PROJECT_SOURCE_DIR}/src")
target_link_libraries(ao_protocol
    PUBLIC aolib-cpp
    PRIVATE asyncao_options)
asyncao_clazy(ao_protocol)
