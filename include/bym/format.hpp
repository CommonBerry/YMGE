#ifndef BYM_FORMAT_HPP
#define BYM_FORMAT_HPP

#include <cstddef>
#include <cstdint>

namespace bym
{
  /* Fixed header size in bytes (docs/FORMAT.md section 5.3). */
  inline constexpr std::size_t kHeaderSize = 36;

  /* Size of one packed FM preset. */
  inline constexpr std::size_t kPresetSize = 32;

  /* Hard limits from docs/FORMAT.md section 8.1. */
  inline constexpr std::uint8_t kMaxPresets = 64;
  inline constexpr std::uint32_t kMaxFileSize = 16U << 20;
  inline constexpr std::uint32_t kMaxCodeSize = 4U << 20;

  inline constexpr std::uint8_t kFlagLoop = 0x01;

  inline constexpr char kMagic[4] = { 'B', 'Y', 'M', '1' };
  inline constexpr std::uint8_t kVersion = 1;

  /* BYM1 opcodes. */
  inline constexpr std::uint8_t kOpRest = 0x00;
  inline constexpr std::uint8_t kOpChannelFirst = 0x01;
  inline constexpr std::uint8_t kOpChannelLast = 0x06;
  inline constexpr std::uint8_t kOpPreset = 0x07;
  inline constexpr std::uint8_t kOpVolume = 0x08;
  inline constexpr std::uint8_t kOpRawWrite = 0x0A;
  inline constexpr std::uint8_t kOpNoteFirst = 0x10;
  inline constexpr std::uint8_t kOpNoteLast = 0x7F;
  inline constexpr std::uint8_t kOpWaitFirst = 0x81;
  inline constexpr std::uint8_t kOpWaitLast = 0xFE;
  inline constexpr std::uint8_t kOpEnd = 0xFF;

  /* Machine-readable loader failures. */
  enum class LoadError : std::uint8_t
  {
    ok = 0,
    null_data,
    magic,
    version,
    size,
    offset,
    count,
    flags,
    opcode,
    operand,
    entry
  };

  struct LoadResult
  {
    bool ok = false;
    const char *error = nullptr;
    LoadError code = LoadError::ok;
  };

  /* Decoded 36-byte header. All offsets are absolute file offsets. */
  struct Header
  {
    std::uint8_t flags = 0;
    std::uint8_t channel_count = 0;
    std::uint8_t ticks_per_beat = 0;
    std::uint16_t bpm = 0;
    std::uint8_t preset_count = 0;
    std::uint32_t loop_offset = 0;
    std::uint32_t entry_offset = 0;
    std::uint32_t code_offset = 0;
    std::uint32_t code_size = 0;
    std::uint32_t preset_offset = 0;
    std::uint32_t file_size = 0;
  };

  /* Non-owning view over a validated .bym image.
   *
   * The caller keeps the original buffer alive and immutable for as long as
   * this view (or an Engine built from it) is in use. */
  struct FileView
  {
    const std::uint8_t *data = nullptr;
    std::size_t size = 0;
    Header header {};
    const std::uint8_t *presets = nullptr;
    const std::uint8_t *code = nullptr;
  };

  /* Validate a .bym image and fill `file` on success. No allocation and no
   * exceptions: safe to call before handing the buffer to an Engine. */
  LoadResult load (const std::uint8_t *data, std::size_t size,
                   FileView &file) noexcept;
}

#endif /* BYM_FORMAT_HPP */
