#include <cstdio>
#include <cstring>
#include <fstream>
#include <iterator>
#include <string>
#include <vector>

#include "bym/format.hpp"
#include "bym/notes.hpp"

namespace
{
  int failures = 0;

#define CHECK(condition)                                                      \
  do                                                                          \
    {                                                                         \
      if (!(condition))                                                       \
        {                                                                     \
          std::fprintf (stderr, "FAIL %s:%d: %s\n", __FILE__, __LINE__,       \
                        #condition);                                          \
          ++failures;                                                         \
        }                                                                     \
    }                                                                         \
  while (0)

#define CHECK_ERROR(bytes, expected)                                          \
  do                                                                          \
    {                                                                         \
      bym::FileView view;                                                     \
      const bym::LoadResult result = bym::load (                              \
        (bytes).data (), (bytes).size (), view);                              \
      if (result.ok || result.code != (expected))                             \
        {                                                                     \
          std::fprintf (stderr, "FAIL %s:%d: expected %d, got ok=%d code=%d\n",\
                        __FILE__, __LINE__, static_cast<int> (expected),      \
                        static_cast<int> (result.ok),                         \
                        static_cast<int> (result.code));                      \
          ++failures;                                                         \
        }                                                                     \
    }                                                                         \
  while (0)

  void
  write_u16 (std::vector<std::uint8_t> &data, std::size_t offset,
             std::uint16_t value)
  {
    data[offset] = static_cast<std::uint8_t> (value & 0xff);
    data[offset + 1] = static_cast<std::uint8_t> ((value >> 8) & 0xff);
  }

  void
  write_u32 (std::vector<std::uint8_t> &data, std::size_t offset,
             std::uint32_t value)
  {
    data[offset] = static_cast<std::uint8_t> (value & 0xff);
    data[offset + 1] = static_cast<std::uint8_t> ((value >> 8) & 0xff);
    data[offset + 2] = static_cast<std::uint8_t> ((value >> 16) & 0xff);
    data[offset + 3] = static_cast<std::uint8_t> ((value >> 24) & 0xff);
  }

  std::vector<std::uint8_t>
  read_file (const std::string &path)
  {
    std::ifstream input (path, std::ios::binary);
    if (!input)
      {
        std::fprintf (stderr, "cannot open %s\n", path.c_str ());
        return {};
      }

    return std::vector<std::uint8_t> (
      std::istreambuf_iterator<char> (input),
      std::istreambuf_iterator<char> ());
  }

  std::vector<std::uint8_t>
  make_file (const std::vector<std::uint8_t> &code, bool loop = false,
             std::uint32_t loop_point = 0, std::uint8_t channels = 1)
  {
    constexpr std::uint32_t code_offset = 36;
    std::vector<std::uint8_t> data (code_offset + code.size (), 0);

    std::memcpy (data.data (), bym::kMagic, sizeof bym::kMagic);
    data[4] = bym::kVersion;
    data[5] = loop ? bym::kFlagLoop : 0;
    data[6] = channels;
    data[7] = 4;
    write_u16 (data, 8, 120);
    data[10] = 0;
    data[11] = 0;

    if (loop)
      write_u32 (data, 12, code_offset + loop_point);

    write_u32 (data, 16, code_offset);          /* entry */
    write_u32 (data, 20, code_offset);          /* code_offset */
    write_u32 (data, 24, static_cast<std::uint32_t> (code.size ()));
    write_u32 (data, 28, 36);                   /* preset_offset */
    write_u32 (data, 32, static_cast<std::uint32_t> (data.size ()));

    std::memcpy (data.data () + code_offset, code.data (), code.size ());
    return data;
  }

  void
  test_goldens ()
  {
    const std::string root = YMGE_SOURCE_DIR;
    const auto hello = read_file (
      root + "/compiler/internal/ymas/testdata/hello.bym");
    const auto raw = read_file (
      root + "/compiler/internal/ymas/testdata/raw.bym");

    CHECK (!hello.empty ());
    CHECK (!raw.empty ());

    {
      bym::FileView view;
      const bym::LoadResult result =
        bym::load (hello.data (), hello.size (), view);

      CHECK (result.ok);
      CHECK (view.data == hello.data ());
      CHECK (view.size == hello.size ());
      CHECK (view.header.bpm == 120);
      CHECK (view.header.ticks_per_beat == 4);
      CHECK (view.header.channel_count == 1);
      CHECK (view.header.preset_count == 1);
      CHECK (view.header.code_offset == 68);
      CHECK (view.header.code_size == 10);
      CHECK (view.header.entry_offset == 68);
      CHECK (view.header.loop_offset == 0);
      CHECK ((view.header.flags & bym::kFlagLoop) == 0);
      CHECK (view.presets == hello.data () + 36);
      CHECK (view.code == hello.data () + 68);
      CHECK (view.header.file_size == hello.size ());
    }

    {
      bym::FileView view;
      const bym::LoadResult result =
        bym::load (raw.data (), raw.size (), view);

      CHECK (result.ok);
      CHECK (view.header.bpm == 90);
      CHECK (view.header.ticks_per_beat == 2);
      CHECK (view.header.channel_count == 3);
      CHECK (view.header.preset_count == 2);
      CHECK (view.header.code_offset == 100);
      CHECK (view.header.entry_offset == 100);
      CHECK (view.header.loop_offset == 118);
      CHECK ((view.header.flags & bym::kFlagLoop) != 0);
      CHECK (view.header.code_size == 30);
      CHECK (view.header.file_size == raw.size ());
    }
  }

  /* All multi-byte header fields are little-endian on disk, independent of
   * the host. The bytes below are written by hand so a byte-swapped reader
   * would fail the decoded checks. */
  void
  test_explicit_little_endian ()
  {
    std::vector<std::uint8_t> data (40, 0);
    std::memcpy (data.data (), bym::kMagic, sizeof bym::kMagic);
    data[4] = bym::kVersion;
    data[6] = 1;
    data[7] = 4;
    write_u16 (data, 8, 0x1234);
    write_u32 (data, 16, 36);          /* entry */
    write_u32 (data, 20, 36);          /* code_offset */
    write_u32 (data, 24, 4);           /* code_size */
    write_u32 (data, 28, 36);          /* preset_offset */
    write_u32 (data, 32, 40);          /* file_size */

    data[36] = 0x01;                   /* ch 1 */
    data[37] = 0x81;                   /* wait 1 */
    data[38] = 0x5F;                   /* G6 */
    data[39] = 0xFF;                   /* end */

    CHECK (data[8] == 0x34);
    CHECK (data[9] == 0x12);
    CHECK (data[24] == 0x04);
    CHECK (data[25] == 0x00);
    CHECK (data[32] == 0x28);
    CHECK (data[33] == 0x00);

    bym::FileView view;
    const bym::LoadResult result =
      bym::load (data.data (), data.size (), view);
    CHECK (result.ok);
    CHECK (view.header.bpm == 0x1234);
    CHECK (view.header.ticks_per_beat == 4);
    CHECK (view.header.code_offset == 36);
    CHECK (view.header.code_size == 4);
    CHECK (view.header.entry_offset == 36);
    CHECK (view.header.file_size == 40);
  }

  void
  test_notes ()
  {
    CHECK (bym::is_note (bym::kNoteFirst));
    CHECK (bym::is_note (bym::kNoteLast));
    CHECK (!bym::is_note (0x0f));
    CHECK (!bym::is_note (0x80));

    const bym::NoteInfo *a4 = bym::note_info (0x49);
    CHECK (a4 != nullptr);
    CHECK (a4->block == 4);
    CHECK (a4->fnum == 1082);

    const bym::NoteInfo *c0 = bym::note_info (0x10);
    CHECK (c0 != nullptr);
    CHECK (c0->block == 0);
    CHECK (c0->fnum == 643);

    const bym::NoteInfo *g6 = bym::note_info (0x5f);
    CHECK (g6 != nullptr);
    CHECK (g6->block == 5);
    CHECK (g6->fnum == 1929);

    const bym::NoteInfo *e7 = bym::note_info (0x68);
    CHECK (e7 != nullptr);
    CHECK (e7->block == 6);
    CHECK (e7->fnum == 1622);
  }

  void
  test_header_errors ()
  {
    const std::string path = std::string (YMGE_SOURCE_DIR) +
      "/compiler/internal/ymas/testdata/hello.bym";
    const auto hello = read_file (path);
    CHECK (!hello.empty ());

    {
      bym::FileView view;
      const bym::LoadResult result = bym::load (nullptr, 0, view);
      CHECK (!result.ok);
      CHECK (result.code == bym::LoadError::null_data);
    }

    {
      bym::FileView view;
      const bym::LoadResult result =
        bym::load (hello.data (), 35, view);
      CHECK (!result.ok);
      CHECK (result.code == bym::LoadError::size);
    }

    {
      auto bad = hello;
      bad[0] = 'X';
      CHECK_ERROR (bad, bym::LoadError::magic);
    }

    /* Old (0), future (2) and unknown (255) versions all fail with the same
     * machine-readable code and a human-readable reason. */
    for (std::uint8_t version : { std::uint8_t (0), std::uint8_t (2),
                                  std::uint8_t (255) })
      {
        auto bad = hello;
        bad[4] = version;
        CHECK_ERROR (bad, bym::LoadError::version);

        bym::FileView view;
        const bym::LoadResult result =
          bym::load (bad.data (), bad.size (), view);
        CHECK (result.error != nullptr);
        if (result.error != nullptr)
          CHECK (std::strstr (result.error, "version") != nullptr);
      }

    {
      auto bad = hello;
      bad[5] = 0x02;
      CHECK_ERROR (bad, bym::LoadError::flags);
    }

    {
      auto bad = hello;
      bad[11] = 1;
      CHECK_ERROR (bad, bym::LoadError::flags);
    }

    {
      auto bad = hello;
      bad[6] = 0;
      CHECK_ERROR (bad, bym::LoadError::count);
    }

    {
      auto bad = hello;
      bad[6] = 7;
      CHECK_ERROR (bad, bym::LoadError::count);
    }

    {
      auto bad = hello;
      bad[7] = 0;
      CHECK_ERROR (bad, bym::LoadError::count);
    }

    {
      auto bad = hello;
      write_u16 (bad, 8, 0);
      CHECK_ERROR (bad, bym::LoadError::count);
    }

    {
      auto bad = hello;
      bad[10] = 65;
      CHECK_ERROR (bad, bym::LoadError::count);
    }

    {
      auto bad = hello;
      write_u32 (bad, 32, static_cast<std::uint32_t> (bad.size ()) + 1);
      CHECK_ERROR (bad, bym::LoadError::size);
    }

    {
      auto bad = hello;
      write_u32 (bad, 28, 40);
      CHECK_ERROR (bad, bym::LoadError::offset);
    }

    {
      auto bad = hello;
      write_u32 (bad, 20, 40);
      CHECK_ERROR (bad, bym::LoadError::offset);
    }

    {
      auto bad = hello;
      write_u32 (bad, 24, 0);
      CHECK_ERROR (bad, bym::LoadError::size);
    }

    {
      auto bad = hello;
      write_u32 (bad, 24, 35);
      CHECK_ERROR (bad, bym::LoadError::size);
    }

    {
      auto bad = hello;
      write_u32 (bad, 16, 0);
      CHECK_ERROR (bad, bym::LoadError::entry);
    }

    {
      auto bad = hello;
      write_u32 (bad, 16, 70); /* middle of an instruction */
      CHECK_ERROR (bad, bym::LoadError::entry);
    }

    {
      auto bad = hello;
      bad[5] = bym::kFlagLoop;
      write_u32 (bad, 12, 0);
      CHECK_ERROR (bad, bym::LoadError::entry);
    }

    {
      auto bad = hello;
      write_u32 (bad, 12, 36);
      CHECK_ERROR (bad, bym::LoadError::offset);
    }

    {
      auto bad = hello;
      bad[5] = bym::kFlagLoop;
      write_u32 (bad, 12, 70); /* not an instruction boundary */
      CHECK_ERROR (bad, bym::LoadError::entry);
    }

    {
      const std::string raw_path = std::string (YMGE_SOURCE_DIR) +
        "/compiler/internal/ymas/testdata/raw.bym";
      auto raw = read_file (raw_path);
      CHECK (!raw.empty ());
      raw[6] = 2; /* the stream uses channel 3 */
      CHECK_ERROR (raw, bym::LoadError::count);
    }
  }

  void
  test_code_errors ()
  {
    CHECK_ERROR (make_file ({ 0x07 }), bym::LoadError::operand);
    CHECK_ERROR (make_file ({ 0x08 }), bym::LoadError::operand);
    CHECK_ERROR (make_file ({ 0x0A, 0x00 }), bym::LoadError::operand);

    CHECK_ERROR (make_file ({ 0x07, 0x00, 0xFF }),
                 bym::LoadError::operand);
    CHECK_ERROR (make_file ({ 0x08, 0x80, 0xFF }),
                 bym::LoadError::operand);
    CHECK_ERROR (make_file ({ 0x0A, 0x00, 0x02, 0x00, 0xFF }),
                 bym::LoadError::operand);

    CHECK_ERROR (make_file ({ 0x09, 0xFF }), bym::LoadError::opcode);
    CHECK_ERROR (make_file ({ 0x0B, 0xFF }), bym::LoadError::opcode);
    CHECK_ERROR (make_file ({ 0x80, 0xFF }), bym::LoadError::opcode);

    CHECK_ERROR (make_file ({ 0x01, 0x00 }), bym::LoadError::opcode);
    CHECK_ERROR (make_file ({ 0xFF, 0x00 }), bym::LoadError::opcode);
    CHECK_ERROR (make_file ({ 0x06, 0xFF }), bym::LoadError::count);

    {
      bym::FileView view;
      const auto minimal = make_file ({ 0x01, 0x81, 0x5F, 0xFF });
      const bym::LoadResult result =
        bym::load (minimal.data (), minimal.size (), view);
      CHECK (result.ok);
      CHECK (view.header.code_size == 4);
    }

    {
      bym::FileView view;
      const auto looped = make_file ({ 0x01, 0x84, 0xFF }, true, 0);
      const bym::LoadResult result =
        bym::load (looped.data (), looped.size (), view);
      CHECK (result.ok);
      CHECK (view.header.loop_offset == 36);
    }

    {
      bym::FileView view;
      const auto looped = make_file (
        { 0x0A, 0x22, 0x00, 0x08, 0xFF }, true, 1); /* middle of reg */
      const bym::LoadResult result =
        bym::load (looped.data (), looped.size (), view);
      CHECK (!result.ok);
      CHECK (result.code == bym::LoadError::entry);
    }
  }
}

int
main ()
{
  test_goldens ();
  test_explicit_little_endian ();
  test_notes ();
  test_header_errors ();
  test_code_errors ();

  if (failures != 0)
    {
      std::fprintf (stderr, "%d check(s) failed\n", failures);
      return 1;
    }

  std::printf ("bym loader: all checks passed\n");
  return 0;
}
