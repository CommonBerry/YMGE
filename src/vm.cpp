#include "vm.hpp"
#include "bym/notes.hpp"

#include <algorithm>
#include <array>
#include <cstring>

namespace bym
{
  namespace detail
  {
    namespace
    {
      /* Operator register base within a channel, in operator order 1..4. */
      constexpr std::array<std::uint8_t, 4> kOperatorBase = {
        { 0x30, 0x34, 0x38, 0x3C }
      };

      /* Which operators reach the output, indexed by algorithm. Bit 0 is
       * operator 1, bit 3 is operator 4. Used to offset carrier TLs. */
      constexpr std::array<std::uint8_t, 8> kCarrierMask = {
        { 0x08, 0x08, 0x08, 0x08, 0x0A, 0x0E, 0x0E, 0x0F }
      };

      constexpr std::uint16_t
      channel_bank (std::uint8_t channel) noexcept
      {
        return channel >= 4 ? 0x100 : 0x000;
      }

      constexpr std::uint8_t
      channel_slot (std::uint8_t channel) noexcept
      {
        return static_cast<std::uint8_t> ((channel - 1) % 3);
      }

      /* Value written to 0x28: bits 0-1 select 1-3 or 4-6 (bit 2 set). */
      constexpr std::uint8_t
      key_selector (std::uint8_t channel) noexcept
      {
        return channel <= 3
          ? static_cast<std::uint8_t> (channel - 1)
          : static_cast<std::uint8_t> (0x04 | (channel - 4));
      }

      constexpr std::uint8_t
      saturate_tl (std::uint16_t value) noexcept
      {
        return static_cast<std::uint8_t> (value > 127 ? 127 : value);
      }
    }

    void
    SilentAudio::generate (std::int16_t *interleaved_stereo,
                           std::uint32_t frames) noexcept
    {
      std::memset (interleaved_stereo, 0,
                   static_cast<std::size_t> (frames) * 2 *
                   sizeof (std::int16_t));
    }

    void
    Vm::reset (const FileView &file, bool loop) noexcept
    {
      file_ = &file;
      code_ = file.code;
      code_size_ = file.header.code_size;
      pc_ = static_cast<std::uint32_t> (file.header.entry_offset -
                                        file.header.code_offset);
      loop_pc_ = file.header.loop_offset != 0
        ? static_cast<std::uint32_t> (file.header.loop_offset -
                                      file.header.code_offset)
        : pc_;
      active_channel_ = 0;
      loop_enabled_ = loop && file.header.loop_offset != 0;
      finished_ = false;
      loop_guard_ = false;
      wait_ticks_ = 0;
      keyed_on_ = 0;
      channels_ = {};
    }

    void
    Vm::set_loop (bool loop) noexcept
    {
      loop_enabled_ = loop && file_ != nullptr && file_->header.loop_offset != 0;
    }

    void
    Vm::key_off_all (RegisterSink &sink) noexcept
    {
      for (std::uint8_t channel = 1; channel <= 6; ++channel)
        {
          sink.write (0x28, key_selector (channel));
          keyed_on_ &= static_cast<std::uint8_t> (~(1U << (channel - 1)));
        }
    }

    void
    Vm::apply_preset (RegisterSink &sink, std::uint8_t channel,
                      std::uint8_t id) noexcept
    {
      if (file_ == nullptr || id >= file_->header.preset_count)
        return;

      const std::uint8_t *preset =
        file_->presets + static_cast<std::size_t> (id) * kPresetSize;
      const std::uint16_t base =
        static_cast<std::uint16_t> (channel_bank (channel) +
                                    channel_slot (channel));
      const std::uint8_t volume = channels_[channel - 1].volume;
      const std::uint8_t mask = kCarrierMask[preset[28] & 0x07];

      for (std::uint8_t op = 0; op < 4; ++op)
        {
          const std::uint16_t op_base =
            static_cast<std::uint16_t> (base + kOperatorBase[op]);
          const std::uint8_t tl =
            (mask & (1U << op)) != 0
            ? saturate_tl (static_cast<std::uint16_t> (preset[4 + op]) + volume)
            : preset[4 + op];

          sink.write (op_base + 0x00, preset[op]);
          sink.write (op_base + 0x10, tl);
          sink.write (op_base + 0x20, preset[8 + op]);
          sink.write (op_base + 0x30, preset[12 + op]);
          sink.write (op_base + 0x40, preset[16 + op]);
          sink.write (op_base + 0x50, preset[20 + op]);
          sink.write (op_base + 0x60,
                      static_cast<std::uint8_t> (preset[24 + op] & 0x0F));
        }

      sink.write (base + 0xB0, preset[28]);
      sink.write (base + 0xB4, preset[29]);
    }

