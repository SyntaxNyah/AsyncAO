# ao_app is everything but main.cpp, so tests can link it without the executable.

qt_add_library(ao_app STATIC
    aboutmodel.cpp aboutmodel.h
    action.cpp action.h
    areapanel.cpp areapanel.h
    chattext.cpp chattext.h
    chatlogs.cpp chatlogs.h
    clockpanel.cpp clockpanel.h
    connections.cpp connections.h
    desktopnotifier.cpp desktopnotifier.h
    courtroom.cpp courtroom.h
    courtsides.h
    courtview.cpp courtview.h
    courtroompage.cpp courtroompage.h
    chatboxvalues.cpp chatboxvalues.h
    emotepanel.cpp emotepanel.h
    emotepreview.cpp emotepreview.h
    fonts.cpp fonts.h
    pairpreview.cpp pairpreview.h
    pairplacesender.cpp pairplacesender.h
    placeinput.cpp placeinput.h
    demoeditor.cpp demoeditor.h
    demoexport.cpp demoexport.h
    demopage.cpp demopage.h
    demoplayer.cpp demoplayer.h
    demorecord.cpp demorecord.h
    demostage.cpp demostage.h
    effectpanel.cpp effectpanel.h
    entries.cpp entries.h
    menu.cpp menu.h
    hotkeypage.cpp hotkeypage.h
    hotkeys.cpp hotkeys.h
    evidence.cpp evidence.h
    inventory.cpp inventory.h
    announcements.cpp announcements.h
    evidencepanel.cpp evidencepanel.h
    evidencepictures.cpp evidencepictures.h
    judgepanel.cpp judgepanel.h
    handlers.cpp handlers.h
    links.cpp links.h
    releasenotes.cpp releasenotes.h
    lettermotion.cpp lettermotion.h
    logfile.cpp logfile.h
    loghandler.cpp loghandler.h
    logpanel.cpp logpanel.h
    logspage.cpp logspage.h
    mainwindow.cpp mainwindow.h
    media.cpp media.h
    messagesound.cpp messagesound.h
    messagesoundpanel.cpp messagesoundpanel.h
    musicpanel.cpp musicpanel.h
    note.cpp note.h
    notifications.cpp notifications.h
    commandhints.cpp commandhints.h
    commandpanel.cpp commandpanel.h
    extrahosts.cpp extrahosts.h
    knownvalues.cpp knownvalues.h
    offscreenwindow.cpp offscreenwindow.h
    oocpanel.cpp oocpanel.h
    grouppanel.cpp grouppanel.h
    pairpanel.cpp pairpanel.h
    pathdialog.cpp pathdialog.h
    pathinput.cpp pathinput.h
    playerpanel.cpp playerpanel.h
    positionpanel.cpp positionpanel.h
    positions.cpp positions.h
    panel.cpp panel.h
    panels.cpp panels.h
    windowplace.cpp windowplace.h
    panelplaces.cpp panelplaces.h
    panelwindow.cpp panelwindow.h
    panelwindows.cpp panelwindows.h
    pictures.cpp pictures.h
    presence.cpp presence.h
    room.cpp room.h
    savedservers.cpp savedservers.h
    searchfield.cpp searchfield.h
    server.cpp server.h
    scenepanel.cpp scenepanel.h
    serversettingspanel.cpp serversettingspanel.h
    serverlistpage.cpp serverlistpage.h
    serverrows.cpp serverrows.h
    servertext.cpp servertext.h
    session.cpp session.h
    settingspage.cpp settingspage.h
    shoutpanel.cpp shoutpanel.h
    soundpanel.cpp soundpanel.h
    themenotice.cpp themenotice.h
    themes.cpp themes.h
    themespage.cpp themespage.h
    typing.cpp typing.h
    updatepage.cpp updatepage.h
    writingpanel.cpp writingpanel.h
    stagevalues.cpp stagevalues.h
    stageview.cpp stageview.h
    stylepanel.cpp stylepanel.h
    updates.cpp updates.h
    userstyle.cpp userstyle.h
    videofile.cpp videofile.h
    videopreview.cpp videopreview.h
    volumes.cpp volumes.h
    wardrobepage.cpp wardrobepage.h
    wardrobeview.cpp wardrobeview.h)
target_include_directories(ao_app PUBLIC "${PROJECT_SOURCE_DIR}/src")
target_link_libraries(ao_app
    PUBLIC ao_audio ao_config ao_courtroom ao_demo ao_identity ao_images ao_look ao_media ao_network ao_passwords ao_presence ao_stage ao_ui ao_update ao_values ao_viewport ao_wardrobe Qt6::Core Qt6::Quick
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
    modules/hotkeys.html
    modules/folder-name.html
    modules/judge.html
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
    guide/example-chatbox.png
    guide/example-colors.png
    guide/example-left.png
    guide/example-night.png
    guide/example-people.png
    guide/example-playing.png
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
asyncao_theme(starter layout.html my/changes.css subthemes/light/subtheme.css)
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
    MACOSX_BUNDLE ON)     # an .app bundle on macOS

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

if(WIN32)
    FetchContent_GetProperties(qtapng)
    FetchContent_GetProperties(libpng_apng)
    set(repository "${PROJECT_SOURCE_DIR}/..")
    install(FILES "${PROJECT_SOURCE_DIR}/packaging/README.txt" DESTINATION .)
    install(DIRECTORY "${PROJECT_SOURCE_DIR}/packaging/licenses" DESTINATION .)
    install(FILES "${repository}/docs/THIRD-PARTY-LICENSES.md" DESTINATION licenses)
    install(FILES "${repository}/LICENSE" DESTINATION licenses RENAME AsyncAO-AGPL-3.0.txt)
    install(FILES themes/default/fonts/Inter-LICENSE.txt DESTINATION licenses RENAME Inter.txt)
    install(FILES themes/default/fonts/OpenDyslexic-LICENSE.txt DESTINATION licenses RENAME OpenDyslexic.txt)
    install(FILES "${qtkeychain_SOURCE_DIR}/COPYING" DESTINATION licenses RENAME QtKeychain.txt)
    install(FILES "${qtapng_SOURCE_DIR}/LICENSE" DESTINATION licenses RENAME QtApng.txt)
    install(FILES "${libpng_apng_SOURCE_DIR}/LICENSE" DESTINATION licenses RENAME libpng.txt)
endif()


# Qt's offscreen platform lets the start test run without a desktop. The server list screen would fetch the public
# lists, so the test opens another one.

add_test(NAME asyncao.shows_first_frame COMMAND asyncao --exit-after-first-frame --screen settings)

set(start_test_timeout_seconds 30)
set_tests_properties(asyncao.shows_first_frame PROPERTIES
    TIMEOUT ${start_test_timeout_seconds}
    ENVIRONMENT QT_QPA_PLATFORM=offscreen)
