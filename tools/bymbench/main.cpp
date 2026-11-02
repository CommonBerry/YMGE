#include <algorithm>
#include <chrono>
#include <cstdint>
#include <cstdio>
#include <cstdlib>
#include <fstream>
#include <iterator>
#include <string>
#include <vector>

#include "bym/engine.hpp"
#include "bym/format.hpp"
#include "bym/version.hpp"

namespace
{
  constexpr std::uint32_t kDefaultRate = 48000;
  constexpr std::uint32_t kBlockFrames = 1024;

  struct Options
  {
    std::string input;
    std::string wav;
    std::uint32_t rate = kDefaultRate;
    double seconds = 1.0;
    std::uint32_t repeat = 5;
    bool loop = false;
    bool help = false;
    bool version = false;
  };

  void
  print_usage (const char *program)
  {
    std::printf ("Usage: %s [options] FILE.bym\n", program);
    std::printf ("\n");
    std::printf ("Options:\n");
    std::printf ("      --rate N        output sample rate (default: 48000)\n");
    std::printf ("      --seconds N     audio per run in seconds (default: 1)\n");
    std::printf ("      --repeat N      number of timed runs (default: 5)\n");
    std::printf ("      --wav FILE      also render one pass to a stereo WAV\n");
    std::printf ("      --loop          force looping playback\n");
    std::printf ("  -h, --help          show this help\n");
    std::printf ("      --version       show version\n");
  }

  bool
  parse_u32 (const char *text, std::uint32_t &value)
  {
    char *end = nullptr;
    const unsigned long parsed = std::strtoul (text, &end, 10);
    if (end == text || *end != '\0' || parsed == 0 || parsed > 1000000UL)
      return false;

    value = static_cast<std::uint32_t> (parsed);
    return true;
  }

  bool
  parse_options (int argc, char **argv, Options &options)
  {
    for (int i = 1; i < argc; ++i)
      {
        const std::string arg = argv[i];

        if (arg == "--rate")
          {
            if (i + 1 >= argc || !parse_u32 (argv[++i], options.rate))
              {
                std::fprintf (stderr, "invalid --rate value\n");
                return false;
              }
          }
        else if (arg == "--seconds")
          {
            if (i + 1 >= argc)
              {
                std::fprintf (stderr, "--seconds requires a value\n");
                return false;
              }

            char *end = nullptr;
            const double value = std::strtod (argv[++i], &end);
            if (end == argv[i] || *end != '\0' || value <= 0.0 ||
                value > 600.0)
              {
                std::fprintf (stderr, "invalid --seconds value\n");
                return false;
              }

            options.seconds = value;
          }
        else if (arg == "--repeat")
          {
            if (i + 1 >= argc || !parse_u32 (argv[++i], options.repeat))
              {
                std::fprintf (stderr, "invalid --repeat value\n");
                return false;
              }
          }
        else if (arg == "--loop")
          options.loop = true;
        else if (arg == "--wav")
          {
            if (i + 1 >= argc)
              {
                std::fprintf (stderr, "--wav requires a value\n");
                return false;
              }
            options.wav = argv[++i];
          }
        else if (arg == "-h" || arg == "--help")
          options.help = true;
        else if (arg == "--version")
          options.version = true;
        else if (!arg.empty () && arg[0] == '-')
          {
            std::fprintf (stderr, "unknown option: %s\n", arg.c_str ());
            return false;
          }
        else if (options.input.empty ())
          options.input = arg;
        else
          {
            std::fprintf (stderr, "unexpected argument: %s\n", arg.c_str ());
            return false;
          }
      }

    return true;
  }

  std::vector<std::uint8_t>
  read_file (const std::string &path)
  {
    std::ifstream input (path, std::ios::binary);
    if (!input)
      return {};

    return std::vector<std::uint8_t> (
      std::istreambuf_iterator<char> (input),
      std::istreambuf_iterator<char> ());
  }

  void
  write_u16 (std::ofstream &out, std::uint16_t value)
  {
    const char bytes[2] = {
      static_cast<char> (value & 0xff),
      static_cast<char> ((value >> 8) & 0xff)
    };
    out.write (bytes, 2);
  }

  void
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

  bool
  write_wav_header (std::ofstream &out, std::uint32_t rate,
                    std::uint32_t data_bytes)
  {
    out.write ("RIFF", 4);
    write_u32 (out, 36 + data_bytes);
    out.write ("WAVE", 4);
    out.write ("fmt ", 4);
    write_u32 (out, 16);
    write_u16 (out, 1);            /* PCM */
    write_u16 (out, 2);            /* stereo */
    write_u32 (out, rate);
    write_u32 (out, rate * 4);     /* byte rate */
    write_u16 (out, 4);            /* block align */
    write_u16 (out, 16);           /* bits per sample */
    out.write ("data", 4);
    write_u32 (out, data_bytes);
    return out.good ();
  }

