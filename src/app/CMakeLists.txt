# SPDX-FileCopyrightText: 2026 SyntaxNyah
# SPDX-License-Identifier: GPL-3.0-or-later

# ao_app is everything but main.cpp, so tests can link it without the executable.

qt_add_library(ao_app STATIC
    aboutmodel.cpp aboutmodel.h
    areapart.cpp areapart.h
    chattext.cpp chattext.h
    chatlogs.cpp chatlogs.h
    clocktexts.cpp clocktexts.h
    connections.cpp connections.h
    desktopnotifier.cpp desktopnotifier.h
    courtroom.cpp courtroom.h
    courtsides.h
    courtstate.h
    courtview.cpp courtview.h
    courtroompage.cpp courtroompage.h
    chatboxvalues.cpp chatboxvalues.h
    emotepart.cpp emotepart.h
    emotepreview.cpp emotepreview.h
    fonts.cpp fonts.h
    pairpreview.cpp pairpreview.h
    pairing.h
    pairplacesender.cpp pairplacesender.h
    placeinput.cpp placeinput.h
    demoeditor.cpp demoeditor.h
    demoexport.cpp demoexport.h
    demopage.cpp demopage.h
    demoplayer.cpp demoplayer.h
    demorecord.cpp demorecord.h
    demostage.cpp demostage.h
    effectpart.cpp effectpart.h
    entries.cpp entries.h
    openstate.cpp openstate.h
    hotkeybuttons.cpp hotkeybuttons.h
    hotkeypage.cpp hotkeypage.h
    hotkeys.cpp hotkeys.h
    evidence.cpp evidence.h
    inventory.cpp inventory.h
    announcements.cpp announcements.h
    evidencepart.cpp evidencepart.h
    evidencepictures.cpp evidencepictures.h
    judgepart.cpp judgepart.h
    handlers.cpp handlers.h
    linkquestion.cpp linkquestion.h
    links.cpp links.h
    releasenotes.cpp releasenotes.h
    lettermotion.cpp lettermotion.h
    logfile.cpp logfile.h
    loghandler.cpp loghandler.h
    accounts.cpp accounts.h
    accountspage.cpp accountspage.h
    login.cpp login.h
    loginpart.cpp loginpart.h
    logpart.cpp logpart.h
    logspage.cpp logspage.h
    mainwindow.cpp mainwindow.h
    media.cpp media.h
    messagesoundchoice.cpp messagesoundchoice.h
    messagesoundpart.cpp messagesoundpart.h
    musicpart.cpp musicpart.h
    note.cpp note.h
    notifications.cpp notifications.h
    commandhints.cpp commandhints.h
    commandpart.cpp commandpart.h
    extrahosts.cpp extrahosts.h
    knownvalues.cpp knownvalues.h
    offscreenwindow.cpp offscreenwindow.h
    oocpart.cpp oocpart.h
    grouppart.cpp grouppart.h
    pairpart.cpp pairpart.h
    packages.cpp packages.h
    pathdialog.cpp pathdialog.h
    pathinput.cpp pathinput.h
    playerpart.cpp playerpart.h
    positionpart.cpp positionpart.h
    positions.cpp positions.h
    courtroompart.cpp courtroompart.h
    courtroomparts.cpp courtroomparts.h
    windowplace.cpp windowplace.h
    panelplaces.cpp panelplaces.h
    panelwindow.cpp panelwindow.h
    panelwindows.cpp panelwindows.h
    pictures.cpp pictures.h
    presence.cpp presence.h
    proxysettings.cpp proxysettings.h
    room.cpp room.h
    savedservers.cpp savedservers.h
    searchtext.cpp searchtext.h
    server.cpp server.h
    scenepart.cpp scenepart.h
    serversettingspart.cpp serversettingspart.h
    serverlistpage.cpp serverlistpage.h
    serverrows.cpp serverrows.h
    servertext.cpp servertext.h
    session.cpp session.h
    settingspage.cpp settingspage.h
    shoutpart.cpp shoutpart.h
    shownevidence.h
    soundpart.cpp soundpart.h
    themenotice.cpp themenotice.h
    themes.cpp themes.h
    themespage.cpp themespage.h
    typing.cpp typing.h
    updatepage.cpp updatepage.h
    markpart.cpp markpart.h
    writingpart.cpp writingpart.h
    stageoptions.cpp stageoptions.h
    stagevalues.cpp stagevalues.h
    stageview.cpp stageview.h
    stylepart.cpp stylepart.h
    updates.cpp updates.h
    userstyle.cpp userstyle.h
    videofile.cpp videofile.h
    videopreview.cpp videopreview.h
    volumes.cpp volumes.h
    wardrobepage.cpp wardrobepage.h
    wardrobeview.cpp wardrobeview.h)
