# SPDX-FileCopyrightText: 2026 SyntaxNyah
# SPDX-License-Identifier: GPL-3.0-or-later

asyncao_add_test(background LIBRARIES ao_ui)
asyncao_add_test(borderimage LIBRARIES ao_ui)
asyncao_add_test(movingpictures LIBRARIES ao_ui)
asyncao_add_test(css LIBRARIES ao_ui)
asyncao_add_test(effects LIBRARIES ao_ui)
asyncao_add_test(shorthands LIBRARIES ao_ui)
asyncao_add_test(pixels LIBRARIES ao_ui)
# At 100 %, whatever the screen has, and then at the other usual scales.
set_tests_properties(pixels PROPERTIES ENVIRONMENT "QT_ENABLE_HIGHDPI_SCALING=0")
foreach(scale 1.25 1.5 2)
    add_test(NAME pixels_${scale} COMMAND tst_pixels)
    set_tests_properties(pixels_${scale} PROPERTIES ENVIRONMENT "QT_ENABLE_HIGHDPI_SCALING=0;QT_SCALE_FACTOR=${scale}")
endforeach()
asyncao_add_test(text LIBRARIES ao_ui)
asyncao_add_test(inline LIBRARIES ao_ui)
asyncao_add_test(theme LIBRARIES ao_ui Qt6::Concurrent)
asyncao_add_test(controls LIBRARIES ao_ui)
asyncao_add_test(live LIBRARIES ao_ui)
asyncao_add_test(following LIBRARIES ao_ui)
asyncao_add_test(speed LIBRARIES ao_ui Qt6::GuiPrivate)
asyncao_add_test(fonts LIBRARIES ao_ui)
foreach(name fonts following)
    target_compile_definitions(tst_${name} PRIVATE TEST_FONT="${CMAKE_CURRENT_SOURCE_DIR}/fonts/OpenDyslexic-Regular.otf")
endforeach()
target_compile_definitions(
    tst_following PRIVATE OTHER_FONT="${PROJECT_SOURCE_DIR}/src/app/themes/default/fonts/Inter-Regular.ttf")
