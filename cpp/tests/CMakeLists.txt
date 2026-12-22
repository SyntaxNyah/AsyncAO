# One QTest executable per test file; a test links the library it tests, never the app.

find_package(Qt6 6.12 REQUIRED COMPONENTS Test)

function(asyncao_add_test name)
    cmake_parse_arguments(PARSE_ARGV 1 test "" "" "LIBRARIES")
    qt_add_executable(tst_${name} tst_${name}.cpp)
    target_link_libraries(tst_${name} PRIVATE asyncao_options Qt6::Test ${test_LIBRARIES})
    # QTest creates the test class itself, without a parent.
    asyncao_clazy(tst_${name} DISABLE ctor-missing-parent-argument)
    add_test(NAME ${name} COMMAND tst_${name})
endfunction()

add_subdirectory(app)
add_subdirectory(protocol)
