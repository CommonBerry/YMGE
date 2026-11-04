#include "chip.hpp"

#include <algorithm>
#include <cmath>

namespace bym
{
  namespace detail
  {
    namespace
    {
      constexpr double kPi = 3.141592653589793238462643383279502884;
      constexpr unsigned int kPhaseBits = 6;

      static_assert ((1U << kPhaseBits) == 64,
                     "phase table must match the fractional shift");
    }

    Chip::Chip (std::uint32_t output_rate) noexcept
      : interface_ (),
        chip_ (interface_),
        output_rate_ (output_rate == 0 ? 1 : output_rate)
    {
      const std::uint64_t denominator =
        static_cast<std::uint64_t> (kClockDivider) * output_rate_;
      const std::uint64_t step =
        (static_cast<std::uint64_t> (kClock) << 32) / denominator;

      step_int_ = step >> 32;
      step_frac_ = static_cast<std::uint32_t> (step & 0xFFFFFFFFULL);

      /* 5 Hz high-pass, Q30. Kept low so musical bass is untouched. */
      constexpr double kDcCutoff = 5.0;
      const double pole =
        std::exp (-2.0 * kPi * kDcCutoff /
                  static_cast<double> (output_rate_));
      dc_pole_ = static_cast<std::int64_t> (pole * 1073741824.0);
      if (dc_pole_ >= 1073741824LL)
        dc_pole_ = 1073741823LL;

      /* The resampler generates a whole block of native samples before
       * filtering it, so the block span must stay inside the ring. Each
       * output advances at most step_int_ + 1 input samples. */
      const std::uint64_t available =
        static_cast<std::uint64_t> (kRingSize) -
        2ULL * static_cast<std::uint64_t> (kHalf) - 2;
      max_block_ = static_cast<std::uint32_t> (
        1 + available / (step_int_ + 1));
      if (max_block_ > kScratchFrames)
        max_block_ = static_cast<std::uint32_t> (kScratchFrames);

      build_coefficients ();
      reset ();
    }

    void
    Chip::reset () noexcept
    {
      chip_.reset ();

      /* ym2612::reset() only clears the registers, channels and operators; the
       * envelope counter and LFO clocks keep running. Restore the cold image so
       * a restart reproduces the first playback bit for bit. The very first
       * reset creates that image; later ones only read it. */
      if (cold_state_ready_)
        {
          ymfm::ymfm_saved_state state (cold_state_, false);
          chip_.save_restore (state);
        }
      else
        {
          cold_state_.clear ();
          ymfm::ymfm_saved_state state (cold_state_, true);
          chip_.save_restore (state);
          cold_state_ready_ = true;
        }

      ring_left_.fill (0);
      ring_right_.fill (0);
      input_index_ = kHalf;
      phase_ = 0;
      next_input_ = 0;
      dc_in_left_ = 0;
      dc_out_left_ = 0;
      dc_in_right_ = 0;
      dc_out_right_ = 0;
      dc_primed_ = false;

      /* Generate the samples before the first output so the FIR window never
       * reads outside the ring. Nothing has been keyed on yet. */
      generate_native (kHalf);
    }

    void
    Chip::write (std::uint16_t reg, std::uint8_t value) noexcept
    {
      if (reg < 0x100)
        {
          chip_.write (0, static_cast<std::uint8_t> (reg));
          chip_.write (1, value);
        }
      else
        {
          chip_.write (2, static_cast<std::uint8_t> (reg & 0xFF));
          chip_.write (3, value);
        }

      /* A key-off followed by a key-on on the same sample would not be seen by
       * ymfm: it latches the key state and only clocks it during generate().
       * Advance one native sample after each key-off so a legato note really
       * releases before it is keyed on again. This only changes the envelope
       * edge; the output timeline is driven by the resampler, not by this
       * extra input sample. */
      if (reg == 0x28 && (value & 0xF0) == 0 &&
          next_input_ - input_index_ < kRingSize - kHalf - 2)
        generate_native (1);
    }

    void
    Chip::generate (std::int16_t *interleaved_stereo,
                    std::uint32_t frames) noexcept
    {
      if (interleaved_stereo == nullptr || frames == 0)
        return;

      std::uint32_t done = 0;
      while (done < frames)
        {
          const std::uint32_t chunk =
            std::min<std::uint32_t> (frames - done, max_block_);

          /* Position of the last output frame in this block. Generate only
           * the native samples needed to filter it. */
          const std::uint64_t span = static_cast<std::uint64_t> (chunk - 1);
          std::uint64_t last_index =
            input_index_ + span * step_int_;
          const std::uint64_t last_fraction =
            static_cast<std::uint64_t> (phase_) + span * step_frac_;
          last_index += last_fraction >> 32;

          const std::uint64_t need =
            last_index + static_cast<std::uint64_t> (kHalf) + 1;
          if (next_input_ < need)
            generate_native (need - next_input_);

          for (std::uint32_t frame = 0; frame < chunk; ++frame)
            {
              render_frame (interleaved_stereo[0], interleaved_stereo[1]);
              interleaved_stereo += 2;
              advance ();
            }

          done += chunk;
        }
    }

