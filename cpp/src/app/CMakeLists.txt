# ao_app is everything but main.cpp, so tests can link it without the executable.

qt_add_library(ao_app STATIC
    aboutmodel.cpp aboutmodel.h
    action.cpp action.h
    areapanel.cpp areapanel.h
    chattext.cpp chattext.h
    connections.cpp connections.h
    courtroom.cpp courtroom.h
    courtroompage.cpp courtroompage.h
    evidence.cpp evidence.h
    inventory.cpp inventory.h
    announcements.cpp announcements.h
    evidencepanel.cpp evidencepanel.h
    evidencepictures.cpp evidencepictures.h
    judgepanel.cpp judgepanel.h
    handlers.cpp handlers.h
    links.cpp links.h
    lettermotion.cpp lettermotion.h
    logfile.cpp logfile.h
    loghandler.cpp loghandler.h
    logpanel.cpp logpanel.h
    mainwindow.cpp mainwindow.h
    media.cpp media.h
    musicpanel.cpp musicpanel.h
    note.cpp note.h
    oocpanel.cpp oocpanel.h
    pairpanel.cpp pairpanel.h
    pathinput.cpp pathinput.h
    playerpanel.cpp playerpanel.h
    positionpanel.cpp positionpanel.h
    positions.cpp positions.h
    panels.cpp panels.h
    panelplaces.cpp panelplaces.h
    panelwindow.cpp panelwindow.h
    panelwindows.cpp panelwindows.h
    pictures.cpp pictures.h
    presence.cpp presence.h
    room.cpp room.h
    savedservers.cpp savedservers.h
    serverlistpage.cpp serverlistpage.h
    serverrows.cpp serverrows.h
    servertext.cpp servertext.h
    session.cpp session.h
    settingspage.cpp settingspage.h
    shoutpanel.cpp shoutpanel.h
    soundpanel.cpp soundpanel.h
    typing.cpp typing.h
    updatepage.cpp updatepage.h
    stylepanel.cpp stylepanel.h
    updates.cpp updates.h
    userstyle.cpp userstyle.h
    volumes.cpp volumes.h
    wardrobepage.cpp wardrobepage.h
    wardrobeview.cpp wardrobeview.h)
target_include_directories(ao_app PUBLIC "${PROJECT_SOURCE_DIR}/src")
target_link_libraries(ao_app
    PUBLIC ao_audio ao_config ao_courtroom ao_identity ao_images ao_look ao_media ao_network ao_passwords ao_presence ao_stage ao_ui ao_update ao_viewport ao_wardrobe Qt6::Core Qt6::Quick
    PRIVATE asyncao_options Qt6::Concurrent)
qt_add_resources(ao_app about_theme
    PREFIX /themes/about
    BASE themes/about
    FILES
        themes/about/base.css
        themes/about/images/mayo.png
        themes/about/layout.html
        themes/about/style.css
        themes/about/tokens.css)
qt_add_resources(ao_app default_theme
    PREFIX /themes/default
    BASE themes/default
    FILES
        themes/default/fonts/Go-Bold.ttf
        themes/default/fonts/Go-LICENSE.txt
        themes/default/fonts/Go-Regular.ttf
        themes/default/fonts/icons.ttf
        themes/default/layout.html
        themes/default/modules/areas.html
        themes/default/modules/close.html
        themes/default/modules/court-state.html
        themes/default/modules/evidence.html
        themes/default/modules/judge.html
        themes/default/modules/face.html
        themes/default/modules/folder-name.html
        themes/default/modules/log.html
        themes/default/modules/music.html
        themes/default/modules/ooc.html
        themes/default/modules/pairing.html
        themes/default/modules/players.html
        themes/default/modules/position.html
        themes/default/modules/search.html
        themes/default/modules/server-tabs.html
        themes/default/modules/shouts.html
        themes/default/modules/style.html
        themes/default/modules/volume.html
        themes/default/modules/waiting-server.html
        themes/default/screens/courtroom.css
        themes/default/screens/courtroom.html
        themes/default/screens/panel.css
        themes/default/screens/panel.html
        themes/default/screens/servers.css
        themes/default/screens/servers.html
        themes/default/screens/settings.css
        themes/default/screens/settings.html
        themes/default/screens/update.css
        themes/default/screens/update.html
        themes/default/screens/wardrobe.css
        themes/default/screens/wardrobe.html
        themes/default/styles/areas.css
        themes/default/styles/controls.css
        themes/default/styles/court-state.css
        themes/default/styles/evidence.css
        themes/default/styles/judge.css
        themes/default/styles/icons.css
        themes/default/styles/log.css
        themes/default/styles/music.css
        themes/default/styles/ooc.css
        themes/default/styles/pairing.css
        themes/default/styles/players.css
        themes/default/styles/position.css
        themes/default/styles/server-tabs.css
        themes/default/styles/shouts.css
        themes/default/styles/style.css
        themes/default/styles/tokens.css
        themes/default/styles/volume.css)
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
    install(FILES themes/default/fonts/Go-LICENSE.txt DESTINATION licenses RENAME Go-fonts.txt)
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
