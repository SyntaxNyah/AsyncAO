# The asyncao executable: opens the window and will later wire the modules together.

qt_add_executable(asyncao main.cpp)

set_target_properties(asyncao PROPERTIES
    WIN32_EXECUTABLE ON   # a Windows GUI program: no console window opens with it
    MACOSX_BUNDLE ON)     # an .app bundle on macOS

target_compile_definitions(asyncao PRIVATE ASYNCAO_VERSION="${PROJECT_VERSION}")
target_link_libraries(asyncao PRIVATE asyncao_options ao_platform Qt6::Gui Qt6::Quick)
asyncao_clazy(asyncao)

# On Windows Qt renames main to qMain (QT_NEEDS_QMAIN), which then has no prototype.
if(CMAKE_CXX_COMPILER_ID MATCHES "Clang|GNU")
    set_source_files_properties(main.cpp PROPERTIES
        COMPILE_OPTIONS "-Wno-missing-prototypes;-Wno-missing-declarations")
endif()


# Installing copies the executable and, through Qt's deploy script, the Qt libraries and plugins it needs.

install(TARGETS asyncao
    BUNDLE DESTINATION .
    RUNTIME DESTINATION ${CMAKE_INSTALL_BINDIR})

qt_generate_deploy_app_script(
    TARGET asyncao
    OUTPUT_SCRIPT deploy_script
    NO_UNSUPPORTED_PLATFORM_ERROR)
install(SCRIPT ${deploy_script})


# Start test: the client must open and draw its first frame.
# Qt's offscreen platform draws without a desktop, so the test also runs over SSH and in CI.

add_test(NAME asyncao.shows_first_frame COMMAND asyncao --exit-after-first-frame)

set(start_test_timeout_seconds 30)
set_tests_properties(asyncao.shows_first_frame PROPERTIES
    TIMEOUT ${start_test_timeout_seconds}
    ENVIRONMENT QT_QPA_PLATFORM=offscreen)
