# SPDX-FileCopyrightText: 2026 SyntaxNyah
# SPDX-License-Identifier: GPL-3.0-or-later

qt_add_library(ao_courtroom STATIC
    assetaddresses.cpp assetaddresses.h
    backgroundfile.cpp backgroundfile.h
    characterfile.cpp characterfile.h
    chatmessage.cpp chatmessage.h
    chatboxlook.cpp chatboxlook.h
    commands.cpp commands.h
    effectfile.cpp effectfile.h
    emote.cpp emote.h
    frameevents.cpp frameevents.h
    inifile.cpp inifile.h
    messageplan.cpp messageplan.h
    messagetext.cpp messagetext.h
    pairgroup.cpp pairgroup.h
    picturescaling.h
    playersession.cpp playersession.h
    serverfeatures.cpp serverfeatures.h
    serverstate.cpp serverstate.h
    serversettings.cpp serversettings.h
    soundlist.cpp soundlist.h
    textmarks.cpp textmarks.h
    serversession.cpp serversession.h)
target_include_directories(ao_courtroom PUBLIC "${PROJECT_SOURCE_DIR}/src")
target_link_libraries(ao_courtroom
    PUBLIC ao_look ao_protocol Qt6::Core Qt6::Gui
    PRIVATE asyncao_options ao_values)
# An object that moves to the courtroom thread cannot have a parent.
asyncao_clazy(ao_courtroom DISABLE ctor-missing-parent-argument)
