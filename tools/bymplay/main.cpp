#include <algorithm>
#include <array>
#include <chrono>
#include <cmath>
#include <cstdint>
#include <cstdio>
#include <cstdlib>
#include <fstream>
#include <string>

#include "bym/version.hpp"
#include "ymfm.h"
#include "ymfm_opn.h"

namespace
{
  constexpr uint32_t kChipClock = 7670453;
  constexpr uint32_t kChunkSamples = 1024;
  constexpr int32_t kOutputGain = 5;
  constexpr uint8_t kNoteBlock = 4;
  /* fnum = f * 144 * 2^20 / (clock * 2^(block - 1)); A4 = 440 Hz -> 1082. */
  constexpr uint16_t kNoteFnum = 1082;
  constexpr double kReleaseFraction = 0.85;

  class SilentInterface : public ymfm::ymfm_interface
  {
  };

  struct Options
  {
    std::string output = "tone.wav";
    double seconds = 1.0;
    bool tone = false;
    bool help = false;
    bool version = false;
  };

  void
  print_usage (const char *program)
  {
    std::printf ("Usage: %s --tone [options]\n", program);
    std::printf ("\n");
    std::printf ("Options:\n");
    std::printf ("  -o, --output FILE   output WAV file (default: tone.wav)\n");
    std::printf ("      --seconds N     duration in seconds (default: 1)\n");
    std::printf ("  -h, --help          show this help\n");
    std::printf ("      --version       show version\n");
  }

  bool
  parse_options (int argc, char **argv, Options &options)
  {
    for (int i = 1; i < argc; ++i)
      {
        const std::string arg = argv[i];

        if (arg == "--tone")
          options.tone = true;
        else if (arg == "--seconds")
          {
            if (i + 1 >= argc)
              {
                std::fprintf (stderr, "--seconds requires a value\n");
                return false;
              }

            char *end = nullptr;
            const double value = std::strtod (argv[++i], &end);
            if (end == argv[i] || *end != '\0' || value <= 0.0 || value > 60.0)
              {
                std::fprintf (stderr, "invalid --seconds value\n");
                return false;
              }

            options.seconds = value;
          }
        else if (arg == "-o" || arg == "--output")
          {
            if (i + 1 >= argc)
              {
                std::fprintf (stderr, "%s requires a value\n", arg.c_str ());
                return false;
              }

            options.output = argv[++i];
          }
        else if (arg == "-h" || arg == "--help")
          options.help = true;
        else if (arg == "--version")
          options.version = true;
        else
          {
            std::fprintf (stderr, "unknown option: %s\n", arg.c_str ());
            return false;
          }
      }

    return true;
  }

  void
  write_u16 (std::ofstream &out, uint16_t value)
  {
    const char bytes[2] = {
      static_cast<char> (value & 0xff),
      static_cast<char> ((value >> 8) & 0xff)
    };

    out.write (bytes, 2);
  }

  void
  write_u32 (std::ofstream &out, uint32_t value)
  {
    const char bytes[4] = {
      static_cast<char> (value & 0xff),
      static_cast<char> ((value >> 8) & 0xff),
      static_cast<char> ((value >> 16) & 0xff),
      static_cast<char> ((value >> 24) & 0xff)
    };

    out.write (bytes, 4);
  }

  bool
  write_wav_header (std::ofstream &out, uint32_t sample_rate,
                    uint32_t data_bytes)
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

  void
  write_sample (std::ofstream &out, int16_t sample)
  {
    write_u16 (out, static_cast<uint16_t> (sample));
  }

  int16_t
  scale_sample (int32_t value, int32_t gain)
  {
    int32_t scaled = value * gain;

    if (scaled > 32767)
      scaled = 32767;
    else if (scaled < -32768)
      scaled = -32768;

    return static_cast<int16_t> (scaled);
  }

  void
  write_reg (ymfm::ym2612 &chip, uint8_t reg, uint8_t value)
  {
    chip.write (0, reg);
    chip.write (1, value);
  }

