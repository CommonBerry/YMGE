if(NOT DEFINED WAV)
  message(FATAL_ERROR "WAV is not defined")
endif()

if(NOT EXISTS "${WAV}")
  message(FATAL_ERROR "WAV was not generated: ${WAV}")
endif()

file(SIZE "${WAV}" wav_size)
if(wav_size LESS 1000)
  message(FATAL_ERROR "WAV is too small: ${wav_size} bytes")
endif()

file(READ "${WAV}" header LIMIT 12 HEX)
string(TOLOWER "${header}" header)
string(SUBSTRING "${header}" 0 8 riff)
string(SUBSTRING "${header}" 16 8 wave)

if(NOT riff STREQUAL "52494646")
  message(FATAL_ERROR "missing RIFF signature")
endif()

if(NOT wave STREQUAL "57415645")
  message(FATAL_ERROR "missing WAVE signature")
endif()

message(STATUS "WAV OK: ${wav_size} bytes")
