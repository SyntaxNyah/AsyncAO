# SPDX-FileCopyrightText: 2026 SyntaxNyah
# SPDX-License-Identifier: GPL-3.0-or-later

foreach(name IN ITEMS looppoints mixer player resampler silence soundfile)
    asyncao_add_test(${name} LIBRARIES ao_audio)
    # The sounds are 2 seconds of a tone of 441 Hz, the right side half as loud.
    target_compile_definitions(tst_${name} PRIVATE SOUND_FILES="${CMAKE_CURRENT_SOURCE_DIR}/files/")
endforeach()
target_include_directories(tst_player PRIVATE "${CMAKE_CURRENT_SOURCE_DIR}")
target_include_directories(tst_soundfile PRIVATE "${CMAKE_CURRENT_SOURCE_DIR}")
target_link_libraries(tst_soundfile PRIVATE Qt6::Concurrent)
