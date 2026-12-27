asyncao_add_test(serverprotocol LIBRARIES ao_protocol)
target_compile_definitions(tst_serverprotocol PRIVATE
    AOLIB_VECTORS_FILE="${PROJECT_SOURCE_DIR}/third_party/aolib/conformance/vectors.json")