target_include_directories(ao_app PUBLIC "${PROJECT_SOURCE_DIR}/src")
target_link_libraries(ao_app
    PUBLIC ao_audio ao_config ao_courtroom ao_demo ao_identity ao_images ao_look ao_media ao_network ao_passwords ao_presence ao_protocol ao_stage ao_timing ao_ui ao_update ao_values ao_viewport ao_wardrobe Qt6::Core Qt6::Quick
    PRIVATE asyncao_options Qt6::Concurrent Qt6::GuiPrivate Qt6::Multimedia)
if(WIN32)
    # The notifications of Windows.
    target_link_libraries(ao_app PRIVATE runtimeobject)
endif()

# The themes. Each one in the program is complete; here the others only have the files in which they differ from the
# default theme.

set(theme_files
    fonts/Inter-Bold.ttf
    fonts/Inter-LICENSE.txt
    fonts/Inter-Regular.ttf
    fonts/OpenDyslexic-LICENSE.txt
    fonts/OpenDyslexic-Regular.otf
    fonts/icons.ttf
    images/mayo.png
    layout.html
    modules/areas.html
    modules/close.html
    modules/commands.html
    modules/court-state.html
    modules/effects.html
    modules/emote-preview.html
    modules/evidence.html
    modules/face.html
    modules/hotkey-buttons.html
    modules/hotkeys.html
    modules/insert.html
    modules/marks.html
    modules/moments.html
    modules/folder-name.html
    modules/judge.html
    modules/login.html
    modules/log.html
    modules/log-lines.html
    modules/music.html
    modules/ooc.html
    modules/ooc-lines.html
    modules/pair-invitation.html
    modules/pairing.html
    modules/players.html
    modules/connection.html
    modules/notice.html
    modules/position.html
    modules/text-color.html
    modules/search.html
    modules/server-notices.html
    modules/server-settings.html
    modules/server-tabs.html
    modules/start-menu.html
    modules/shouts.html
    modules/sounds.html
    modules/stage.html
    modules/style.html
    modules/volume.html
    modules/waiting-server.html
    my/changes.css
    screens/about.css
    screens/about.html
    screens/courtroom.css
    screens/courtroom.html
    screens/demo.css
    screens/demo.html
    screens/logs.css
    screens/logs.html
    screens/panel.css
    screens/panel.html
    screens/recording.css
    screens/recording.html
    screens/servers.css
    screens/servers.html
    screens/settings.css
    screens/settings.html
    screens/update.css
    screens/update.html
    screens/wardrobe.css
    screens/wardrobe.html
    styles/areas.css
    styles/commands.css
    styles/controls.css
    styles/court-state.css
    styles/emote-preview.css
    styles/evidence.css
    styles/hotkeys.css
    styles/icons.css
    styles/judge.css
    styles/login.css
    styles/marks.css
    styles/log.css
    styles/music.css
    styles/ooc.css
    styles/pairing.css
    styles/players.css
    styles/connection.css
    styles/notice.css
    styles/position.css
    styles/writing.css
    styles/server-notices.css
    styles/server-settings.css
    styles/server-tabs.css
    styles/shouts.css
    styles/sounds.css
    styles/stage.css
    styles/style.css
    styles/tokens.css
    styles/volume.css
    subthemes/opendyslexic/subtheme.css)