  void
  setup_tone (ymfm::ym2612 &chip)
  {
    chip.reset ();

    write_reg (chip, 0x22, 0x00); /* LFO off */
    write_reg (chip, 0x27, 0x00); /* timers off, channel 3 normal */
    write_reg (chip, 0x2b, 0x00); /* DAC off */
    write_reg (chip, 0x28, 0x00); /* key off all channels */

    for (uint8_t op = 0; op < 4; ++op)
      {
        const uint8_t base = static_cast<uint8_t> (op * 4);

        /* DT=0, MUL=1 for every operator. */
        write_reg (chip, static_cast<uint8_t> (0x30 + base), 0x01);
        /* Only operator 4 is a carrier in algorithm 0. */
        write_reg (chip, static_cast<uint8_t> (0x40 + base),
                   op == 3 ? 0x00 : 0x7f);
        write_reg (chip, static_cast<uint8_t> (0x50 + base), 0x1f);
        write_reg (chip, static_cast<uint8_t> (0x60 + base), 0x00);
        write_reg (chip, static_cast<uint8_t> (0x70 + base), 0x00);
        write_reg (chip, static_cast<uint8_t> (0x80 + base), 0x0f);
        write_reg (chip, static_cast<uint8_t> (0x90 + base), 0x00);
      }

    write_reg (chip, 0xb0, 0x00); /* FB=0, ALG=0 (serial) */
    write_reg (chip, 0xb4, 0xc0); /* pan left + right */
    write_reg (chip, 0xa4,
               static_cast<uint8_t> ((kNoteBlock << 3) | (kNoteFnum >> 8)));
    write_reg (chip, 0xa0, static_cast<uint8_t> (kNoteFnum & 0xff));
    write_reg (chip, 0x28, 0xf0); /* key on channel 1, all operators */
  }

  bool
  render_tone (const Options &options)
  {
    SilentInterface interface;
    ymfm::ym2612 chip (interface);

    const uint32_t sample_rate = chip.sample_rate (kChipClock);
    const uint32_t total_samples =
      static_cast<uint32_t> (sample_rate * options.seconds);

    if (total_samples == 0)
      {
        std::fprintf (stderr, "nothing to render\n");
        return false;
      }

    setup_tone (chip);

    std::ofstream out (options.output, std::ios::binary);
    if (!out)
      {
        std::fprintf (stderr, "cannot open '%s'\n", options.output.c_str ());
        return false;
      }

    const uint32_t data_bytes = total_samples * 2 * 2;
    if (!write_wav_header (out, sample_rate, data_bytes))
      {
        std::fprintf (stderr, "error writing WAV header\n");
        return false;
      }

    std::array<ymfm::ym2612::output_data, kChunkSamples> buffer;
    const uint32_t release_at =
      static_cast<uint32_t> (total_samples * kReleaseFraction);

    std::printf ("bymplay %s\n", bym::version ());
    std::printf ("chip: YM2612 @ %u Hz, output: %u Hz\n",
                 kChipClock, sample_rate);

    const auto start_time = std::chrono::steady_clock::now ();

    uint32_t index = 0;
    bool released = false;
    int32_t peak = 0;

    while (index < total_samples)
      {
        if (!released && index >= release_at)
          {
            write_reg (chip, 0x28, 0x00);
            released = true;
          }

        uint32_t count = std::min (kChunkSamples, total_samples - index);
        if (!released && index + count > release_at)
          count = release_at - index;

        if (count == 0)
          continue;

        chip.generate (buffer.data (), count);

        for (uint32_t i = 0; i < count; ++i)
          {
            const int32_t left = buffer[i].data[0];
            const int32_t right = buffer[i].data[1];

            peak = std::max (peak, std::abs (left));
            peak = std::max (peak, std::abs (right));

            write_sample (out, scale_sample (left, kOutputGain));
            write_sample (out, scale_sample (right, kOutputGain));
          }

        index += count;
      }

    const auto end_time = std::chrono::steady_clock::now ();

    out.flush ();
    if (!out)
      {
        std::fprintf (stderr, "error writing '%s'\n", options.output.c_str ());
        return false;
      }

    const double elapsed_ms =
      std::chrono::duration<double, std::milli> (end_time - start_time).count ();
    const double realtime = elapsed_ms > 0.0
      ? (options.seconds * 1000.0 / elapsed_ms) : 0.0;

    std::printf ("wrote %s\n", options.output.c_str ());
    std::printf ("  samples: %u, peak: %d, bytes: %u\n",
                 total_samples, peak, data_bytes);
    std::printf ("  render: %.2f ms (%.1fx realtime)\n",
                 elapsed_ms, realtime);

    return true;
  }
}

int
main (int argc, char **argv)
{
  Options options;

  if (!parse_options (argc, argv, options))
    {
      print_usage (argv[0]);
      return 1;
    }

  if (options.help)
    {
      print_usage (argv[0]);
      return 0;
    }

  if (options.version)
    {
      std::printf ("bymplay %s\n", bym::version ());
      return 0;
    }

  if (!options.tone)
    {
      std::fprintf (stderr, "no mode selected (try --tone)\n");
      print_usage (argv[0]);
      return 1;
    }

  return render_tone (options) ? 0 : 1;
}
