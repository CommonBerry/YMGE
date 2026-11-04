cmake_minimum_required(VERSION 3.20)

# Single source of truth for the release version: the same file is embedded by
# the Go tools (compiler/internal/version) and read here for libbym.
file(READ "${CMAKE_CURRENT_SOURCE_DIR}/compiler/internal/version/VERSION" YMGE_VERSION_RAW)
string(STRIP "${YMGE_VERSION_RAW}" YMGE_VERSION)

project(YMGE
  VERSION ${YMGE_VERSION}
  DESCRIPTION "YMGL / YMAS / BYM audio ecosystem"
  LANGUAGES CXX)

set(CMAKE_CXX_STANDARD 20)
set(CMAKE_CXX_STANDARD_REQUIRED ON)
set(CMAKE_CXX_EXTENSIONS OFF)
set(CMAKE_EXPORT_COMPILE_COMMANDS ON)

if(NOT CMAKE_BUILD_TYPE AND NOT CMAKE_CONFIGURATION_TYPES)
  set(CMAKE_BUILD_TYPE "Debug" CACHE STRING "Build type" FORCE)
endif()

include(GNUInstallDirs)

option(YMGE_BUILD_TESTS "Build and register tests" ON)
option(YMGE_WARNINGS_AS_ERRORS "Treat warnings as errors" OFF)
option(YMGE_ENABLE_ALSA "Enable live playback in bymplay through ALSA" ON)
option(YMGE_ENABLE_SANITIZERS "Build with AddressSanitizer and UBSan" OFF)

if(YMGE_ENABLE_SANITIZERS)
  if(NOT CMAKE_CXX_COMPILER_ID MATCHES "GNU|Clang")
    message(FATAL_ERROR "YMGE_ENABLE_SANITIZERS requires GCC or Clang")
  endif()

  add_compile_options(
    -fsanitize=address,undefined
    -fno-omit-frame-pointer
    -fno-sanitize-recover=all)
  add_link_options(-fsanitize=address,undefined)
endif()

function(bym_enable_warnings target)
  if(CMAKE_CXX_COMPILER_ID MATCHES "GNU|Clang")
    target_compile_options(${target} PRIVATE -Wall -Wextra -Wpedantic)
    if(YMGE_WARNINGS_AS_ERRORS)
      target_compile_options(${target} PRIVATE -Werror)
    endif()
  endif()
endfunction()

# ---------------------------------------------------------------------------
# Third-party: ymfm (vendored, pinned)
# ---------------------------------------------------------------------------

add_subdirectory(third_party/ymfm)

# ---------------------------------------------------------------------------
# libbym
# ---------------------------------------------------------------------------

add_library(bym STATIC
  src/chip.cpp
  src/engine.cpp
  src/format.cpp
  src/version.cpp
  src/vm.cpp)

target_include_directories(bym
  PUBLIC
    ${CMAKE_CURRENT_SOURCE_DIR}/include)

target_link_libraries(bym
  PRIVATE
    ymfm)

target_compile_features(bym PUBLIC cxx_std_20)
target_compile_definitions(bym PRIVATE YMGE_VERSION="${PROJECT_VERSION}")
bym_enable_warnings(bym)

# ---------------------------------------------------------------------------
# Tools
# ---------------------------------------------------------------------------

add_executable(bymplay
  tools/bymplay/main.cpp)

target_link_libraries(bymplay
  PRIVATE
    bym
    ymfm)

target_include_directories(bymplay
  PRIVATE
    ${CMAKE_CURRENT_SOURCE_DIR}/tools)

if(YMGE_ENABLE_ALSA)
  find_path(ALSA_INCLUDE_DIR alsa/asoundlib.h)
  find_library(ALSA_LIBRARY asound)

  if(ALSA_INCLUDE_DIR AND ALSA_LIBRARY)
    target_include_directories(bymplay PRIVATE ${ALSA_INCLUDE_DIR})
    target_link_libraries(bymplay PRIVATE ${ALSA_LIBRARY})
    target_compile_definitions(bymplay PRIVATE BYM_HAVE_ALSA=1)
  else()
    message(STATUS "ALSA not found: bymplay will only support --wav/--tone")
  endif()
endif()

bym_enable_warnings(bymplay)

add_executable(bymbench
  tools/bymbench/main.cpp)

target_link_libraries(bymbench
  PRIVATE
    bym)

target_include_directories(bymbench
  PRIVATE
    ${CMAKE_CURRENT_SOURCE_DIR}/tools)

bym_enable_warnings(bymbench)

# ---------------------------------------------------------------------------
# Install (SDK layout: bin/, lib/, include/bym/)
# ---------------------------------------------------------------------------

install(TARGETS bym
  ARCHIVE DESTINATION ${CMAKE_INSTALL_LIBDIR})

# libbym is static and links ymfm privately, so consumers must link both
# archives. Ship libymfm.a next to libbym.a and document the link line.
install(TARGETS ymfm
  ARCHIVE DESTINATION ${CMAKE_INSTALL_LIBDIR})