  bool
  write_wav (bym::Engine &engine, const std::string &path,
             std::uint32_t rate, std::uint64_t frames)
  {
    const std::uint64_t data_bytes = frames * 4;
    if (data_bytes > 0xFFFFFFFFULL)
      {
        std::fprintf (stderr, "WAV too large (%.1f MiB)\n",
                      static_cast<double> (data_bytes) / (1024.0 * 1024.0));
        return false;
      }

    std::ofstream out (path, std::ios::binary);
    if (!out)
      {
        std::fprintf (stderr, "cannot open '%s'\n", path.c_str ());
        return false;
      }

    if (!write_wav_header (out, rate,
                           static_cast<std::uint32_t> (data_bytes)))
      return false;

    std::vector<std::int16_t> buffer (2 * std::size_t (kBlockFrames), 0);
    engine.reset ();

    std::uint64_t done = 0;
    while (done < frames)
      {
        const std::uint32_t chunk = static_cast<std::uint32_t> (
          std::min<std::uint64_t> (kBlockFrames, frames - done));
        engine.render (buffer.data (), chunk);

        for (std::uint32_t i = 0; i < 2 * chunk; ++i)
          write_u16 (out, static_cast<std::uint16_t> (buffer[i]));

        done += chunk;
      }

    out.flush ();
    return out.good ();
  }

  bool
  run (const Options &options)
  {
    const std::vector<std::uint8_t> bytes = read_file (options.input);
    if (bytes.empty ())
      {
        std::fprintf (stderr, "cannot read '%s'\n", options.input.c_str ());
        return false;
      }

    bym::FileView view;
    const bym::LoadResult loaded =
      bym::load (bytes.data (), bytes.size (), view);
    if (!loaded.ok)
      {
        std::fprintf (stderr, "invalid .bym: %s\n", loaded.error);
        return false;
      }

    auto engine = bym::Engine::create (bytes.data (), bytes.size (),
                                       options.rate);
    if (engine == nullptr)
      {
        std::fprintf (stderr, "Engine::create failed\n");
        return false;
      }

    if (options.loop)
      engine->set_loop (true);

    const std::uint64_t frames_per_run =
      static_cast<std::uint64_t> (
        static_cast<double> (options.rate) * options.seconds);
    if (frames_per_run == 0)
      {
        std::fprintf (stderr, "nothing to render\n");
        return false;
      }

    std::vector<std::int16_t> buffer (2 * std::size_t (kBlockFrames), 0);
    std::int32_t peak = 0;
    double best_ms = 0.0;
    double total_ms = 0.0;

    for (std::uint32_t iteration = 0; iteration < options.repeat; ++iteration)
      {
        engine->reset ();
        peak = 0;

        const auto start = std::chrono::steady_clock::now ();
        std::uint64_t done = 0;
        while (done < frames_per_run)
          {
            const std::uint32_t chunk = static_cast<std::uint32_t> (
              std::min<std::uint64_t> (kBlockFrames, frames_per_run - done));
            engine->render (buffer.data (), chunk);

            for (std::uint32_t i = 0; i < 2 * chunk; ++i)
              {
                const std::int32_t magnitude =
                  std::abs (static_cast<std::int32_t> (buffer[i]));
                if (magnitude > peak)
                  peak = magnitude;
              }

            done += chunk;
          }
        const auto end = std::chrono::steady_clock::now ();

        const double elapsed_ms =
          std::chrono::duration<double, std::milli> (end - start).count ();
        total_ms += elapsed_ms;
        if (iteration == 0 || elapsed_ms < best_ms)
          best_ms = elapsed_ms;
      }

    const double audio_seconds =
      static_cast<double> (frames_per_run) * options.repeat /
      static_cast<double> (options.rate);
    const double total_seconds = total_ms / 1000.0;
    const double best_seconds = best_ms / 1000.0;
    const double best_audio_seconds =
      static_cast<double> (frames_per_run) / static_cast<double> (options.rate);

    std::printf ("bymbench %s\n", bym::version ());
    std::printf ("file: %s (%u bytes, %u channel(s), %u preset(s))\n",
                 options.input.c_str (), static_cast<unsigned> (bytes.size ()),
                 view.header.channel_count, view.header.preset_count);
    std::printf ("output: %u Hz, %u frame(s) per run, %u run(s)\n",
                 options.rate, static_cast<unsigned> (frames_per_run),
                 options.repeat);

    const double best_cpu =
      best_seconds / best_audio_seconds * 100.0;
    const double mean_cpu =
      total_seconds / audio_seconds * 100.0;

    std::printf ("  best: %.3f ms/run, %.1fx realtime, %.2f%% of one core\n",
                 best_ms, best_audio_seconds / best_seconds, best_cpu);
    std::printf ("  mean: %.3f ms/run, %.1fx realtime, %.2f%% of one core\n",
                 total_ms / options.repeat,
                 audio_seconds / total_seconds, mean_cpu);
    std::printf ("  peak sample: %d\n", peak);
    std::printf ("  frames/s: %.0f\n",
                 static_cast<double> (frames_per_run) * options.repeat /
                 total_seconds);

    if (!options.wav.empty ())
      {
        if (!write_wav (*engine, options.wav, options.rate, frames_per_run))
          {
            std::fprintf (stderr, "error writing '%s'\n",
                          options.wav.c_str ());
            return false;
          }
        std::printf ("  wav: %s (%llu frames)\n", options.wav.c_str (),
                     static_cast<unsigned long long> (frames_per_run));
      }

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
      std::printf ("bymbench %s\n", bym::version ());
      return 0;
    }

  if (options.input.empty ())
    {
      std::fprintf (stderr, "missing FILE.bym\n");
      print_usage (argv[0]);
      return 1;
    }

  return run (options) ? 0 : 1;
}