# The guide for those who make themes. The program guide_pictures of the tests draws its pictures.
set(guide_files
    README.md
    guide/courtroom.png
    guide/example-ao2.png
    guide/example-chatbox.png
    guide/example-colors.png
    guide/example-dialog.png
    guide/example-emote.png
    guide/example-emotes.png
    guide/example-left.png
    guide/example-line.png
    guide/example-locked.png
    guide/example-log.png
    guide/example-menu.png
    guide/example-music.png
    guide/example-names.png
    guide/example-narrow.png
    guide/example-night.png
    guide/example-people.png
    guide/example-playing.png
    guide/example-pull.png
    guide/example-sliders.png
    guide/example-tabs.png
    guide/example-tiny-servers.png
    guide/example-tiny.png
    guide/layout-cards.png
    guide/layout-column.png
    guide/layout-ends.png
    guide/layout-over.png
    guide/layout-page.png
    guide/layout-rest.png
    guide/layout-room.png
    guide/layout-row.png
    guide/layout-scroll.png
    guide/layout-text.png
    guide/look-boxes.png
    guide/parts-buttons.png
    guide/parts-fields.png
    guide/parts-icons.png
    guide/parts-switch.png)
list(TRANSFORM guide_files PREPEND "themes/guide/")

function(asyncao_theme name)
    set(own_files ${ARGN})
    set(shared_files ${theme_files})
    list(REMOVE_ITEM shared_files ${own_files})
    list(TRANSFORM own_files PREPEND "themes/${name}/")
    list(TRANSFORM shared_files PREPEND "themes/default/")
    qt_add_resources(ao_app ${name}_theme PREFIX /themes/${name} BASE themes/${name} FILES ${own_files})
    if(shared_files)
        qt_add_resources(ao_app ${name}_theme_shared PREFIX /themes/${name} BASE themes/default FILES ${shared_files})
    endif()
    qt_add_resources(ao_app ${name}_theme_guide PREFIX /themes/${name} BASE themes/guide FILES ${guide_files})
endfunction()

asyncao_theme(default ${theme_files})
asyncao_theme(square layout.html styles/square.css)
asyncao_theme(starter layout.html subthemes/light/subtheme.css)
qt_add_resources(ao_app notice_theme
    PREFIX /themes/notice
    BASE themes/notice
    FILES
        themes/notice/layout.html
        themes/notice/notice.css)
qt_add_resources(ao_app notice_theme_fonts
    PREFIX /themes/notice
    BASE themes/default
    FILES
        themes/default/fonts/Inter-Bold.ttf
        themes/default/fonts/Inter-Regular.ttf)

# A window is not made with a parent.
asyncao_clazy(ao_app DISABLE ctor-missing-parent-argument)

qt_add_executable(asyncao main.cpp)

set_target_properties(asyncao PROPERTIES
    WIN32_EXECUTABLE ON   # a Windows GUI program: no console window opens with it
    MACOSX_BUNDLE ON      # an .app bundle on macOS
    MACOSX_BUNDLE_GUI_IDENTIFIER io.github.SyntaxNyah.AsyncAO.Qt
    MACOSX_BUNDLE_BUNDLE_NAME AsyncAO)

if(ASYNCAO_PORTABLE)
    set(ASYNCAO_PORTABLE_VALUE true)
else()
    set(ASYNCAO_PORTABLE_VALUE false)
endif()
# A release shows its own version, a development build that of the project.
if(ASYNCAO_RELEASE_VERSION)
    set(ASYNCAO_SHOWN_VERSION "${ASYNCAO_RELEASE_VERSION}")