    void
    Chip::build_coefficients () noexcept
    {
      const double native_rate =
        static_cast<double> (kClock) / static_cast<double> (kClockDivider);

      /* Keep the passband below both 20 kHz and 45% of the output rate; the
       * latter leaves room for the Blackman transition before Nyquist. `c` is
       * the cutoff as a fraction of the native Nyquist, so `x = c * t` is the
       * usual normalized sinc argument in native-sample units. */
      const double cutoff_hz =
        std::min (20000.0, 0.45 * static_cast<double> (output_rate_));
      const double cutoff =
        std::min (1.0, 2.0 * cutoff_hz / native_rate);

      for (std::size_t phase_index = 0; phase_index < kPhases; ++phase_index)
        {
          const double fraction =
            static_cast<double> (phase_index) / static_cast<double> (kPhases);
          std::array<double, kTaps> values {};
          double sum = 0.0;

          for (std::size_t tap = 0; tap < kTaps; ++tap)
            {
              const double t = static_cast<double> (tap) -
                               static_cast<double> (kHalf) - fraction;
              double value = 0.0;

              if (t >= -static_cast<double> (kHalf) &&
                  t <= static_cast<double> (kHalf))
                {
                  const double x = cutoff * t;
                  const double sinc =
                    std::abs (x) < 1e-12
                    ? 1.0
                    : std::sin (kPi * x) / (kPi * x);
                  /* Blackman window over [-kHalf, kHalf]. */
                  const double window =
                    0.42 +
                    0.5 * std::cos (kPi * t / static_cast<double> (kHalf)) +
                    0.08 * std::cos (2.0 * kPi * t /
                                     static_cast<double> (kHalf));
                  value = cutoff * sinc * window;
                }

              values[tap] = value;
              sum += value;
            }

          /* Force unity DC gain so the resampler never changes the level. */
          const double scale =
            std::abs (sum) < 1e-12
            ? 0.0
            : (1.0 / sum) * static_cast<double> (1U << kCoeffShift);
          const std::size_t base = phase_index * kTaps;

          for (std::size_t tap = 0; tap < kTaps; ++tap)
            coefficients_[base + tap] =
              static_cast<std::int16_t> (std::lround (values[tap] * scale));

          if (std::abs (sum) < 1e-12)
            coefficients_[base + kHalf] =
              static_cast<std::int16_t> (1U << kCoeffShift);
        }
    }

    void
    Chip::generate_native (std::uint64_t frames) noexcept
    {
      while (frames > 0)
        {
          const std::uint32_t batch =
            static_cast<std::uint32_t> (
              std::min<std::uint64_t> (frames, kScratchFrames));

          chip_.generate (scratch_.data (), batch);

          for (std::uint32_t i = 0; i < batch; ++i)
            {
              const std::size_t index =
                static_cast<std::size_t> (next_input_ & kRingMask);
              ring_left_[index] = scratch_[i].data[0];
              ring_right_[index] = scratch_[i].data[1];
              ++next_input_;
            }

          frames -= batch;
        }
    }

    void
    Chip::render_frame (std::int16_t &left, std::int16_t &right) noexcept
    {
      const std::size_t phase_index =
        static_cast<std::size_t> (phase_ >> (32U - kPhaseBits));
      const std::int16_t *coefficients = &coefficients_[phase_index * kTaps];
      const std::uint64_t first =
        input_index_ - static_cast<std::uint64_t> (kHalf);

      std::int64_t sum_left = 0;
      std::int64_t sum_right = 0;

      for (std::size_t tap = 0; tap < kTaps; ++tap)
        {
          const std::size_t index =
            static_cast<std::size_t> ((first + tap) & kRingMask);
          const std::int64_t coefficient = coefficients[tap];
          sum_left += coefficient * ring_left_[index];
          sum_right += coefficient * ring_right_[index];
        }

      constexpr std::int64_t rounding = 1LL << (kCoeffShift - 1);
      std::int64_t scaled_left =
        (sum_left * kOutputGain + rounding) >> kCoeffShift;
      std::int64_t scaled_right =
        (sum_right * kOutputGain + rounding) >> kCoeffShift;

      if (!dc_primed_)
        {
          /* Start as if the current bias had always been present, avoiding a
           * startup thump from the high-pass. */
          dc_in_left_ = scaled_left;
          dc_in_right_ = scaled_right;
          dc_out_left_ = 0;
          dc_out_right_ = 0;
          dc_primed_ = true;
          scaled_left = 0;
          scaled_right = 0;
        }
      else
        {
          const std::int64_t out_left =
            scaled_left - dc_in_left_ +
            (((dc_pole_ * dc_out_left_) + (1LL << 29)) >> 30);
          const std::int64_t out_right =
            scaled_right - dc_in_right_ +
            (((dc_pole_ * dc_out_right_) + (1LL << 29)) >> 30);

          dc_in_left_ = scaled_left;
          dc_out_left_ = out_left;
          dc_in_right_ = scaled_right;
          dc_out_right_ = out_right;
          scaled_left = out_left;
          scaled_right = out_right;
        }

      if (scaled_left > 32767)
        scaled_left = 32767;
      else if (scaled_left < -32768)
        scaled_left = -32768;

      if (scaled_right > 32767)
        scaled_right = 32767;
      else if (scaled_right < -32768)
        scaled_right = -32768;

      left = static_cast<std::int16_t> (scaled_left);
      right = static_cast<std::int16_t> (scaled_right);
    }

    void
    Chip::advance () noexcept
    {
      const std::uint64_t fraction =
        static_cast<std::uint64_t> (phase_) + step_frac_;

      input_index_ += step_int_ + (fraction >> 32);
      phase_ = static_cast<std::uint32_t> (fraction & 0xFFFFFFFFULL);
    }
  }
}