install(DIRECTORY include/
  DESTINATION ${CMAKE_INSTALL_INCLUDEDIR})

install(TARGETS bymplay bymbench
  RUNTIME DESTINATION ${CMAKE_INSTALL_BINDIR})

# ---------------------------------------------------------------------------
# Tests
# ---------------------------------------------------------------------------

if(YMGE_BUILD_TESTS)
  enable_testing()

  add_executable(bym_loader_test
    tests/cpp/loader_test.cpp)

  target_link_libraries(bym_loader_test
    PRIVATE
      bym)

  target_compile_definitions(bym_loader_test
    PRIVATE
      YMGE_SOURCE_DIR="${CMAKE_CURRENT_SOURCE_DIR}")

  bym_enable_warnings(bym_loader_test)

  add_test(NAME bym_loader
    COMMAND bym_loader_test)

  add_executable(bym_vm_test
    tests/cpp/vm_test.cpp)

  target_link_libraries(bym_vm_test
    PRIVATE
      bym)

  target_include_directories(bym_vm_test
    PRIVATE
      ${CMAKE_CURRENT_SOURCE_DIR}/src)

  target_compile_definitions(bym_vm_test
    PRIVATE
      YMGE_SOURCE_DIR="${CMAKE_CURRENT_SOURCE_DIR}")

  bym_enable_warnings(bym_vm_test)

  add_test(NAME bym_vm
    COMMAND bym_vm_test)

  add_executable(bym_audio_test
    tests/cpp/audio_test.cpp)

  target_link_libraries(bym_audio_test
    PRIVATE
      bym)

  target_compile_definitions(bym_audio_test
    PRIVATE
      YMGE_SOURCE_DIR="${CMAKE_CURRENT_SOURCE_DIR}")

  bym_enable_warnings(bym_audio_test)

  add_test(NAME bym_audio
    COMMAND bym_audio_test)

  add_executable(bym_golden_test
    tests/cpp/golden_audio_test.cpp)

  target_link_libraries(bym_golden_test
    PRIVATE
      bym)

  target_compile_definitions(bym_golden_test
    PRIVATE
      YMGE_SOURCE_DIR="${CMAKE_CURRENT_SOURCE_DIR}")

  bym_enable_warnings(bym_golden_test)

  add_test(NAME bym_golden
    COMMAND bym_golden_test)

  add_executable(bym_alloc_test
    tests/cpp/alloc_test.cpp)

  target_link_libraries(bym_alloc_test
    PRIVATE
      bym)

  target_compile_definitions(bym_alloc_test
    PRIVATE
      YMGE_SOURCE_DIR="${CMAKE_CURRENT_SOURCE_DIR}")

  bym_enable_warnings(bym_alloc_test)

  # The test deliberately replaces global operator new/delete with malloc and
  # free to count allocations, which trips this diagnostic at high -O levels.
  if(CMAKE_CXX_COMPILER_ID MATCHES "GNU|Clang")
    target_compile_options(bym_alloc_test
      PRIVATE
        -Wno-mismatched-new-delete)
  endif()

  add_test(NAME bym_alloc
    COMMAND bym_alloc_test)

  add_executable(bym_fuzz_test
    tests/cpp/fuzz_test.cpp)

  target_link_libraries(bym_fuzz_test
    PRIVATE
      bym)

  target_compile_definitions(bym_fuzz_test
    PRIVATE
      YMGE_SOURCE_DIR="${CMAKE_CURRENT_SOURCE_DIR}")

  bym_enable_warnings(bym_fuzz_test)

  add_test(NAME bym_fuzz
    COMMAND bym_fuzz_test)

  add_test(NAME smoke_tone
    COMMAND bymplay --tone
            -o ${CMAKE_CURRENT_BINARY_DIR}/smoke_tone.wav
            --seconds 1)

  add_test(NAME smoke_tone_wav
    COMMAND ${CMAKE_COMMAND}
            -DWAV=${CMAKE_CURRENT_BINARY_DIR}/smoke_tone.wav
            -P ${CMAKE_CURRENT_SOURCE_DIR}/tests/check_wav.cmake)

  set_tests_properties(smoke_tone_wav PROPERTIES DEPENDS smoke_tone)

  add_test(NAME smoke_bym_wav
    COMMAND bymplay --wav ${CMAKE_CURRENT_BINARY_DIR}/smoke_bym.wav
            ${CMAKE_CURRENT_SOURCE_DIR}/compiler/internal/ymas/testdata/hello.bym)

  add_test(NAME smoke_bym_wav_check
    COMMAND ${CMAKE_COMMAND}
            -DWAV=${CMAKE_CURRENT_BINARY_DIR}/smoke_bym.wav
            -P ${CMAKE_CURRENT_SOURCE_DIR}/tests/check_wav.cmake)

  set_tests_properties(smoke_bym_wav_check PROPERTIES DEPENDS smoke_bym_wav)
endif()