else()
    set(ASYNCAO_SHOWN_VERSION "${PROJECT_VERSION}")
endif()
configure_file(buildconfig.h.in "${CMAKE_CURRENT_BINARY_DIR}/include/app/buildconfig.h" @ONLY)
target_include_directories(asyncao PRIVATE "${CMAKE_CURRENT_BINARY_DIR}/include")
target_link_libraries(asyncao PRIVATE asyncao_options ao_app Qt6::Gui Qt6::Quick)
asyncao_clazy(asyncao)

# On Windows Qt renames main to qMain (QT_NEEDS_QMAIN), which then has no prototype.
if(CMAKE_CXX_COMPILER_ID MATCHES "Clang|GNU")
    set_source_files_properties(main.cpp PROPERTIES
        COMPILE_OPTIONS "-Wno-missing-prototypes;-Wno-missing-declarations")
endif()


# Installing also copies the Qt libraries and plugins the executable needs.

install(TARGETS asyncao
    BUNDLE DESTINATION .
    RUNTIME DESTINATION ${CMAKE_INSTALL_BINDIR})

if(WIN32)
    # Not wanted: the servers for debugging QML, touch without a window system, and OpenGL, which is not used here.
    set(deploy_options --skip-plugin-types qmltooling,generic --no-opengl-sw)
endif()
qt_generate_deploy_app_script(
    TARGET asyncao
    OUTPUT_SCRIPT deploy_script
    NO_TRANSLATIONS
    NO_UNSUPPORTED_PLATFORM_ERROR
    DEPLOY_TOOL_OPTIONS ${deploy_options})
install(SCRIPT ${deploy_script})

# The licences of everything in the package.
if(WIN32)
    set(licenses_folder licenses)
    install(FILES "${PROJECT_SOURCE_DIR}/packaging/README.txt" DESTINATION .)
elseif(APPLE)
    set(licenses_folder asyncao.app/Contents/Resources/licenses)
else()
    set(licenses_folder share/doc/asyncao)
endif()
FetchContent_GetProperties(qtapng)
FetchContent_GetProperties(libpng_apng)
install(DIRECTORY "${PROJECT_SOURCE_DIR}/packaging/licenses/" DESTINATION ${licenses_folder})
install(FILES "${PROJECT_SOURCE_DIR}/docs/THIRD-PARTY-LICENSES.md" DESTINATION ${licenses_folder})
install(FILES "${PROJECT_SOURCE_DIR}/LICENSE" DESTINATION ${licenses_folder} RENAME AsyncAO-GPL-3.0.txt)
install(FILES themes/default/fonts/Inter-LICENSE.txt DESTINATION ${licenses_folder} RENAME Inter.txt)
install(FILES themes/default/fonts/OpenDyslexic-LICENSE.txt DESTINATION ${licenses_folder} RENAME OpenDyslexic.txt)
install(FILES "${aolib_SOURCE_DIR}/cpp/LICENSE" DESTINATION ${licenses_folder} RENAME aolib.txt)
install(FILES "${qtkeychain_SOURCE_DIR}/COPYING" DESTINATION ${licenses_folder} RENAME QtKeychain.txt)
install(FILES "${qtapng_SOURCE_DIR}/LICENSE" DESTINATION ${licenses_folder} RENAME QtApng.txt)
install(FILES "${libpng_apng_SOURCE_DIR}/LICENSE" DESTINATION ${licenses_folder} RENAME libpng.txt)


# Qt's offscreen platform lets the start test run without a desktop. The server list screen would fetch the public
# lists, so the test opens another one.

add_test(NAME asyncao.shows_first_frame COMMAND asyncao --exit-after-first-frame --screen settings)

set(start_test_timeout_seconds 30)
set_tests_properties(asyncao.shows_first_frame PROPERTIES
    TIMEOUT ${start_test_timeout_seconds}
    ENVIRONMENT QT_QPA_PLATFORM=offscreen)