    void
    Vm::apply_volume (RegisterSink &sink, std::uint8_t channel,
                      std::uint8_t attenuation) noexcept
    {
      if (file_ == nullptr)
        return;

      const ChannelState &state = channels_[channel - 1];
      if (state.preset >= file_->header.preset_count)
        return;

      const std::uint8_t *preset =
        file_->presets + static_cast<std::size_t> (state.preset) * kPresetSize;
      const std::uint8_t mask = kCarrierMask[preset[28] & 0x07];
      const std::uint16_t base =
        static_cast<std::uint16_t> (channel_bank (channel) +
                                    channel_slot (channel));

      for (std::uint8_t op = 0; op < 4; ++op)
        {
          if ((mask & (1U << op)) == 0)
            continue;

          sink.write (base + kOperatorBase[op] + 0x10,
                      saturate_tl (static_cast<std::uint16_t> (preset[4 + op]) +
                                   attenuation));
        }
    }

    void
    Vm::note_on (RegisterSink &sink, std::uint8_t opcode) noexcept
    {
      const NoteInfo *info = note_info (opcode);
      if (active_channel_ == 0 || info == nullptr)
        return;

      const std::uint16_t base =
        static_cast<std::uint16_t> (channel_bank (active_channel_) +
                                    channel_slot (active_channel_));

      const std::uint8_t bit =
        static_cast<std::uint8_t> (1U << (active_channel_ - 1));

      /* A note-on on an already keyed channel must release first, otherwise
       * the YM2612 envelope keeps its old state and the new note is silent. */
      if ((keyed_on_ & bit) != 0)
        sink.write (0x28, key_selector (active_channel_));

      /* Latch the upper F-Number/block byte first, then the lower byte. */
      sink.write (base + 0xA4,
                  static_cast<std::uint8_t> ((info->block << 3) |
                                             (info->fnum >> 8)));
      sink.write (base + 0xA0, static_cast<std::uint8_t> (info->fnum & 0xFF));
      sink.write (0x28,
                  static_cast<std::uint8_t> (0xF0 |
                                             key_selector (active_channel_)));
      keyed_on_ |= bit;
    }

    void
    Vm::note_off (RegisterSink &sink) noexcept
    {
      if (active_channel_ == 0)
        return;

      const std::uint8_t bit =
        static_cast<std::uint8_t> (1U << (active_channel_ - 1));
      if ((keyed_on_ & bit) == 0)
        return;

      sink.write (0x28, key_selector (active_channel_));
      keyed_on_ &= static_cast<std::uint8_t> (~bit);
    }

    StepResult
    Vm::step (RegisterSink &sink) noexcept
    {
      wait_ticks_ = 0;
      if (finished_ || code_ == nullptr)
        return StepResult::finished;

      while (pc_ < code_size_)
        {
          const std::uint8_t op = code_[pc_];

          if (op >= kOpChannelFirst && op <= kOpChannelLast)
            {
              active_channel_ =
                static_cast<std::uint8_t> (op - kOpChannelFirst + 1);
              ++pc_;
              continue;
            }

          if (op == kOpPreset)
            {
              if (pc_ + 2 > code_size_)
                break;

              const std::uint8_t id = code_[pc_ + 1];
              if (active_channel_ != 0)
                {
                  channels_[active_channel_ - 1].preset = id;
                  apply_preset (sink, active_channel_, id);
                }
              pc_ += 2;
              continue;
            }

          if (op == kOpVolume)
            {
              if (pc_ + 2 > code_size_)
                break;

              const std::uint8_t attenuation = code_[pc_ + 1];
              if (active_channel_ != 0)
                {
                  channels_[active_channel_ - 1].volume = attenuation;
                  apply_volume (sink, active_channel_, attenuation);
                }
              pc_ += 2;
              continue;
            }

          if (op == kOpRawWrite)
            {
              if (pc_ + 4 > code_size_)
                break;

              const std::uint16_t reg =
                static_cast<std::uint16_t> (code_[pc_ + 1]) |
                static_cast<std::uint16_t> (code_[pc_ + 2]) << 8;
              sink.write (reg, code_[pc_ + 3]);
              pc_ += 4;
              continue;
            }

          if (op == kOpRest)
            {
              note_off (sink);
              ++pc_;
              continue;
            }

          if (is_note (op))
            {
              note_on (sink, op);
              ++pc_;
              continue;
            }

          if (op >= kOpWaitFirst && op <= kOpWaitLast)
            {
              loop_guard_ = false;
              wait_ticks_ = static_cast<std::uint32_t> (op - kOpWaitFirst + 1);
              ++pc_;
              return StepResult::wait;
            }

          if (op == kOpEnd)
            {
              key_off_all (sink);
              if (loop_enabled_)
                {
                  if (loop_guard_)
                    {
                      finished_ = true;
                      return StepResult::finished;
                    }
                  loop_guard_ = true;
                  pc_ = loop_pc_;
                  continue;
                }

              finished_ = true;
              return StepResult::finished;
            }

          /* Reserved opcodes cannot reach here after validation. */
          ++pc_;
        }

      finished_ = true;
      return StepResult::finished;
    }

