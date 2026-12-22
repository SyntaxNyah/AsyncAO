# AsyncAO, the C++/Qt port.
# Open this file in Qt Creator with a Qt 6.12 kit; the kit tells CMake where Qt and the compiler are.

cmake_minimum_required(VERSION 3.30)

project(AsyncAO
    VERSION 0.1.0
    DESCRIPTION "Attorney Online 2 client"
    HOMEPAGE_URL "https://github.com/SyntaxNyah/AsyncAO"
    LANGUAGES CXX)

# Standard C++23, without compiler extensions (-std=c++23 rather than -std=gnu++23).
set(CMAKE_CXX_STANDARD 23)
set(CMAKE_CXX_STANDARD_REQUIRED ON)
set(CMAKE_CXX_EXTENSIONS OFF)

# Qt Quick draws the interface. qt_standard_project_setup turns on moc, includes GNUInstallDirs,
# puts Windows executables next to each other in the build folder and opts into Qt 6.12's CMake policies.
find_package(Qt6 6.12 REQUIRED COMPONENTS Gui Quick)
qt_standard_project_setup(REQUIRES 6.12)


# Build options. Set them in Qt Creator's CMake settings or with -D on the command line.

option(ASYNCAO_CLANG_TIDY "Run clang-tidy on every file while compiling" OFF)
set(ASYNCAO_SANITIZERS "" CACHE STRING "Sanitizers to build with, for example address;undefined")


# Compiler settings for all AsyncAO code.
# asyncao_options builds nothing; a target that links it gets these warnings and definitions.

add_library(asyncao_options INTERFACE)

if(CMAKE_CXX_COMPILER_ID MATCHES "Clang|GNU")
    target_compile_options(asyncao_options INTERFACE
        -Wall -Wextra -Wpedantic
        -Wshadow                # a name hides another one in an outer scope
        -Wnon-virtual-dtor      # a class with virtual functions has a non-virtual destructor
        -Wold-style-cast        # (int)x instead of static_cast<int>(x)
        -Wimplicit-fallthrough) # a switch case runs into the next one without [[fallthrough]]
elseif(MSVC)
    target_compile_options(asyncao_options INTERFACE /W4 /permissive-)
endif()

# Qt's strict mode for 6.12: removes APIs deprecated up to 6.12 and Qt's error-prone conveniences
# (implicit text conversions, foreach, connect() without a receiver object, ...).
# Two more that strict mode leaves out:
# QT_NO_CAST_FROM_ASCII makes every char* to QString conversion name its encoding;
# QT_NO_KEYWORDS removes the signals/slots/emit macros, so Q_SIGNALS/Q_SLOTS/Q_EMIT are used
# and no library's own "signals" or "emit" names can clash with Qt's.
target_compile_definitions(asyncao_options INTERFACE
    QT_ENABLE_STRICT_MODE_UP_TO=0x060C00
    QT_NO_CAST_FROM_ASCII
    QT_NO_KEYWORDS)

# QT_USE_QSTRINGBUILDER: a + b + c on strings allocates once instead of once per +.
#   Its trap: "auto s = a + b;" keeps the unfinished builder, so name the type: "QString s = a + b;".
# QT_MESSAGELOGCONTEXT: release builds keep file, line and function in qWarning/qCritical messages.
# QT_STRICT_QLIST_ITERATORS: on by default everywhere but Windows; a raw pointer no longer converts
#   to a QList iterator, so Windows rejects the same code Linux and macOS do.
target_compile_definitions(asyncao_options INTERFACE
    QT_USE_QSTRINGBUILDER
    QT_MESSAGELOGCONTEXT
    QT_STRICT_QLIST_ITERATORS)

if(ASYNCAO_SANITIZERS)
    list(JOIN ASYNCAO_SANITIZERS "," sanitizers)
    target_compile_options(asyncao_options INTERFACE -fsanitize=${sanitizers} -fno-omit-frame-pointer)
    target_link_options(asyncao_options INTERFACE -fsanitize=${sanitizers})
endif()

if(ASYNCAO_CLANG_TIDY)
    # clang-tidy ships next to clang, so look in the compiler's folder first.
    cmake_path(GET CMAKE_CXX_COMPILER PARENT_PATH compiler_folder)
    find_program(CLANG_TIDY_PROGRAM clang-tidy HINTS "${compiler_folder}" REQUIRED)
    set(CMAKE_CXX_CLANG_TIDY "${CLANG_TIDY_PROGRAM}")
endif()


# Tests run through CTest; Qt Creator lists them in its test panel and runs them with the kit's environment.
# From a command line on Windows, run them from Qt's environment (bin\qtenv2.bat) so the Qt DLLs are found.
enable_testing()


add_subdirectory(src/app)
