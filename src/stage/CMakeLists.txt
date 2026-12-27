qt_add_library(ao_stage STATIC
    background.cpp background.h
    comments.cpp comments.h
    figurelayer.cpp figurelayer.h
    music.cpp music.h
    preparedmessage.cpp preparedmessage.h
    sceneeffects.cpp sceneeffects.h
    shown.h
    sounds.cpp sounds.h
    sprites.cpp sprites.h
    scaling.h
    stage.cpp stage.h
    textprogress.cpp textprogress.h
    viewports.h)
target_include_directories(ao_stage PUBLIC "${PROJECT_SOURCE_DIR}/src")
target_link_libraries(ao_stage
    PUBLIC ao_audio ao_courtroom ao_images ao_media ao_timing ao_viewport Qt6::Core
    PRIVATE asyncao_options ao_values Qt6::Concurrent)
asyncao_clazy(ao_stage)
