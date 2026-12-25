qt_add_library(ao_demo STATIC
    demo.cpp demo.h
    demofile.cpp demofile.h
    scriptchanges.cpp scriptchanges.h)
target_include_directories(ao_demo PUBLIC "${PROJECT_SOURCE_DIR}/src")
target_link_libraries(ao_demo
    PUBLIC ao_courtroom Qt6::Core
    PRIVATE asyncao_options)
asyncao_clazy(ao_demo)
