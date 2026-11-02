#ifndef BYM_ENGINE_HPP
#define BYM_ENGINE_HPP

#include <cstddef>
#include <cstdint>
#include <memory>

#include "bym/format.hpp"

namespace bym
{
  /* Real-time playback engine for one validated .bym image.
   *
   * The input buffer must remain alive and immutable for the entire lifetime
   * of the Engine. `create` may allocate; `render`, `reset`, `set_loop` and
   * `finished` must not allocate, lock or perform I/O.
   *
   * The timeline/VM is complete in F4. The audio backend (ymfm + resampler)
   * is wired in F5; until then `render` produces silence while still
   * scheduling every register write at its exact sample. */
  class Engine
  {
  public:
    static std::unique_ptr<Engine> create (const std::uint8_t *bym_data,
                                           std::size_t bym_size,
                                           std::uint32_t sample_rate);

    ~Engine ();

    Engine (const Engine &) = delete;
    Engine &operator= (const Engine &) = delete;

    /* Hot path: writes `frames` interleaved stereo int16 samples. */
    void render (std::int16_t *interleaved_stereo,
                 std::uint32_t frames) noexcept;

    void reset () noexcept;
    void set_loop (bool enabled) noexcept;
    bool finished () const noexcept;

  private:
    struct Impl;

    explicit Engine (std::unique_ptr<Impl> impl) noexcept;

    std::unique_ptr<Impl> impl_;
  };
}

#endif /* BYM_ENGINE_HPP */
