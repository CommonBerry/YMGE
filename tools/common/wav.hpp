#ifndef YMGE_TOOLS_WAV_HPP
#define YMGE_TOOLS_WAV_HPP

#include <cstdint>
#include <fstream>
#include <iterator>
#include <string>
#include <vector>

namespace bym_tools
{
  inline void
  write_u16 (std::ofstream &out, std::uint16_t value)
  {
    const char bytes[2] = {
      static_cast<char> (value & 0xff),
      static_cast<char> ((value >> 8) & 0xff)
    };

    out.write (bytes, 2);
  }

  inline void
  write_u32 (std::ofstream &out, std::uint32_t value)
  {
    const char bytes[4] = {
      static_cast<char> (value & 0xff),
      static_cast<char> ((value >> 8) & 0xff),
      static_cast<char> ((value >> 16) & 0xff),
      static_cast<char> ((value >> 24) & 0xff)
    };

    out.write (bytes, 4);
  }

  /* Writes a stereo 16-bit PCM header. When the final size is not known yet,
   * pass 0 and patch it later with patch_wav_sizes. */
  inline bool
  write_wav_header (std::ofstream &out, std::uint32_t sample_rate,
                    std::uint32_t data_bytes)
  {
    out.write ("RIFF", 4);
    write_u32 (out, 36 + data_bytes);
    out.write ("WAVE", 4);
    out.write ("fmt ", 4);
    write_u32 (out, 16);
    write_u16 (out, 1); /* PCM */
    write_u16 (out, 2); /* stereo */
    write_u32 (out, sample_rate);
    write_u32 (out, sample_rate * 2 * 2);
    write_u16 (out, 4);
    write_u16 (out, 16);
    out.write ("data", 4);
    write_u32 (out, data_bytes);

    return out.good ();
  }

  inline bool
  patch_wav_sizes (std::ofstream &out, std::uint32_t data_bytes)
  {
    out.seekp (4, std::ios::beg);
    write_u32 (out, 36 + data_bytes);
    out.seekp (40, std::ios::beg);
    write_u32 (out, data_bytes);
    out.seekp (0, std::ios::end);

    return out.good ();
  }

  inline std::vector<std::uint8_t>
  read_file (const std::string &path)
  {
    std::ifstream input (path, std::ios::binary);
    if (!input)
      return {};

    return std::vector<std::uint8_t> (
      std::istreambuf_iterator<char> (input),
      std::istreambuf_iterator<char> ());
  }
}

#endif /* YMGE_TOOLS_WAV_HPP */
