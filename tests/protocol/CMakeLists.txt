# SPDX-FileCopyrightText: 2026 SyntaxNyah
# SPDX-License-Identifier: GPL-3.0-or-later

asyncao_add_test(serverprotocol LIBRARIES ao_protocol)
target_compile_definitions(tst_serverprotocol PRIVATE
    AOLIB_VECTORS_FILE="${PROJECT_SOURCE_DIR}/third_party/aolib/conformance/vectors.json")
