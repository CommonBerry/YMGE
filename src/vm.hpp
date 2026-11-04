#ifndef BYM_VM_HPP
#define BYM_VM_HPP

#include <array>
#include <cstdint>

#include "bym/format.hpp"

namespace bym
{
  namespace detail
  {
    /* Destination for logical YM2612 register writes (0x000..0x1FF).
     * Implementations must stay allocation-free and noexcept. */
    class RegisterSink
    {
    public:
      virtual ~RegisterSink () = default;

      virtual void write (std::uint16_t reg,
                          std::uint8_t value) noexcept = 0;
    };

    class NullSink final : public RegisterSink
    {
    public:
      void write (std::uint16_t, std::uint8_t) noexcept override {}
    };

    /* Source of interleaved stereo PCM for the segments between two events.
     * Implementations must stay allocation-free and noexcept. */
    class AudioSource
    {
    public:
      virtual ~AudioSource () = default;

      virtual void generate (std::int16_t *interleaved_stereo,
                             std::uint32_t frames) noexcept = 0;
    };

    class SilentAudio final : public AudioSource
    {
    public:
      void generate (std::int16_t *interleaved_stereo,
                     std::uint32_t frames) noexcept override;
    };

    enum class StepResult : std::uint8_t
    {
      wait,
      finished
    };

    /* Executes zero-time instructions until a wait or end. The clock lives in
     * Player; Vm only manipulates channel state and writes registers. */
    class Vm
    {
    public:
      Vm () noexcept = default;

      void reset (const FileView &file, bool loop) noexcept;
      StepResult step (RegisterSink &sink) noexcept;
      void key_off_all (RegisterSink &sink) noexcept;
      void set_loop (bool loop) noexcept;

      bool finished () const noexcept { return finished_; }
      std::uint32_t wait_ticks () const noexcept { return wait_ticks_; }

    private:
      struct ChannelState
      {
        std::uint8_t preset = 0xff; /* 0xff = no preset applied */
        std::uint8_t volume = 0;
      };

      const FileView *file_ = nullptr;
      const std::uint8_t *code_ = nullptr;
      std::uint32_t code_size_ = 0;
      std::uint32_t loop_pc_ = 0;
      std::uint32_t pc_ = 0;
      std::uint8_t active_channel_ = 0;
      bool loop_enabled_ = false;
      bool finished_ = false;
      bool loop_guard_ = false;
      std::uint32_t wait_ticks_ = 0;
      std::uint8_t keyed_on_ = 0; /* one bit per channel, bit 0 = channel 1 */
      std::array<ChannelState, 6> channels_ {};

      void apply_preset (RegisterSink &sink, std::uint8_t channel,
                         std::uint8_t id) noexcept;
      void apply_volume (RegisterSink &sink, std::uint8_t channel,
                         std::uint8_t attenuation) noexcept;
      void note_on (RegisterSink &sink, std::uint8_t opcode) noexcept;
      void note_off (RegisterSink &sink) noexcept;
    };

    /* Vm plus the exact tick clock. The clock is a rational accumulator in
     * 32.32 spirit: the fractional sample is carried in `tick_remainder_`
     * between ticks, so there is no rounding drift. It owns no audio buffer. */
    class Player
    {
    public:
      Player (const FileView &file, std::uint32_t sample_rate) noexcept;

      /* First start: no key-off writes before the entry point. */
      void start (RegisterSink &sink) noexcept;

      /* Restart from the entry point. The register sink must already be in its
       * cold state (Engine::reset resets the chip first), so the restart is
       * sample-identical to the first playback. */
      void reset (RegisterSink &sink) noexcept;

      /* Renders `frames` stereo frames, executing events at their exact
       * sample positions. After `finished()` the audio source keeps running
       * so a release tail is not cut. */
      void render (std::int16_t *interleaved_stereo, std::uint32_t frames,
                   RegisterSink &sink, AudioSource &audio) noexcept;

      void set_loop (bool enabled) noexcept;
      bool finished () const noexcept { return vm_.finished (); }

      /* Absolute output sample index of the next instruction block. Events
       * are executed when `samples_rendered ()` reaches this value. */
      std::uint64_t samples_rendered () const noexcept
      {
        return samples_rendered_;
      }

    private:
      const FileView *file_ = nullptr;
      Vm vm_ {};
      std::uint64_t tick_numerator_ = 0;
      std::uint64_t tick_denominator_ = 0;
      std::uint64_t tick_sample_ = 0;
      std::uint64_t tick_remainder_ = 0;
      std::uint64_t next_event_sample_ = 0;
      std::uint64_t samples_rendered_ = 0;
      bool started_ = false;
      bool loop_enabled_ = false;

      void execute_block (RegisterSink &sink) noexcept;
      void advance_ticks (std::uint32_t ticks) noexcept;
    };
  }
}

#endif /* BYM_VM_HPP */
