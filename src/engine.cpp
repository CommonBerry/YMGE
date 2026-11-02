#include "bym/engine.hpp"

#include "bym/format.hpp"
#include "chip.hpp"
#include "vm.hpp"

#include <memory>

namespace bym
{
  struct Engine::Impl
  {
    FileView file {};
    detail::Chip chip;
    detail::Player player;

    Impl (const FileView &view, std::uint32_t sample_rate)
      : file (view), chip (sample_rate), player (file, sample_rate)
    {
      player.start (chip);
    }
  };

  std::unique_ptr<Engine>
  Engine::create (const std::uint8_t *bym_data, std::size_t bym_size,
                  std::uint32_t sample_rate)
  {
    if (sample_rate == 0)
      return nullptr;

    FileView file;
    const LoadResult result = load (bym_data, bym_size, file);
    if (!result.ok)
      return nullptr;

    auto impl = std::make_unique<Impl> (file, sample_rate);
    return std::unique_ptr<Engine> (new Engine (std::move (impl)));
  }

  Engine::Engine (std::unique_ptr<Impl> impl) noexcept : impl_ (std::move (impl))
  {
  }

  Engine::~Engine () = default;

  void
  Engine::render (std::int16_t *interleaved_stereo,
                  std::uint32_t frames) noexcept
  {
    if (impl_ == nullptr)
      return;

    impl_->player.render (interleaved_stereo, frames, impl_->chip,
                          impl_->chip);
  }

  void
  Engine::reset () noexcept
  {
    if (impl_ == nullptr)
      return;

    impl_->chip.reset ();
    impl_->player.reset (impl_->chip);
  }

  void
  Engine::set_loop (bool enabled) noexcept
  {
    if (impl_ == nullptr)
      return;

    impl_->player.set_loop (enabled);
  }

  bool
  Engine::finished () const noexcept
  {
    return impl_ == nullptr ? true : impl_->player.finished ();
  }
}
