#include <algorithm>
#include <array>
#include <cstdint>
#include <cstdio>
#include <cstring>
#include <fstream>
#include <iterator>
#include <string>
#include <vector>

#include "bym/engine.hpp"
#include "bym/format.hpp"
#include "vm.hpp"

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

  struct Entry
  {
    std::uint16_t reg;
    std::uint8_t value;
    std::uint64_t sample;
  };

  class RecordingSink final : public bym::detail::RegisterSink
  {
  public:
    const bym::detail::Player *player = nullptr;
    std::vector<Entry> entries;

    void
    write (std::uint16_t reg, std::uint8_t value) noexcept override
    {
      entries.push_back (Entry { reg, value,
                                 player != nullptr
                                 ? player->samples_rendered () : 0 });
    }
  };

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
  pack_preset (std::uint8_t algo, std::uint8_t fb,
               const std::array<std::uint8_t, 4> &tl)
  {
    std::vector<std::uint8_t> preset (bym::kPresetSize, 0);
    for (std::size_t op = 0; op < 4; ++op)
      {
        preset[op] = 0x01;              /* dt 0, mul 1 */
        preset[4 + op] = tl[op];
        preset[8 + op] = 31;            /* ar */
        preset[12 + op] = 0;            /* d1r */
        preset[16 + op] = 0;            /* d2r */
        preset[20 + op] = 0x0f;         /* sl 0, rr 15 */
        preset[24 + op] = 0;            /* ssg */
      }
    preset[28] = static_cast<std::uint8_t> ((fb << 3) | (algo & 0x07));
    preset[29] = 0xc0;                  /* pan 3 */
    return preset;
  }

  std::vector<std::uint8_t>
  make_file (const std::vector<std::uint8_t> &code,
             const std::vector<std::vector<std::uint8_t>> &presets,
             std::uint16_t bpm = 120, std::uint8_t ticks_per_beat = 4,
             bool loop = false, std::uint32_t loop_relative = 0,
             std::uint8_t channels = 1)
  {
    const std::uint32_t preset_count =
      static_cast<std::uint32_t> (presets.size ());
    const std::uint32_t code_offset =
      static_cast<std::uint32_t> (bym::kHeaderSize +
                                  bym::kPresetSize * preset_count);
    std::vector<std::uint8_t> data (code_offset + code.size (), 0);

    std::memcpy (data.data (), bym::kMagic, sizeof bym::kMagic);
    data[4] = bym::kVersion;
    data[5] = loop ? bym::kFlagLoop : 0;
    data[6] = channels;
    data[7] = ticks_per_beat;
    write_u16 (data, 8, bpm);
    data[10] = static_cast<std::uint8_t> (preset_count);
    data[11] = 0;

    if (loop)
      write_u32 (data, 12, code_offset + loop_relative);

    write_u32 (data, 16, code_offset);
    write_u32 (data, 20, code_offset);
    write_u32 (data, 24, static_cast<std::uint32_t> (code.size ()));
    write_u32 (data, 28, static_cast<std::uint32_t> (bym::kHeaderSize));
    write_u32 (data, 32, static_cast<std::uint32_t> (data.size ()));

    for (std::size_t i = 0; i < presets.size (); ++i)
      std::memcpy (data.data () + bym::kHeaderSize + i * bym::kPresetSize,
                   presets[i].data (), bym::kPresetSize);

    std::memcpy (data.data () + code_offset, code.data (), code.size ());
    return data;
  }

  bool
  load_view (const std::vector<std::uint8_t> &bytes, bym::FileView &view)
  {
    const bym::LoadResult result =
      bym::load (bytes.data (), bytes.size (), view);
    if (!result.ok)
      {
        std::fprintf (stderr, "load failed: %s\n", result.error);
        return false;
      }
    return true;
  }

  void
  render_chunked (bym::detail::Player &player, RecordingSink &sink,
                  std::uint64_t frames,
                  const std::vector<std::uint32_t> &chunks = {})
  {
    bym::detail::SilentAudio audio;
    std::vector<std::int16_t> buffer (2 * 8192);
    std::size_t chunk_index = 0;

    while (frames > 0)
      {
        std::uint32_t chunk;
        if (chunks.empty ())
          chunk = 4096;
        else
          chunk = chunks[chunk_index++ % chunks.size ()];

        if (chunk > frames)
          chunk = static_cast<std::uint32_t> (frames);
        if (chunk > 8192)
          chunk = 8192;

        player.render (buffer.data (), chunk, sink, audio);
        frames -= chunk;
      }
  }

  void
  expect_entry (const std::vector<Entry> &entries, std::size_t index,
                std::uint16_t reg, std::uint8_t value, std::uint64_t sample)
  {
    if (index >= entries.size ())
      {
        std::fprintf (stderr, "FAIL: entry %zu is missing\n", index);
        ++failures;
        return;
      }

    const Entry &entry = entries[index];
    if (entry.reg != reg || entry.value != value || entry.sample != sample)
      {
        std::fprintf (stderr,
                      "FAIL: entry %zu = (0x%03X, 0x%02X, %llu), "
                      "expected (0x%03X, 0x%02X, %llu)\n",
                      index, entry.reg, entry.value,
                      static_cast<unsigned long long> (entry.sample),
                      reg, value, static_cast<unsigned long long> (sample));
        ++failures;
      }
  }

  std::size_t
  count_at (const std::vector<Entry> &entries, std::uint64_t sample)
  {
    std::size_t count = 0;
    for (const Entry &entry : entries)
      if (entry.sample == sample)
        ++count;

    return count;
  }

  void
  test_hello_trace ()
  {
    const std::vector<std::uint8_t> bytes =
      read_file (std::string (YMGE_SOURCE_DIR) +
                 "/compiler/internal/ymas/testdata/hello.bym");
    CHECK (!bytes.empty ());

    bym::FileView view;
    if (!load_view (bytes, view))
      return;

    bym::detail::Player player (view, 48000);
    RecordingSink sink;
    sink.player = &player;
    player.start (sink);

    CHECK (sink.entries.size () == 33);
    expect_entry (sink.entries, 0, 0x30, 0x01, 0);
    expect_entry (sink.entries, 1, 0x40, 0x7f, 0);
    expect_entry (sink.entries, 21, 0x3c, 0x01, 0);
    expect_entry (sink.entries, 22, 0x4c, 0x00, 0);
    expect_entry (sink.entries, 28, 0xb0, 0x00, 0);
    expect_entry (sink.entries, 29, 0xb4, 0xc0, 0);
    expect_entry (sink.entries, 30, 0xa4, 0x24, 0);
    expect_entry (sink.entries, 31, 0xa0, 0x3a, 0);
    expect_entry (sink.entries, 32, 0x28, 0xf0, 0);

    render_chunked (player, sink, 72001, { 72001 });

    CHECK (sink.entries.size () == 43);
    expect_entry (sink.entries, 33, 0x28, 0x00, 24000);
    expect_entry (sink.entries, 34, 0xa4, 0x24, 48000);
    expect_entry (sink.entries, 35, 0xa0, 0x3a, 48000);
    expect_entry (sink.entries, 36, 0x28, 0xf0, 48000);
    expect_entry (sink.entries, 37, 0x28, 0x00, 72000);
    expect_entry (sink.entries, 38, 0x28, 0x01, 72000);
    expect_entry (sink.entries, 39, 0x28, 0x02, 72000);
    expect_entry (sink.entries, 40, 0x28, 0x04, 72000);
    expect_entry (sink.entries, 41, 0x28, 0x05, 72000);
    expect_entry (sink.entries, 42, 0x28, 0x06, 72000);

    CHECK (player.finished ());
    CHECK (player.samples_rendered () == 72001);
  }

  void
  test_raw_loop_trace ()
  {
    const std::vector<std::uint8_t> bytes =
      read_file (std::string (YMGE_SOURCE_DIR) +
                 "/compiler/internal/ymas/testdata/raw.bym");
    CHECK (!bytes.empty ());

    bym::FileView view;
    if (!load_view (bytes, view))
      return;

    bym::detail::Player player (view, 96000);
    RecordingSink sink;
    sink.player = &player;
    player.start (sink);

    CHECK (sink.entries.size () == 34);
    expect_entry (sink.entries, 0, 0x30, 0x01, 0);
    expect_entry (sink.entries, 30, 0xa4, 0x15, 0);
    expect_entry (sink.entries, 31, 0xa0, 0x07, 0);
    expect_entry (sink.entries, 32, 0x28, 0xf0, 0);
    expect_entry (sink.entries, 33, 0x022, 0x08, 0);

    render_chunked (player, sink, 800001, { 800001 });

    CHECK (count_at (sink.entries, 256000) == 1);
    CHECK (count_at (sink.entries, 512000) == 33);
    CHECK (count_at (sink.entries, 576000) == 1);
    CHECK (count_at (sink.entries, 640000) == 33);
    CHECK (count_at (sink.entries, 672000) == 1);
    CHECK (count_at (sink.entries, 704000) == 3);
    CHECK (count_at (sink.entries, 736000) == 1);
    CHECK (count_at (sink.entries, 768000) == 39);
    CHECK (count_at (sink.entries, 800000) == 1);

    /* The loop jump happens at sample 768000: six key-offs, then the loop
     * point re-applies the preset and keys on G4 again at the same sample. */
    std::size_t start = 0;
    for (std::size_t i = 0; i < sink.entries.size (); ++i)
      if (sink.entries[i].sample == 768000)
        {
          start = i;
          break;
        }

    expect_entry (sink.entries, start + 0, 0x28, 0x00, 768000);
    expect_entry (sink.entries, start + 1, 0x28, 0x01, 768000);
    expect_entry (sink.entries, start + 2, 0x28, 0x02, 768000);
    expect_entry (sink.entries, start + 3, 0x28, 0x04, 768000);
    expect_entry (sink.entries, start + 4, 0x28, 0x05, 768000);
    expect_entry (sink.entries, start + 5, 0x28, 0x06, 768000);
    expect_entry (sink.entries, start + 34, 0xb2, 0x00, 768000);
    expect_entry (sink.entries, start + 35, 0xb6, 0xc0, 768000);
    expect_entry (sink.entries, start + 36, 0xa6, 0x1f, 768000);
    expect_entry (sink.entries, start + 37, 0xa2, 0x89, 768000);
    expect_entry (sink.entries, start + 38, 0x28, 0xf2, 768000);

    const Entry &rest = sink.entries.back ();
    CHECK (rest.reg == 0x28);
    CHECK (rest.value == 0x02);
    CHECK (rest.sample == 800000);
  }

  void
  test_fractional_clock ()
  {
    const std::vector<std::uint8_t> code = {
      0x01, 0x81, 0x81, 0x81, 0xff
    };
    const std::vector<std::uint8_t> bytes =
      make_file (code, {}, 60, 3, true, 0, 1);

    bym::FileView view;
    if (!load_view (bytes, view))
      return;

    bym::detail::Player player (view, 1000);
    RecordingSink sink;
    sink.player = &player;
    player.start (sink);

    render_chunked (player, sink, 100001, { 100001 });

    std::vector<std::uint64_t> key_offs;
    for (const Entry &entry : sink.entries)
      if (entry.reg == 0x28 && entry.value == 0x00 && entry.sample != 0)
        key_offs.push_back (entry.sample);

    CHECK (key_offs.size () == 100);
    for (std::size_t i = 0; i < key_offs.size (); ++i)
      {
        const std::uint64_t expected = 1000 * (i + 1);
        if (key_offs[i] != expected)
          {
            std::fprintf (stderr, "FAIL: key-off %zu at %llu, expected %llu\n",
                          i, static_cast<unsigned long long> (key_offs[i]),
                          static_cast<unsigned long long> (expected));
            ++failures;
            break;
          }
      }

    /* Same playback with irregular chunk sizes must produce the same trace. */
    bym::detail::Player chunked (view, 1000);
    RecordingSink chunked_sink;
    chunked_sink.player = &chunked;
    chunked.start (chunked_sink);
    render_chunked (chunked, chunked_sink, 100001, { 7, 13, 1, 4096, 101 });

    CHECK (chunked_sink.entries.size () == sink.entries.size ());
    for (std::size_t i = 0;
         i < std::min (chunked_sink.entries.size (), sink.entries.size ());
         ++i)
      {
        const Entry &a = chunked_sink.entries[i];
        const Entry &b = sink.entries[i];
        if (a.reg != b.reg || a.value != b.value || a.sample != b.sample)
          {
            std::fprintf (stderr,
                          "FAIL: chunked trace differs at %zu: "
                          "(0x%03X, 0x%02X, %llu) vs (0x%03X, 0x%02X, %llu)\n",
                          i, a.reg, a.value,
                          static_cast<unsigned long long> (a.sample),
                          b.reg, b.value,
                          static_cast<unsigned long long> (b.sample));
            ++failures;
            break;
          }
      }
  }

  void
  test_volume_and_channel_bank ()
  {
    const std::array<std::uint8_t, 4> tl = { { 11, 22, 33, 44 } };
    const std::vector<std::vector<std::uint8_t>> presets = {
      pack_preset (4, 0, tl)
    };

    /* Algorithm 4: operators 2 and 4 are carriers. */
    const std::vector<std::uint8_t> code = {
      0x01, 0x07, 0x00, 0x08, 100, 0x07, 0x00, 0xff
    };
    const std::vector<std::uint8_t> bytes = make_file (code, presets);

    bym::FileView view;
    if (!load_view (bytes, view))
      return;

    bym::detail::Player player (view, 8000);
    RecordingSink sink;
    sink.player = &player;
    player.start (sink);
    render_chunked (player, sink, 1, { 1 });

    /* First `ins`: raw TLs. */
    expect_entry (sink.entries, 1, 0x40, 11, 0);
    expect_entry (sink.entries, 8, 0x44, 22, 0);

    /* `vol 100` touches only the carriers (ops 2 and 4). */
    expect_entry (sink.entries, 30, 0x44, 122, 0);
    expect_entry (sink.entries, 31, 0x4c, 127, 0);

    /* Second `ins` re-applies the preset with the persisted attenuation. */
    expect_entry (sink.entries, 32, 0x30, 0x01, 0);
    expect_entry (sink.entries, 33, 0x40, 11, 0);
    expect_entry (sink.entries, 40, 0x44, 122, 0);
    expect_entry (sink.entries, 47, 0x48, 33, 0);
    expect_entry (sink.entries, 54, 0x4c, 127, 0);
  }

  void
  test_channel_4_bank ()
  {
    const std::array<std::uint8_t, 4> tl = { { 0, 0, 0, 0 } };
    const std::vector<std::vector<std::uint8_t>> presets = {
      pack_preset (0, 0, tl)
    };

    const std::vector<std::uint8_t> code = {
      0x04, 0x07, 0x00, 0x49, 0xff
    };
    const std::vector<std::uint8_t> bytes = make_file (code, presets, 120, 4,
                                                       false, 0, 4);

    bym::FileView view;
    if (!load_view (bytes, view))
      return;

    bym::detail::Player player (view, 8000);
    RecordingSink sink;
    sink.player = &player;
    player.start (sink);
    render_chunked (player, sink, 1, { 1 });

    expect_entry (sink.entries, 0, 0x130, 0x01, 0);
    expect_entry (sink.entries, 28, 0x1b0, 0x00, 0);
    expect_entry (sink.entries, 29, 0x1b4, 0xc0, 0);
    expect_entry (sink.entries, 30, 0x1a4, 0x24, 0);
    expect_entry (sink.entries, 31, 0x1a0, 0x3a, 0);
    expect_entry (sink.entries, 32, 0x28, 0xf4, 0);
  }

  void
  test_legato_retrigger ()
  {
    const std::array<std::uint8_t, 4> tl = { { 0, 0, 0, 0 } };
    const std::vector<std::vector<std::uint8_t>> presets = {
      pack_preset (0, 0, tl)
    };

    /* Two C4 notes back to back: the second one must key the channel off
     * before keying it on again, otherwise the YM2612 envelope never
     * restarts. */
    const std::vector<std::uint8_t> code = {
      0x01, 0x07, 0x00, 0x40, 0x81, 0x40, 0x81, 0xff
    };
    const std::vector<std::uint8_t> bytes = make_file (code, presets);

    bym::FileView view;
    if (!load_view (bytes, view))
      return;

    bym::detail::Player player (view, 8000);
    RecordingSink sink;
    sink.player = &player;
    player.start (sink);
    render_chunked (player, sink, 2001, { 2001 });

    CHECK (sink.entries.size () == 43);
    expect_entry (sink.entries, 30, 0xa4, 0x1d, 0);
    expect_entry (sink.entries, 31, 0xa0, 0x07, 0);
    expect_entry (sink.entries, 32, 0x28, 0xf0, 0);

    /* C4 again at tick 1 (sample 1000): release, frequency, key-on. */
    expect_entry (sink.entries, 33, 0x28, 0x00, 1000);
    expect_entry (sink.entries, 34, 0xa4, 0x1d, 1000);
    expect_entry (sink.entries, 35, 0xa0, 0x07, 1000);
    expect_entry (sink.entries, 36, 0x28, 0xf0, 1000);

    /* End silences all six channels at tick 2 (sample 2000). */
    expect_entry (sink.entries, 37, 0x28, 0x00, 2000);
    expect_entry (sink.entries, 38, 0x28, 0x01, 2000);
    expect_entry (sink.entries, 39, 0x28, 0x02, 2000);
    expect_entry (sink.entries, 40, 0x28, 0x04, 2000);
    expect_entry (sink.entries, 41, 0x28, 0x05, 2000);
    expect_entry (sink.entries, 42, 0x28, 0x06, 2000);
  }

  void
  test_loop_disable_and_guard ()
  {
    {
      const std::vector<std::uint8_t> bytes =
        read_file (std::string (YMGE_SOURCE_DIR) +
                   "/compiler/internal/ymas/testdata/raw.bym");
      bym::FileView view;
      if (!load_view (bytes, view))
        return;

      bym::detail::Player player (view, 96000);
      RecordingSink sink;
      sink.player = &player;
      player.start (sink);
      player.set_loop (false);
      render_chunked (player, sink, 768001, { 768001 });

      CHECK (player.finished ());
      CHECK (count_at (sink.entries, 768000) == 6);
    }

    {
      /* Degenerate loop with no wait: must not hang. */
      const std::vector<std::uint8_t> code = { 0x01, 0xff };
      const std::vector<std::uint8_t> bytes =
        make_file (code, {}, 120, 4, true, 0, 1);
      bym::FileView view;
      if (!load_view (bytes, view))
        return;

      bym::detail::Player player (view, 8000);
      RecordingSink sink;
      sink.player = &player;
      player.start (sink);
      CHECK (player.finished ());
    }
  }

  void
  test_engine ()
  {
    const std::vector<std::uint8_t> bytes =
      read_file (std::string (YMGE_SOURCE_DIR) +
                 "/compiler/internal/ymas/testdata/hello.bym");
    CHECK (!bytes.empty ());

    CHECK (bym::Engine::create (nullptr, 0, 48000) == nullptr);
    CHECK (bym::Engine::create (bytes.data (), bytes.size (), 0) == nullptr);
    CHECK (bym::Engine::create (bytes.data (), 20, 48000) == nullptr);

    auto engine = bym::Engine::create (bytes.data (), bytes.size (), 48000);
    CHECK (engine != nullptr);
    if (engine == nullptr)
      return;

    CHECK (!engine->finished ());

    std::vector<std::int16_t> buffer (2 * 72001, 1234);
    engine->render (buffer.data (), 72001);
    CHECK (engine->finished ());

    /* F5: the real ymfm backend must produce audio, not silence. */
    std::int32_t peak = 0;
    for (std::int16_t sample : buffer)
      {
        const std::int32_t magnitude = std::abs (static_cast<std::int32_t> (sample));
        if (magnitude > peak)
          peak = magnitude;
      }
    CHECK (peak > 1000);
    CHECK (peak <= 32767);

    engine->set_loop (true);
    CHECK (engine->finished ());
    engine->reset ();
    CHECK (!engine->finished ());
    engine->render (buffer.data (), 1);
    CHECK (!engine->finished ());
  }
}

int
main ()
{
  test_hello_trace ();
  test_raw_loop_trace ();
  test_fractional_clock ();
  test_volume_and_channel_bank ();
  test_channel_4_bank ();
  test_legato_retrigger ();
  test_loop_disable_and_guard ();
  test_engine ();

  if (failures != 0)
    {
      std::fprintf (stderr, "%d check(s) failed\n", failures);
      return 1;
    }

  std::printf ("bym vm: all checks passed\n");
  return 0;
}
