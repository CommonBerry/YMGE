#include <algorithm>
#include <array>
#include <cerrno>
#include <chrono>
#include <cmath>
#include <csignal>
#include <cstdint>
#include <cstdio>
#include <cstdlib>
#include <cstring>
#include <fstream>
#include <iterator>
#include <string>
#include <vector>

#include "bym/engine.hpp"
#include "bym/format.hpp"
#include "bym/version.hpp"
#include "common/wav.hpp"
#include "ymfm.h"
#include "ymfm_opn.h"

#ifdef BYM_HAVE_ALSA
#include <alsa/asoundlib.h>
#endif

namespace
{
  volatile std::sig_atomic_t g_interrupted = 0;

  extern "C" void
  handle_signal (int)
  {
    g_interrupted = 1;
  }

  constexpr std::uint32_t kChipClock = 7670453;
  constexpr std::uint32_t kDefaultRate = 48000;
  constexpr std::uint32_t kChunkSamples = 1024;
  constexpr std::uint32_t kBlockFrames = 1024;
  constexpr std::int32_t kOutputGain = 5;
  constexpr std::uint8_t kNoteBlock = 4;
  /* fnum = f * 144 * 2^20 / (clock * 2^(block - 1)); A4 = 440 Hz -> 1082. */
  constexpr std::uint16_t kNoteFnum = 1082;
  constexpr double kReleaseFraction = 0.85;

  class SilentInterface : public ymfm::ymfm_interface
  {
  };

  struct Options
  {
    std::string input;
    std::string output;
    std::uint32_t rate = kDefaultRate;
    double seconds = 0.0;
    double tail = 1.0;
    std::uint32_t repeat = 1;
    bool seconds_set = false;
    bool tone = false;
    bool loop = false;
    bool no_loop = false;
    bool help = false;
    bool version = false;
  };

