add_library(ymfm STATIC
  src/ymfm_adpcm.cpp
  src/ymfm_misc.cpp
  src/ymfm_opl.cpp
  src/ymfm_opm.cpp
  src/ymfm_opn.cpp
  src/ymfm_opq.cpp
  src/ymfm_opz.cpp
  src/ymfm_pcm.cpp
  src/ymfm_ssg.cpp)

target_include_directories(ymfm
  SYSTEM PUBLIC
    ${CMAKE_CURRENT_SOURCE_DIR}/src)

set_target_properties(ymfm PROPERTIES
  CXX_STANDARD 14
  CXX_STANDARD_REQUIRED ON)

if(CMAKE_CXX_COMPILER_ID MATCHES "GNU|Clang")
  # Third-party code: keep the project build clean without patching upstream.
  target_compile_options(ymfm PRIVATE -w)
endif()

if(MSVC)
  target_compile_definitions(ymfm PRIVATE _CRT_SECURE_NO_WARNINGS)
endif()