    Player::Player (const FileView &file, std::uint32_t sample_rate) noexcept
      : file_ (&file),
        loop_enabled_ ((file.header.flags & kFlagLoop) != 0)
    {
      if (sample_rate <= 1)
        sample_rate = 1;

      /* samples per tick = sample_rate * 60 / (bpm * ticks_per_beat) */
      tick_numerator_ = static_cast<std::uint64_t> (sample_rate) * 60ULL;
      tick_denominator_ =
        static_cast<std::uint64_t> (file.header.bpm) *
        static_cast<std::uint64_t> (file.header.ticks_per_beat);

      if (tick_denominator_ == 0)
        {
          tick_numerator_ = 1;
          tick_denominator_ = 1;
        }
    }

    void
    Player::start (RegisterSink &sink) noexcept
    {
      if (file_ == nullptr)
        return;

      vm_.reset (*file_, loop_enabled_);
      tick_sample_ = 0;
      tick_remainder_ = 0;
      next_event_sample_ = 0;
      samples_rendered_ = 0;
      started_ = true;
      execute_block (sink);
    }

    void
    Player::reset (RegisterSink &sink) noexcept
    {
      if (file_ == nullptr)
        return;

      /* The caller is expected to have reset the register sink (Engine::reset
       * resets the chip first); the VM forgets its channel state on start, so
       * there is nothing to silence here. */
      start (sink);
    }

    void
    Player::set_loop (bool enabled) noexcept
    {
      loop_enabled_ = enabled && file_ != nullptr &&
                      file_->header.loop_offset != 0;
      vm_.set_loop (loop_enabled_);
    }

    void
    Player::advance_ticks (std::uint32_t ticks) noexcept
    {
      const std::uint64_t add =
        static_cast<std::uint64_t> (ticks) * tick_numerator_;
      const std::uint64_t total = tick_remainder_ + add;

      tick_sample_ += total / tick_denominator_;
      tick_remainder_ = total % tick_denominator_;
    }

    void
    Player::execute_block (RegisterSink &sink) noexcept
    {
      if (vm_.finished ())
        return;

      if (vm_.step (sink) == StepResult::wait)
        {
          advance_ticks (vm_.wait_ticks ());
          next_event_sample_ = tick_sample_;
        }
    }

    void
    Player::render (std::int16_t *interleaved_stereo, std::uint32_t frames,
                    RegisterSink &sink, AudioSource &audio) noexcept
    {
      if (interleaved_stereo == nullptr || frames == 0)
        return;

      if (!started_)
        start (sink);

      std::uint32_t offset = 0;
      while (offset < frames)
        {
          if (vm_.finished ())
            {
              /* Keep the chip running so the release tail is not cut. */
              const std::uint32_t remaining = frames - offset;
              audio.generate (interleaved_stereo + offset * 2, remaining);
              samples_rendered_ += remaining;
              return;
            }

          if (next_event_sample_ <= samples_rendered_)
            {
              execute_block (sink);
              continue;
            }

          std::uint64_t chunk =
            next_event_sample_ - samples_rendered_;
          if (chunk > frames - offset)
            chunk = frames - offset;

          audio.generate (interleaved_stereo + offset * 2,
                          static_cast<std::uint32_t> (chunk));
          offset += static_cast<std::uint32_t> (chunk);
          samples_rendered_ += chunk;
        }
    }
  }
}
