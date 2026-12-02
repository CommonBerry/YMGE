/* YMGE Studio WASM bridge: a tiny extern "C" surface over bym::Engine for
 * the AudioWorklet preview. Mirrors the native bymplay render path exactly
 * (same libbym + ymfm sources, same zero-allocation render()).
 *
 * Seek is chip-accurate: reset + fast-forward rendering into a scratch
 * buffer, so YM2612 envelopes are in the exact state they would have at that
 * point. No allocations happen in song_render. */

#include <algorithm>
#include <cstddef>
#include <cstdint>
#include <memory>
#include <vector>

#include <emscripten.h>

#include "bym/engine.hpp"
#include "bym/format.hpp"

namespace
{
  struct Song
  {
    std::vector<std::uint8_t> data; // owns the .bym bytes (Engine requires
                                    // the buffer alive and immutable)
    std::unique_ptr<bym::Engine> engine;
    bym::FileView view;
    std::uint32_t rate = 0;
  };
}

extern "C"
{
  EMSCRIPTEN_KEEPALIVE Song *
  song_create (const std::uint8_t *data, std::size_t size,
               std::uint32_t rate)
  {
    if (data == nullptr || size == 0 || rate == 0)
      return nullptr;

    auto song = std::make_unique<Song> ();
    song->data.assign (data, data + size);
    song->rate = rate;
    song->engine = bym::Engine::create (song->data.data (), size, rate);
    if (song->engine == nullptr)
      return nullptr;
    bym::load (song->data.data (), size, song->view);
    return song.release ();
  }

  EMSCRIPTEN_KEEPALIVE void
  song_destroy (Song *song)
  {
    delete song;
  }

  /* Hot path: writes `frames` interleaved stereo int16 samples into `out`
   * (allocated once by the worklet). */
  EMSCRIPTEN_KEEPALIVE void
  song_render (Song *song, std::int16_t *out, std::uint32_t frames)
  {
    if (song != nullptr && song->engine != nullptr)
      song->engine->render (out, frames);
  }

  EMSCRIPTEN_KEEPALIVE void
  song_reset (Song *song)
  {
    if (song != nullptr)
      song->engine->reset ();
  }

  EMSCRIPTEN_KEEPALIVE void
  song_set_loop (Song *song, bool enabled)
  {
    if (song != nullptr)
      song->engine->set_loop (enabled);
  }

  EMSCRIPTEN_KEEPALIVE bool
  song_finished (Song *song)
  {
    return song == nullptr || song->engine->finished ();
  }

  /* ticks per second = bpm/60 * ticks_per_beat (from the .bym header). */
  EMSCRIPTEN_KEEPALIVE double
  song_tick_rate (Song *song)
  {
    if (song == nullptr)
      return 0.0;
    return static_cast<double> (song->view.header.bpm) / 60.0 *
           song->view.header.ticks_per_beat;
  }

  EMSCRIPTEN_KEEPALIVE bool
  song_loop_flag (Song *song)
  {
    return song != nullptr && (song->view.header.flags & 0x01) != 0;
  }

  /* Chip-accurate seek to `seconds`: resets, then renders/discards up to the
   * target. ~100x realtime, so even a 60 s skip costs well under a second. */
  EMSCRIPTEN_KEEPALIVE void
  song_seek_seconds (Song *song, double seconds)
  {
    if (song == nullptr || seconds < 0.0)
      return;
    song->engine->reset ();

    std::uint64_t frames =
      static_cast<std::uint64_t> (seconds * song->rate);
    std::int16_t scratch[2 * 1024];
    while (frames > 0)
      {
        const std::uint32_t chunk = static_cast<std::uint32_t> (
          std::min<std::uint64_t> (1024, frames));
        song->engine->render (scratch, chunk);
        frames -= chunk;
        if (song->engine->finished ())
          break;
      }
  }
}