  void
  print_usage (const char *program)
  {
    std::printf ("Usage: %s [options] FILE.bym\n", program);
    std::printf ("       %s --tone [options]\n", program);
    std::printf ("\n");
    std::printf ("Without --wav the .bym file is played through the default "
                 "ALSA device.\n");
    std::printf ("\n");
    std::printf ("Options:\n");
    std::printf ("  -o, --output FILE   write a stereo 16-bit WAV instead of "
                 "playing\n");
    std::printf ("      --wav FILE      alias for --output\n");
    std::printf ("      --rate N        output sample rate (default: 48000)\n");
    std::printf ("      --seconds N     audio per pass; default: whole song\n");
    std::printf ("      --tail N        release tail after the end (default: "
                 "1.0 s)\n");
    std::printf ("      --repeat N      full passes in --wav mode (default: 1)\n");
    std::printf ("      --loop          force looping playback\n");
    std::printf ("      --no-loop       ignore the file loop flag\n");
    std::printf ("      --tone          raw ymfm smoke test (A4 tone)\n");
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
  parse_seconds (const char *text, double &value, double max)
  {
    char *end = nullptr;
    const double parsed = std::strtod (text, &end);
    if (end == text || *end != '\0' || parsed <= 0.0 || parsed > max)
      return false;

    value = parsed;
    return true;
  }

  bool
  parse_options (int argc, char **argv, Options &options)
  {
    for (int i = 1; i < argc; ++i)
      {
        const std::string arg = argv[i];

        if (arg == "--tone")
          options.tone = true;
        else if (arg == "--rate")
          {
            if (i + 1 >= argc || !parse_u32 (argv[++i], options.rate) ||
                options.rate < 8000 || options.rate > 192000)
              {
                std::fprintf (stderr, "invalid --rate value\n");
                return false;
              }
          }
        else if (arg == "--seconds")
          {
            if (i + 1 >= argc || !parse_seconds (argv[++i], options.seconds,
                                                 3600.0))
              {
                std::fprintf (stderr, "invalid --seconds value\n");
                return false;
              }
            options.seconds_set = true;
          }
        else if (arg == "--tail")
          {
            if (i + 1 >= argc || !parse_seconds (argv[++i], options.tail, 60.0))
              {
                std::fprintf (stderr, "invalid --tail value\n");
                return false;
              }
          }
        else if (arg == "--repeat")
          {
            if (i + 1 >= argc || !parse_u32 (argv[++i], options.repeat) ||
                options.repeat > 1000)
              {
                std::fprintf (stderr, "invalid --repeat value\n");
                return false;
              }
          }
        else if (arg == "--loop")
          options.loop = true;
        else if (arg == "--no-loop")
          options.no_loop = true;
        else if (arg == "-o" || arg == "--output" || arg == "--wav")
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

    if (options.loop && options.no_loop)
      {
        std::fprintf (stderr, "--loop and --no-loop are mutually exclusive\n");
        return false;
      }

    return true;
  }

  bool
  play_alsa (bym::Engine &engine, const Options &options, bool looping)
  {
#ifdef BYM_HAVE_ALSA
    snd_pcm_t *pcm = nullptr;
    int err = snd_pcm_open (&pcm, "default", SND_PCM_STREAM_PLAYBACK, 0);
    if (err < 0)
      {
        std::fprintf (stderr, "ALSA: cannot open default device: %s\n",
                      snd_strerror (err));
        return false;
      }

    snd_pcm_hw_params_t *params = nullptr;
    snd_pcm_hw_params_alloca (&params);
    snd_pcm_hw_params_any (pcm, params);
    snd_pcm_hw_params_set_access (pcm, params,
                                  SND_PCM_ACCESS_RW_INTERLEAVED);
    snd_pcm_hw_params_set_format (pcm, params, SND_PCM_FORMAT_S16_LE);
    snd_pcm_hw_params_set_channels (pcm, params, 2);

    unsigned int rate = options.rate;
    snd_pcm_hw_params_set_rate_near (pcm, params, &rate, nullptr);

    err = snd_pcm_hw_params (pcm, params);
    if (err < 0)
      {
        std::fprintf (stderr, "ALSA: cannot configure device: %s\n",
                      snd_strerror (err));
        snd_pcm_close (pcm);
        return false;
      }

    std::printf ("bymplay %s\n", bym::version ());
    std::printf ("output: ALSA default, %u Hz, stereo 16-bit\n", rate);
    std::printf ("playing%s (Ctrl+C to stop)\n", looping ? " in loop" : "");

    std::vector<std::int16_t> buffer (2 * std::size_t (kBlockFrames), 0);
    const std::uint64_t limit = options.seconds_set
      ? static_cast<std::uint64_t> (static_cast<double> (rate) *
                                    options.seconds)
      : 0;
    const std::uint64_t tail_frames = static_cast<std::uint64_t> (
      static_cast<double> (rate) * options.tail);

    std::uint64_t done = 0;
    std::uint64_t tail_left = 0;
    bool tailing = false;
    bool failed = false;

    while (!g_interrupted && !failed)
      {
        std::uint32_t chunk = kBlockFrames;
        if (limit != 0)
          {
            const std::uint64_t left = limit - done;
            if (left == 0)
              break;
            chunk = static_cast<std::uint32_t> (
              std::min<std::uint64_t> (chunk, left));
          }
        else if (tailing)
          {
            if (tail_left == 0)
              break;
            chunk = static_cast<std::uint32_t> (
              std::min<std::uint64_t> (chunk, tail_left));
            tail_left -= chunk;
          }

        engine.render (buffer.data (), chunk);
        done += chunk;

        const std::int16_t *samples = buffer.data ();
        std::uint32_t remaining = chunk;
        while (remaining > 0 && !g_interrupted)
          {
            snd_pcm_sframes_t written =
              snd_pcm_writei (pcm, samples, remaining);
            if (written == -EPIPE)
              {
                snd_pcm_prepare (pcm);
                continue;
              }
            if (written < 0)
              {
                err = snd_pcm_recover (pcm, static_cast<int> (written), 1);
                if (err < 0)
                  {
                    std::fprintf (stderr, "ALSA: write failed: %s\n",
                                  snd_strerror (err));
                    failed = true;
                    break;
                  }
                continue;
              }

            samples += written * 2;
            remaining -= static_cast<std::uint32_t> (written);
          }

        if (limit == 0 && !looping && !tailing && engine.finished ())
          {
            tailing = true;
            tail_left = tail_frames;
          }
      }

    snd_pcm_drop (pcm);
    snd_pcm_close (pcm);
    if (g_interrupted)
      std::printf ("\nstopped\n");
    return !failed;
#else
    (void) engine;
    (void) options;
    (void) looping;
    std::fprintf (stderr,
                  "bymplay was built without ALSA; use --wav FILE instead\n");
    return false;
#endif
  }

  bool
  render_wav (bym::Engine &engine, const Options &options, bool looping,
              const std::string &path)
  {
    std::ofstream out (path, std::ios::binary);
    if (!out)
      {
        std::fprintf (stderr, "cannot open '%s'\n", path.c_str ());
        return false;
      }

    if (!bym_tools::write_wav_header (out, options.rate, 0))
      {
        std::fprintf (stderr, "error writing WAV header\n");
        return false;
      }

    std::vector<std::int16_t> buffer (2 * std::size_t (kBlockFrames), 0);
    const std::uint64_t limit = options.seconds_set
      ? static_cast<std::uint64_t> (static_cast<double> (options.rate) *
                                    options.seconds)
      : 0;
    const std::uint64_t tail_frames = static_cast<std::uint64_t> (
      static_cast<double> (options.rate) * options.tail);

    std::uint64_t total_frames = 0;
    std::int32_t peak = 0;
    const auto start = std::chrono::steady_clock::now ();

    for (std::uint32_t pass = 0; pass < options.repeat; ++pass)
      {
        engine.reset ();

        if (limit != 0)
          {
            std::uint64_t done = 0;
            while (done < limit)
              {
                const std::uint32_t chunk = static_cast<std::uint32_t> (
                  std::min<std::uint64_t> (kBlockFrames, limit - done));
                engine.render (buffer.data (), chunk);

                for (std::uint32_t i = 0; i < 2 * chunk; ++i)
                  {
                    const std::int32_t magnitude =
                      std::abs (static_cast<std::int32_t> (buffer[i]));
                    if (magnitude > peak)
                      peak = magnitude;
                    bym_tools::write_u16 (out, static_cast<std::uint16_t> (buffer[i]));
                  }

                done += chunk;
                total_frames += chunk;
              }
          }
        else
          {
            /* Render to the natural end of the song, then let the chip
             * release the last notes for `--tail` seconds. */
            while (!g_interrupted)
              {
                engine.render (buffer.data (), kBlockFrames);

                for (std::uint32_t i = 0; i < 2 * kBlockFrames; ++i)
                  {
                    const std::int32_t magnitude =
                      std::abs (static_cast<std::int32_t> (buffer[i]));
                    if (magnitude > peak)
                      peak = magnitude;
                    bym_tools::write_u16 (out, static_cast<std::uint16_t> (buffer[i]));
                  }

                total_frames += kBlockFrames;
                if (engine.finished ())
                  break;
              }

            std::uint64_t tail_left = tail_frames;
            while (tail_left > 0 && !g_interrupted)
              {
                const std::uint32_t chunk = static_cast<std::uint32_t> (
                  std::min<std::uint64_t> (kBlockFrames, tail_left));
                engine.render (buffer.data (), chunk);

                for (std::uint32_t i = 0; i < 2 * chunk; ++i)
                  {
                    const std::int32_t magnitude =
                      std::abs (static_cast<std::int32_t> (buffer[i]));
                    if (magnitude > peak)
                      peak = magnitude;
                    bym_tools::write_u16 (out, static_cast<std::uint16_t> (buffer[i]));
                  }

                tail_left -= chunk;
                total_frames += chunk;
              }
          }

        if (g_interrupted)
          break;
      }

    out.flush ();
    const std::uint64_t data_bytes = total_frames * 4;
    if (data_bytes > 0xFFFFFFFFULL)
      {
        std::fprintf (stderr, "WAV too large (%.1f MiB)\n",
                      static_cast<double> (data_bytes) / (1024.0 * 1024.0));
        return false;
      }
    if (!bym_tools::patch_wav_sizes (out,
                                     static_cast<std::uint32_t> (data_bytes)) ||
        !out)
      {
        std::fprintf (stderr, "error writing '%s'\n", path.c_str ());
        return false;
      }

    const auto end = std::chrono::steady_clock::now ();
    const double elapsed_ms =
      std::chrono::duration<double, std::milli> (end - start).count ();
    const double audio_seconds =
      static_cast<double> (total_frames) / static_cast<double> (options.rate);
    const double realtime = elapsed_ms > 0.0
      ? audio_seconds * 1000.0 / elapsed_ms : 0.0;

    std::printf ("wrote %s\n", path.c_str ());
    std::printf ("  frames: %llu, duration: %.2f s, peak: %d\n",
                 static_cast<unsigned long long> (total_frames),
                 audio_seconds, peak);
    std::printf ("  render: %.2f ms (%.1fx realtime)\n",
                 elapsed_ms, realtime);
    (void) looping;
    return true;
  }

  bool
  run_bym (const Options &options)
  {
    const std::vector<std::uint8_t> bytes =
      bym_tools::read_file (options.input);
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

    const bool file_loops = (view.header.flags & bym::kFlagLoop) != 0;
    bool looping = options.no_loop
      ? false : (options.loop || file_loops);

    if (!options.output.empty ())
      {
        if (options.loop && !options.seconds_set)
          {
            std::fprintf (stderr, "--loop with --wav requires --seconds N\n");
            return false;
          }

        /* A whole-song WAV is one pass from entry to end, even when the
         * file is meant to loop. Use --seconds (and optionally --loop) to
         * render a longer looping excerpt. */
        if (!options.seconds_set)
          looping = false;
      }

    auto engine = bym::Engine::create (bytes.data (), bytes.size (),
                                       options.rate);
    if (engine == nullptr)
      {
        std::fprintf (stderr, "Engine::create failed\n");
        return false;
      }

    engine->set_loop (looping);

    std::printf ("bymplay %s\n", bym::version ());
    std::printf ("file: %s (%zu bytes, %u channel(s), %u preset(s))\n",
                 options.input.c_str (), bytes.size (),
                 static_cast<unsigned> (view.header.channel_count),
                 static_cast<unsigned> (view.header.preset_count));

    if (options.output.empty ())
      return play_alsa (*engine, options, looping);

    return render_wav (*engine, options, looping, options.output);
  }

  void
  write_reg (ymfm::ym2612 &chip, std::uint8_t reg, std::uint8_t value)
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

    for (std::uint8_t op = 0; op < 4; ++op)
      {
        const std::uint8_t base = static_cast<std::uint8_t> (op * 4);

        /* DT=0, MUL=1 for every operator. */
        write_reg (chip, static_cast<std::uint8_t> (0x30 + base), 0x01);
        /* Only operator 4 is a carrier in algorithm 0. */
        write_reg (chip, static_cast<std::uint8_t> (0x40 + base),
                   op == 3 ? 0x00 : 0x7f);
        write_reg (chip, static_cast<std::uint8_t> (0x50 + base), 0x1f);
        write_reg (chip, static_cast<std::uint8_t> (0x60 + base), 0x00);
        write_reg (chip, static_cast<std::uint8_t> (0x70 + base), 0x00);
        write_reg (chip, static_cast<std::uint8_t> (0x80 + base), 0x0f);
        write_reg (chip, static_cast<std::uint8_t> (0x90 + base), 0x00);
      }

    write_reg (chip, 0xb0, 0x00); /* FB=0, ALG=0 (serial) */
    write_reg (chip, 0xb4, 0xc0); /* pan left + right */
    write_reg (chip, 0xa4,
               static_cast<std::uint8_t> ((kNoteBlock << 3) |
                                          (kNoteFnum >> 8)));
    write_reg (chip, 0xa0, static_cast<std::uint8_t> (kNoteFnum & 0xff));
    write_reg (chip, 0x28, 0xf0); /* key on channel 1, all operators */
  }

  std::int16_t
  scale_sample (std::int32_t value, std::int32_t gain)
  {
    std::int32_t scaled = value * gain;

    if (scaled > 32767)
      scaled = 32767;
    else if (scaled < -32768)
      scaled = -32768;

    return static_cast<std::int16_t> (scaled);
  }

  bool
  render_tone (const Options &options)
  {
    SilentInterface interface;
    ymfm::ym2612 chip (interface);

    const std::uint32_t sample_rate = chip.sample_rate (kChipClock);
    const double seconds = options.seconds_set ? options.seconds : 1.0;
    const std::uint32_t total_samples =
      static_cast<std::uint32_t> (sample_rate * seconds);
    const std::string output = options.output.empty ()
      ? "tone.wav" : options.output;

    if (total_samples == 0)
      {
        std::fprintf (stderr, "nothing to render\n");
        return false;
      }

    setup_tone (chip);

    std::ofstream out (output, std::ios::binary);
    if (!out)
      {
        std::fprintf (stderr, "cannot open '%s'\n", output.c_str ());
        return false;
      }

    const std::uint32_t data_bytes = total_samples * 2 * 2;
    if (!bym_tools::write_wav_header (out, sample_rate, data_bytes))
      {
        std::fprintf (stderr, "error writing WAV header\n");
        return false;
      }

    std::array<ymfm::ym2612::output_data, kChunkSamples> buffer;
    const std::uint32_t release_at =
      static_cast<std::uint32_t> (total_samples * kReleaseFraction);

    std::printf ("bymplay %s\n", bym::version ());
    std::printf ("chip: YM2612 @ %u Hz, output: %u Hz\n",
                 kChipClock, sample_rate);

    const auto start_time = std::chrono::steady_clock::now ();

    std::uint32_t index = 0;
    bool released = false;
    std::int32_t peak = 0;

    while (index < total_samples)
      {
        if (!released && index >= release_at)
          {
            write_reg (chip, 0x28, 0x00);
            released = true;
          }

        std::uint32_t count = std::min (kChunkSamples, total_samples - index);
        if (!released && index + count > release_at)
          count = release_at - index;

        if (count == 0)
          continue;

        chip.generate (buffer.data (), count);

        for (std::uint32_t i = 0; i < count; ++i)
          {
            const std::int32_t left = buffer[i].data[0];
            const std::int32_t right = buffer[i].data[1];

            peak = std::max (peak, std::abs (left));
            peak = std::max (peak, std::abs (right));

            bym_tools::write_u16 (out, static_cast<std::uint16_t> (
                              scale_sample (left, kOutputGain)));
            bym_tools::write_u16 (out, static_cast<std::uint16_t> (
                              scale_sample (right, kOutputGain)));
          }

        index += count;
      }

    const auto end_time = std::chrono::steady_clock::now ();

    out.flush ();
    if (!out)
      {
        std::fprintf (stderr, "error writing '%s'\n", output.c_str ());
        return false;
      }

    const double elapsed_ms =
      std::chrono::duration<double, std::milli> (end_time - start_time).count ();
    const double realtime = elapsed_ms > 0.0
      ? (seconds * 1000.0 / elapsed_ms) : 0.0;

    std::printf ("wrote %s\n", output.c_str ());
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

  std::signal (SIGINT, handle_signal);

  if (options.tone)
    {
      if (!options.input.empty ())
        {
          std::fprintf (stderr, "--tone does not take an input file\n");
          return 1;
        }
      return render_tone (options) ? 0 : 1;
    }

  if (options.input.empty ())
    {
      std::fprintf (stderr, "missing FILE.bym (or use --tone)\n");
      print_usage (argv[0]);
      return 1;
    }

  return run_bym (options) ? 0 : 1;
}
