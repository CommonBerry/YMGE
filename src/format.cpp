#include "bym/format.hpp"
#include "bym/notes.hpp"

#include <cstring>

namespace bym
{
  namespace
  {
    constexpr std::uint16_t
    read_u16 (const std::uint8_t *data) noexcept
    {
      return static_cast<std::uint16_t> (
        static_cast<std::uint16_t> (data[0]) |
        static_cast<std::uint16_t> (data[1]) << 8);
    }

    constexpr std::uint32_t
    read_u32 (const std::uint8_t *data) noexcept
    {
      return static_cast<std::uint32_t> (data[0]) |
        static_cast<std::uint32_t> (data[1]) << 8 |
        static_cast<std::uint32_t> (data[2]) << 16 |
        static_cast<std::uint32_t> (data[3]) << 24;
    }

    LoadResult
    fail (LoadError code, const char *message) noexcept
    {
      return LoadResult { false, message, code };
    }

    LoadResult
    success () noexcept
    {
      return LoadResult { true, nullptr, LoadError::ok };
    }

    /* Walks the whole code stream, rejecting reserved opcodes, truncated
     * operands and out-of-range operands. Also checks that entry/loop point
     * at instruction boundaries and returns the highest channel used. */
    LoadResult
    scan_code (const std::uint8_t *code, std::uint32_t code_size,
               std::uint8_t preset_count, std::uint32_t entry_offset,
               std::uint32_t loop_offset, bool check_loop,
               bool &entry_ok, bool &loop_ok,
               std::uint8_t &max_channel) noexcept
    {
      entry_ok = false;
      loop_ok = !check_loop;
      max_channel = 0;

      std::uint32_t pc = 0;
      while (pc < code_size)
        {
          if (pc == entry_offset)
            entry_ok = true;
          if (check_loop && pc == loop_offset)
            loop_ok = true;

          const std::uint8_t op = code[pc];
          std::uint32_t step = 1;

          if (op >= kOpChannelFirst && op <= kOpChannelLast)
            {
              const std::uint8_t channel =
                static_cast<std::uint8_t> (op - kOpChannelFirst + 1);
              if (channel > max_channel)
                max_channel = channel;
            }
          else if (op == kOpPreset || op == kOpVolume)
            {
              if (pc + 2 > code_size)
                return fail (LoadError::operand, "truncated operand");

              const std::uint8_t arg = code[pc + 1];
              if (op == kOpPreset && arg >= preset_count)
                return fail (LoadError::operand, "preset id out of range");
              if (op == kOpVolume && arg > 0x7f)
                return fail (LoadError::operand, "volume out of range");

              step = 2;
            }
          else if (op == kOpRawWrite)
            {
              if (pc + 4 > code_size)
                return fail (LoadError::operand, "truncated operand");

              if (read_u16 (code + pc + 1) > 0x1ff)
                return fail (LoadError::operand, "register out of range");

              step = 4;
            }
          else if (op == kOpRest || is_note (op) ||
                   (op >= kOpWaitFirst && op <= kOpWaitLast))
            {
              step = 1;
            }
          else if (op == kOpEnd)
            {
              if (pc + 1 != code_size)
                return fail (LoadError::opcode, "end opcode is not final");

              return success ();
            }
          else
            {
              return fail (LoadError::opcode,
                           "unknown or reserved opcode");
            }

          pc += step;
        }

      return fail (LoadError::opcode, "code stream does not end with 0xFF");
    }
  }

