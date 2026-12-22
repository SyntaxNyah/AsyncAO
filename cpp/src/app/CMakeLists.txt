qt_add_executable(asyncao main.cpp)

set_target_properties(asyncao PROPERTIES
    WIN32_EXECUTABLE ON
    MACOSX_BUNDLE ON)
target_compile_definitions(asyncao PRIVATE ASYNCAO_VERSION="${PROJECT_VERSION}")
target_link_libraries(asyncao PRIVATE asyncao_options Qt6::Gui Qt6::Quick)

install(TARGETS asyncao
    BUNDLE DESTINATION .
    RUNTIME DESTINATION ${CMAKE_INSTALL_BINDIR})
qt_generate_deploy_app_script(TARGET asyncao OUTPUT_SCRIPT deploy_script NO_UNSUPPORTED_PLATFORM_ERROR)
install(SCRIPT ${deploy_script})

set(start_test_timeout_seconds 30)
add_test(NAME asyncao.shows_first_frame COMMAND asyncao --exit-after-first-frame)
set_tests_properties(asyncao.shows_first_frame PROPERTIES
    TIMEOUT ${start_test_timeout_seconds}
    ENVIRONMENT_MODIFICATION "${ASYNCAO_TEST_ENVIRONMENT};QT_QPA_PLATFORM=set:offscreen")
