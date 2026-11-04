#ifndef BYM_CHIP_HPP
#define BYM_CHIP_HPP

#include <array>
#include <cstddef>
#include <cstdint>
#include <vector>

#include "vm.hpp"
#include "ymfm.h"
#include "ymfm_opn.h"

namespace bym
{
  namespace detail
  {
    /* YM2612 bridge: forwards logical register writes (0x000..0x1FF) to the
     * emulated chip and renders its native output to the requested rate.
     *
     * The chip runs at the original 7 670 453 Hz clock, i.e. one sample every
     * 144 clocks. The internal resampler is a fixed-point polyphase FIR with
     * all state stored in this object: `generate` never allocates, locks or
     * performs I/O. */
    class Chip final : public RegisterSink, public AudioSource
    {
    public:
      explicit Chip (std::uint32_t output_rate) noexcept;

      /* Reset the YM2612 and restart the resampler (playback restart). */
      void reset () noexcept;

      /* Logical register write: 0x000..0x0FF is port A, 0x100..0x1FF port B. */
      void write (std::uint16_t reg, std::uint8_t value) noexcept override;

      /* Writes exactly `frames` interleaved stereo int16 frames. */
      void generate (std::int16_t *interleaved_stereo,
                     std::uint32_t frames) noexcept override;

      std::uint32_t output_rate () const noexcept { return output_rate_; }

    private:
      static constexpr std::uint32_t kClock = 7670453;
      static constexpr std::uint32_t kClockDivider = 144;

      /* 97 taps give a ~3 kHz transition around the anti-alias cutoff. */
      static constexpr std::size_t kTaps = 97;
      static constexpr std::size_t kHalf = 48;
      static constexpr std::size_t kPhases = 64;
      static constexpr std::size_t kCoeffShift = 14;
      static constexpr std::size_t kRingSize = 256;
      static constexpr std::size_t kRingMask = kRingSize - 1;
      static constexpr std::size_t kScratchFrames = 256;
      static constexpr std::int32_t kOutputGain = 1;

      class Interface final : public ymfm::ymfm_interface
      {
      };

      Interface interface_ {};
      ymfm::ym2612 chip_;
      std::uint32_t output_rate_ = 0;

      /* Snapshot of the chip state taken right after a cold reset. ymfm's
       * reset() does not clear the envelope counter or the LFO clocks, so a
       * plain reset() would make the second playback differ from the first.
       * Restoring this image keeps every restart sample-exact. The buffer is
       * filled once, during construction; restoring only reads it. */
      std::vector<std::uint8_t> cold_state_ {};
      bool cold_state_ready_ = false;

      std::array<std::int16_t, kPhases * kTaps> coefficients_ {};
      std::array<std::int32_t, kRingSize> ring_left_ {};
      std::array<std::int32_t, kRingSize> ring_right_ {};
      std::array<ymfm::ym2612::output_data, kScratchFrames> scratch_ {};

      /* Position of the next output sample, split into integer and 32-bit
       * fractional input-sample units. `next_input_` counts the native samples
       * already generated and lives in the same absolute timeline. */
      std::uint64_t input_index_ = 0;
      std::uint32_t phase_ = 0;
      std::uint64_t step_int_ = 0;
      std::uint32_t step_frac_ = 0;
      std::uint64_t next_input_ = 0;

      /* One-pole DC blocker (~5 Hz) removes ymfm's DAC-discontinuity bias. */
      std::int64_t dc_pole_ = 0;
      std::int64_t dc_in_left_ = 0;
      std::int64_t dc_out_left_ = 0;
      std::int64_t dc_in_right_ = 0;
      std::int64_t dc_out_right_ = 0;
      bool dc_primed_ = false;

      /* Largest output block whose native span still fits the ring. */
      std::uint32_t max_block_ = 1;

      void build_coefficients () noexcept;
      void generate_native (std::uint64_t frames) noexcept;
      void render_frame (std::int16_t &left, std::int16_t &right) noexcept;
      void advance () noexcept;
    };
  }
}

#endif /* BYM_CHIP_HPP */
