qt_add_library(ao_courtroom STATIC
    assetaddresses.cpp assetaddresses.h
    characterfile.cpp characterfile.h
    chatmessage.cpp chatmessage.h
    inifile.cpp inifile.h
    messagetext.cpp messagetext.h
    playersession.cpp playersession.h
    serverfeatures.cpp serverfeatures.h
    serverstate.cpp serverstate.h
    serversession.cpp serversession.h)
target_include_directories(ao_courtroom PUBLIC "${PROJECT_SOURCE_DIR}/src")
target_link_libraries(ao_courtroom
    PUBLIC ao_protocol Qt6::Core Qt6::Gui
    PRIVATE asyncao_options)
# An object that moves to the courtroom thread cannot have a parent.
asyncao_clazy(ao_courtroom DISABLE ctor-missing-parent-argument)
