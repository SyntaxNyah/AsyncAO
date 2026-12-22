asyncao_add_test(serverprotocol LIBRARIES ao_protocol)
target_compile_definitions(tst_serverprotocol PRIVATE
    AOLIB_VECTORS_FILE="${aolib_SOURCE_DIR}/conformance/vectors.json")
