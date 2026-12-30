# SPDX-FileCopyrightText: 2026 SyntaxNyah
# SPDX-License-Identifier: GPL-3.0-or-later

qt_add_library(ao_audio STATIC
    decoder.cpp decoder.h
    frame.h
    looppoints.cpp looppoints.h
    mixer.cpp mixer.h
    output.cpp output.h
    audioplayer.cpp audioplayer.h
    resampler.cpp resampler.h
    ring.h
    silence.cpp silence.h
    songreader.cpp songreader.h
    songfeed.cpp songfeed.h
    soundfile.cpp soundfile.h
    soundreader.cpp soundreader.h)
target_include_directories(ao_audio PUBLIC "${PROJECT_SOURCE_DIR}/src")
target_link_libraries(ao_audio
    PUBLIC ao_media ao_timing Qt6::Core Qt6::Multimedia
    PRIVATE asyncao_options)
# An object that moves to another thread cannot have a parent.
asyncao_clazy(ao_audio DISABLE ctor-missing-parent-argument)
