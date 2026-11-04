#include <algorithm>
#include <array>
#include <cmath>
#include <cstdint>
#include <cstdio>
#include <cstring>
#include <fstream>
#include <iterator>
#include <string>
#include <vector>

#include "bym/engine.hpp"
#include "bym/format.hpp"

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

  constexpr double kPi = 3.141592653589793238462643383279502884;
  constexpr std::uint32_t kA4Opcode = 0x49;

  struct Stats
  {
    std::int32_t peak = 0;
    std::size_t clipped = 0;
    double mean = 0.0;
    double rms = 0.0;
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

  /* Preset layout is documented in docs/FORMAT.md: 32 bytes, byte 29 is the
   * raw panning byte written to 0xB4 (bit 7 left, bit 6 right). */
  std::vector<std::uint8_t>
  pack_preset (std::uint8_t pan)
  {
    std::vector<std::uint8_t> preset (bym::kPresetSize, 0);
    for (std::size_t op = 0; op < 4; ++op)
      {
        preset[op] = 0x01;              /* dt 0, mul 1 */
        preset[4 + op] = op == 3 ? 0x00 : 0x7f;  /* carrier TL, others silent */
        preset[8 + op] = 31;            /* ar */
        preset[12 + op] = 0;            /* d1r */
        preset[16 + op] = 0;            /* d2r */
        preset[20 + op] = 0x0f;         /* sl 0, rr 15 */
        preset[24 + op] = 0;            /* ssg */
      }
    preset[28] = 0x00;                  /* algo 0, fb 0 */
    preset[29] = pan;
    return preset;
  }

  std::vector<std::uint8_t>
  make_file (const std::vector<std::uint8_t> &code,
             const std::vector<std::vector<std::uint8_t>> &presets,
             std::uint16_t bpm = 120, std::uint8_t ticks_per_beat = 4)
  {
    const std::uint32_t preset_count =
      static_cast<std::uint32_t> (presets.size ());
    const std::uint32_t code_offset =
      static_cast<std::uint32_t> (bym::kHeaderSize +
                                  bym::kPresetSize * preset_count);
    std::vector<std::uint8_t> data (code_offset + code.size (), 0);

    std::memcpy (data.data (), bym::kMagic, sizeof bym::kMagic);
    data[4] = bym::kVersion;
    data[5] = 0;
    data[6] = 1;
    data[7] = ticks_per_beat;
    write_u16 (data, 8, bpm);
    data[10] = static_cast<std::uint8_t> (preset_count);
    data[11] = 0;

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

  Stats
  stats (const std::vector<std::int16_t> &buffer, std::size_t channel)
  {
    Stats result;
    std::int64_t sum = 0;
    double squares = 0.0;
    std::size_t count = 0;

    for (std::size_t i = channel; i < buffer.size (); i += 2)
      {
        const std::int32_t value = buffer[i];
        const std::int32_t magnitude = std::abs (value);
        if (magnitude > result.peak)
          result.peak = magnitude;
        if (magnitude == 32767)
          ++result.clipped;
        sum += value;
        squares += static_cast<double> (value) * static_cast<double> (value);
        ++count;
      }

    if (count != 0)
      {
        result.mean = static_cast<double> (sum) / static_cast<double> (count);
        result.rms = std::sqrt (squares / static_cast<double> (count));
      }
    return result;
  }

  /* Fundamental estimated from rising zero crossings of the mono sum. The
   * window skips the attack transient and never crosses a note boundary. */
  double
  fundamental (const std::vector<std::int16_t> &buffer, std::uint32_t rate,
               std::uint32_t begin, std::uint32_t end)
  {
    std::vector<std::uint32_t> crossings;
    bool negative = true;

    for (std::uint32_t i = begin; i < end; ++i)
      {
        const std::int32_t value =
          static_cast<std::int32_t> (buffer[2 * i]) + buffer[2 * i + 1];
        const bool now_negative = value < 0;
        if (!now_negative && negative)
          crossings.push_back (i);
        negative = now_negative;
      }

    if (crossings.size () < 2 || crossings.back () == crossings.front ())
      return 0.0;

    return (crossings.size () - 1) * static_cast<double> (rate) /
           static_cast<double> (crossings.back () - crossings.front ());
  }

  constexpr std::uint64_t kFnvOffset = 1469598103934665603ULL;
  constexpr std::uint64_t kFnvPrime = 1099511628211ULL;

  /* FNV-1a over the samples as explicit little-endian 16-bit pairs, so the
   * value does not depend on host endianness. */
  std::uint64_t
  hash_samples (std::uint64_t hash, const std::int16_t *samples,
                std::size_t count)
  {
    for (std::size_t i = 0; i < count; ++i)
      {
        const std::uint16_t value =
          static_cast<std::uint16_t> (samples[i]);
        hash ^= static_cast<std::uint8_t> (value & 0xFF);
        hash *= kFnvPrime;
        hash ^= static_cast<std::uint8_t> ((value >> 8) & 0xFF);
        hash *= kFnvPrime;
      }

    return hash;
  }

  std::uint64_t
  pcm_hash (const std::vector<std::int16_t> &buffer)
  {
    return hash_samples (kFnvOffset, buffer.data (), buffer.size ());
  }

  std::vector<std::int16_t>
  render_file (const std::vector<std::uint8_t> &bytes, std::uint32_t rate,
               std::uint32_t frames)
  {
    auto engine = bym::Engine::create (bytes.data (), bytes.size (), rate);
    if (engine == nullptr)
      {
        std::fprintf (stderr, "Engine::create failed\n");
        return {};
      }

    std::vector<std::int16_t> buffer (2ULL * frames, 0);
    engine->render (buffer.data (), frames);
    return buffer;
  }

  void
  test_pitch_and_level ()
  {
    const std::vector<std::uint8_t> bytes =
      read_file (std::string (YMGE_SOURCE_DIR) +
                 "/compiler/internal/ymas/testdata/hello.bym");
    CHECK (!bytes.empty ());
    if (bytes.empty ())
      return;

    for (std::uint32_t rate : { 44100u, 48000u })
      {
        const std::uint32_t frames = rate * 3 / 2 + 1;
        auto engine = bym::Engine::create (bytes.data (), bytes.size (), rate);
        CHECK (engine != nullptr);
        if (engine == nullptr)
          continue;

        std::vector<std::int16_t> buffer (2ULL * frames, 0);
        engine->render (buffer.data (), frames);
        CHECK (engine->finished ());

        const Stats left = stats (buffer, 0);
        const Stats right = stats (buffer, 1);
        CHECK (left.peak > 1000);
        CHECK (right.peak > 1000);
        CHECK (left.clipped == 0);
        CHECK (right.clipped == 0);

        /* The DC blocker must keep the signal centred. */
        CHECK (std::abs (left.mean) < 200.0);
        CHECK (std::abs (right.mean) < 200.0);

        /* A4 is 440 Hz; the zero-crossing estimate is within a few Hz. */
        const double freq =
          fundamental (buffer, rate, rate / 10, rate * 45 / 100);
        CHECK (std::abs (freq - 440.0) < 5.0);
      }
  }

  /* Sonic regression: the whole chain (VM -> ymfm -> resampler -> DC blocker)
   * must stay bit-identical for a fixed input. A mismatch means an intentional
   * audio change was not reviewed, or the resampler/emulator drifted. The
   * golden is regenerated by running the test and pasting the reported hash.
   *
   * The reference is hello.bym (one A4 note), 1 s at 48 kHz. The renderer is
   * integer-only after construction, so Release and Debug agree. */
  void
  test_pcm_golden ()
  {
    const std::vector<std::uint8_t> bytes =
      read_file (std::string (YMGE_SOURCE_DIR) +
                 "/compiler/internal/ymas/testdata/hello.bym");
    CHECK (!bytes.empty ());
    if (bytes.empty ())
      return;

    constexpr std::uint32_t kRate = 48000;
    constexpr std::uint32_t kFrames = 48000;
    constexpr std::uint64_t kGolden = 0x5A438036533F8C03ULL;

    const std::vector<std::int16_t> buffer =
      render_file (bytes, kRate, kFrames);
    CHECK (!buffer.empty ());
    if (buffer.empty ())
      return;

    const std::uint64_t hash = pcm_hash (buffer);
    if (hash != kGolden)
      std::fprintf (stderr,
                    "FAIL: PCM golden changed: got 0x%016llX, want 0x%016llX\n",
                    static_cast<unsigned long long> (hash),
                    static_cast<unsigned long long> (kGolden));
    CHECK (hash == kGolden);
  }

  void
  test_chunk_continuity ()
  {
    const std::vector<std::uint8_t> bytes =
      read_file (std::string (YMGE_SOURCE_DIR) +
                 "/compiler/internal/ymas/testdata/raw.bym");
    CHECK (!bytes.empty ());
    if (bytes.empty ())
      return;

    constexpr std::uint32_t kRate = 48000;
    constexpr std::uint32_t kFrames = 96000;

    const std::vector<std::int16_t> one_shot =
      render_file (bytes, kRate, kFrames);
    CHECK (!one_shot.empty ());

    auto engine = bym::Engine::create (bytes.data (), bytes.size (), kRate);
    CHECK (engine != nullptr);
    if (engine == nullptr || one_shot.empty ())
      return;

    std::vector<std::int16_t> chunked (2ULL * kFrames, 0);
    const std::uint32_t sizes[] = { 1, 7, 64, 1000, 4096, 13, 255, 4096 };
    std::uint32_t done = 0;
    std::size_t index = 0;
    while (done < kFrames)
      {
        std::uint32_t chunk = sizes[index++ % (sizeof sizes / sizeof sizes[0])];
        if (chunk > kFrames - done)
          chunk = kFrames - done;
        engine->render (chunked.data () + 2ULL * done, chunk);
        done += chunk;
      }

    CHECK (std::memcmp (one_shot.data (), chunked.data (),
                        one_shot.size () * sizeof (std::int16_t)) == 0);
  }

  /* The engine must accept every rate a game is likely to ask for, including
   * the native chip rate, and still finish the same song. */
  void
  test_rate_matrix ()
  {
    const std::vector<std::uint8_t> bytes =
      read_file (std::string (YMGE_SOURCE_DIR) +
                 "/compiler/internal/ymas/testdata/hello.bym");
    CHECK (!bytes.empty ());
    if (bytes.empty ())
      return;

    for (std::uint32_t rate : { 44100u, 48000u, 53267u })
      {
        const std::uint32_t frames = rate * 3 / 2 + 1;
        auto engine = bym::Engine::create (bytes.data (), bytes.size (), rate);
        CHECK (engine != nullptr);
        if (engine == nullptr)
          continue;

        std::vector<std::int16_t> buffer (2ULL * frames, 0);
        engine->render (buffer.data (), frames);
        CHECK (engine->finished ());

        const Stats left = stats (buffer, 0);
        const Stats right = stats (buffer, 1);
        CHECK (left.peak > 1000);
        CHECK (right.peak > 1000);
        CHECK (left.clipped == 0);
        CHECK (right.clipped == 0);
      }

    CHECK (bym::Engine::create (bytes.data (), bytes.size (), 0) == nullptr);
  }

  /* A fixed block of audio must be identical no matter how the caller splits
   * it into buffers. This is the contract for game audio callbacks. */
  void
  test_buffer_matrix ()
  {
    const std::vector<std::uint8_t> bytes =
      read_file (std::string (YMGE_SOURCE_DIR) +
                 "/compiler/internal/ymas/testdata/raw.bym");
    CHECK (!bytes.empty ());
    if (bytes.empty ())
      return;

    constexpr std::uint32_t kRate = 48000;
    constexpr std::uint32_t kFrames = 96000;

    const std::vector<std::int16_t> one_shot =
      render_file (bytes, kRate, kFrames);
    CHECK (!one_shot.empty ());
    if (one_shot.empty ())
      return;

    for (std::uint32_t chunk : { 64u, 128u, 256u, 512u, 1024u, 2048u, 4096u })
      {
        auto engine =
          bym::Engine::create (bytes.data (), bytes.size (), kRate);
        CHECK (engine != nullptr);
        if (engine == nullptr)
          continue;

        std::vector<std::int16_t> chunked (2ULL * kFrames, 0);
        std::uint32_t done = 0;
        while (done < kFrames)
          {
            const std::uint32_t step =
              std::min (chunk, kFrames - done);
            engine->render (chunked.data () + 2ULL * done, step);
            done += step;
          }

        CHECK (std::memcmp (one_shot.data (), chunked.data (),
                            one_shot.size () * sizeof (std::int16_t)) == 0);
      }
  }

  std::uint64_t
  render_looped_hash (const std::vector<std::uint8_t> &bytes,
                      std::uint32_t rate, std::uint32_t frames,
                      std::uint32_t chunk)
  {
    auto engine = bym::Engine::create (bytes.data (), bytes.size (), rate);
    CHECK (engine != nullptr);
    if (engine == nullptr)
      return 0;

    engine->set_loop (true);

    std::vector<std::int16_t> buffer (2ULL * chunk, 0);
    std::uint64_t hash = kFnvOffset;
    std::uint32_t done = 0;
    while (done < frames)
      {
        const std::uint32_t step = std::min (chunk, frames - done);
        engine->render (buffer.data (), step);
        hash = hash_samples (hash, buffer.data (), 2ULL * step);
        done += step;
      }

    CHECK (!engine->finished ());
    return hash;
  }

  /* A looping song must keep playing for minutes without the tick or
   * resampler state drifting with the callback size. */
  void
  test_long_loop_no_drift ()
  {
    const std::vector<std::uint8_t> bytes =
      read_file (std::string (YMGE_SOURCE_DIR) +
                 "/compiler/internal/ymas/testdata/raw.bym");
    CHECK (!bytes.empty ());
    if (bytes.empty ())
      return;

    constexpr std::uint32_t kRate = 48000;
    constexpr std::uint32_t kFrames = 30 * kRate;

    const std::uint64_t small =
      render_looped_hash (bytes, kRate, kFrames, 64);
    const std::uint64_t large =
      render_looped_hash (bytes, kRate, kFrames, 4096);

    CHECK (small != 0);
    CHECK (small == large);
  }

  void
  render_panned (std::uint8_t pan, std::uint32_t rate,
                 std::vector<std::int16_t> &buffer)
  {
    /* ch 1, preset 0, A4, wait 126 ticks, end. */
    const std::vector<std::uint8_t> code = {
      0x01, 0x07, 0x00, static_cast<std::uint8_t> (kA4Opcode), 0xfe, 0xff
    };
    const std::vector<std::uint8_t> bytes =
      make_file (code, { pack_preset (pan) });
    buffer = render_file (bytes, rate, 24000);
  }

  void
  test_panning ()
  {
    std::vector<std::int16_t> left_only;
    std::vector<std::int16_t> right_only;
    render_panned (0x80, 48000, left_only);
    render_panned (0x40, 48000, right_only);
    CHECK (!left_only.empty ());
    CHECK (!right_only.empty ());
    if (left_only.empty () || right_only.empty ())
      return;

    const Stats left_stats = stats (left_only, 0);
    const Stats left_other = stats (left_only, 1);
    const Stats right_stats = stats (right_only, 1);
    const Stats right_other = stats (right_only, 0);

    CHECK (left_stats.rms > 100.0);
    CHECK (right_stats.rms > 100.0);
    CHECK (left_stats.rms > left_other.rms * 10.0);
    CHECK (right_stats.rms > right_other.rms * 10.0);
  }
}

int
main ()
{
  test_pitch_and_level ();
  test_pcm_golden ();
  test_chunk_continuity ();
  test_rate_matrix ();
  test_buffer_matrix ();
  test_long_loop_no_drift ();
  test_panning ();

  if (failures != 0)
    {
      std::fprintf (stderr, "%d check(s) failed\n", failures);
      return 1;
    }

  std::printf ("bym audio: all checks passed\n");
  return 0;
}