  LoadResult
  load (const std::uint8_t *data, std::size_t size, FileView &file) noexcept
  {
    file = FileView {};

    if (data == nullptr)
      return fail (LoadError::null_data, "null data");

    if (size < kHeaderSize)
      return fail (LoadError::size,
                   "file shorter than the 36-byte header");

    if (std::memcmp (data, kMagic, sizeof kMagic) != 0)
      return fail (LoadError::magic, "bad magic");

    if (data[4] != kVersion)
      return fail (LoadError::version, "unsupported version");

    Header header;
    header.flags = data[5];
    header.channel_count = data[6];
    header.ticks_per_beat = data[7];
    header.bpm = read_u16 (data + 8);
    header.preset_count = data[10];
    header.loop_offset = read_u32 (data + 12);
    header.entry_offset = read_u32 (data + 16);
    header.code_offset = read_u32 (data + 20);
    header.code_size = read_u32 (data + 24);
    header.preset_offset = read_u32 (data + 28);
    header.file_size = read_u32 (data + 32);

    if ((header.flags & ~kFlagLoop) != 0)
      return fail (LoadError::flags, "unknown flag bits");

    if (data[11] != 0)
      return fail (LoadError::flags, "reserved header byte must be zero");

    if (header.channel_count < 1 || header.channel_count > 6)
      return fail (LoadError::count, "channel count must be 1..6");

    if (header.ticks_per_beat == 0)
      return fail (LoadError::count, "ticks_per_beat must be 1..255");

    if (header.bpm == 0)
      return fail (LoadError::count, "bpm must be 1..65535");

    if (header.preset_count > kMaxPresets)
      return fail (LoadError::count, "preset count must be 0..64");

    if (header.file_size != size)
      return fail (LoadError::size, "file_size does not match buffer size");

    if (header.file_size > kMaxFileSize)
      return fail (LoadError::size, "file exceeds the 16 MiB limit");

    if (header.preset_offset != kHeaderSize)
      return fail (LoadError::offset,
                   "preset section must start at offset 36");

    const std::uint32_t expected_code_offset =
      static_cast<std::uint32_t> (kHeaderSize +
                                  kPresetSize * header.preset_count);

    if (header.code_offset != expected_code_offset)
      return fail (LoadError::offset,
                   "code offset does not follow the preset table");

    if (header.code_size == 0)
      return fail (LoadError::size, "code stream is empty");

    if (header.code_size > kMaxCodeSize)
      return fail (LoadError::size, "code stream exceeds the 4 MiB limit");

    if (header.code_offset > size)
      return fail (LoadError::offset, "code offset is outside the file");

    if (header.code_size != size - header.code_offset)
      return fail (LoadError::size,
                   "code_size does not match the end of the file");

    const std::uint32_t code_end =
      header.code_offset + header.code_size;

    if (header.entry_offset < header.code_offset ||
        header.entry_offset >= code_end)
      return fail (LoadError::entry, "entry offset is outside the code stream");

    const bool check_loop = (header.flags & kFlagLoop) != 0;

    if (check_loop)
      {
        if (header.loop_offset < header.code_offset ||
            header.loop_offset >= code_end)
          return fail (LoadError::entry,
                       "loop offset is outside the code stream");
      }
    else if (header.loop_offset != 0)
      return fail (LoadError::offset,
                   "loop offset must be zero when the loop flag is clear");

    const std::uint32_t entry_relative =
      header.entry_offset - header.code_offset;
    const std::uint32_t loop_relative =
      check_loop ? header.loop_offset - header.code_offset : 0;

    bool entry_ok = false;
    bool loop_ok = false;
    std::uint8_t max_channel = 0;

    const LoadResult scan = scan_code (
      data + header.code_offset, header.code_size, header.preset_count,
      entry_relative, loop_relative, check_loop,
      entry_ok, loop_ok, max_channel);

    if (!scan.ok)
      return scan;

    if (!entry_ok)
      return fail (LoadError::entry,
                   "entry offset is not an instruction boundary");

    if (check_loop && !loop_ok)
      return fail (LoadError::entry,
                   "loop offset is not an instruction boundary");

    if (max_channel > header.channel_count)
      return fail (LoadError::count,
                   "code uses more channels than declared");

    file.data = data;
    file.size = size;
    file.header = header;
    file.presets = data + header.preset_offset;
    file.code = data + header.code_offset;
    return success ();
  }
}
