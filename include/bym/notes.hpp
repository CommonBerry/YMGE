#ifndef BYM_NOTES_HPP
#define BYM_NOTES_HPP

#include <array>
#include <cstdint>

namespace bym
{
  inline constexpr std::uint8_t kNoteFirst = 0x10;
  inline constexpr std::uint8_t kNoteLast = 0x7F;
  inline constexpr std::uint8_t kNoteCount = kNoteLast - kNoteFirst + 1;

  /* YM2612 (block, fnum) pair for one note opcode. */
  struct NoteInfo
  {
    std::uint8_t block;
    std::uint16_t fnum;
  };

  /* Canonical C0..D#9 table generated from docs/NOTES.md. Stored by note ID
   * (opcode - kNoteFirst) so the hot path never computes a frequency. */
  inline constexpr std::array<NoteInfo, kNoteCount> kNoteTable = { {
    { 0, 643 },    /* 0x10 C0  */
    { 0, 682 },    /* 0x11 C#0 */
    { 0, 722 },    /* 0x12 D0  */
    { 0, 765 },    /* 0x13 D#0 */
    { 0, 811 },    /* 0x14 E0  */
    { 0, 859 },    /* 0x15 F0  */
    { 0, 910 },    /* 0x16 F#0 */
    { 0, 964 },    /* 0x17 G0  */
    { 0, 1021 },   /* 0x18 G#0 */
    { 0, 1082 },   /* 0x19 A0  */
    { 0, 1147 },   /* 0x1A A#0 */
    { 0, 1215 },   /* 0x1B B0  */
    { 0, 1287 },   /* 0x1C C1  */
    { 0, 1364 },   /* 0x1D C#1 */
    { 0, 1445 },   /* 0x1E D1  */
    { 0, 1531 },   /* 0x1F D#1 */
    { 0, 1622 },   /* 0x20 E1  */
    { 0, 1718 },   /* 0x21 F1  */
    { 0, 1820 },   /* 0x22 F#1 */
    { 0, 1929 },   /* 0x23 G1  */
    { 0, 2043 },   /* 0x24 G#1 */
    { 1, 1082 },   /* 0x25 A1  */
    { 1, 1147 },   /* 0x26 A#1 */
    { 1, 1215 },   /* 0x27 B1  */
    { 1, 1287 },   /* 0x28 C2  */
    { 1, 1364 },   /* 0x29 C#2 */
    { 1, 1445 },   /* 0x2A D2  */
    { 1, 1531 },   /* 0x2B D#2 */
    { 1, 1622 },   /* 0x2C E2  */
    { 1, 1718 },   /* 0x2D F2  */
    { 1, 1820 },   /* 0x2E F#2 */
    { 1, 1929 },   /* 0x2F G2  */
    { 1, 2043 },   /* 0x30 G#2 */
    { 2, 1082 },   /* 0x31 A2  */
    { 2, 1147 },   /* 0x32 A#2 */
    { 2, 1215 },   /* 0x33 B2  */
    { 2, 1287 },   /* 0x34 C3  */
    { 2, 1364 },   /* 0x35 C#3 */
    { 2, 1445 },   /* 0x36 D3  */
    { 2, 1531 },   /* 0x37 D#3 */
    { 2, 1622 },   /* 0x38 E3  */
    { 2, 1718 },   /* 0x39 F3  */
    { 2, 1820 },   /* 0x3A F#3 */
    { 2, 1929 },   /* 0x3B G3  */
    { 2, 2043 },   /* 0x3C G#3 */
    { 3, 1082 },   /* 0x3D A3  */
    { 3, 1147 },   /* 0x3E A#3 */
    { 3, 1215 },   /* 0x3F B3  */
    { 3, 1287 },   /* 0x40 C4  */
    { 3, 1364 },   /* 0x41 C#4 */
    { 3, 1445 },   /* 0x42 D4  */
    { 3, 1531 },   /* 0x43 D#4 */
    { 3, 1622 },   /* 0x44 E4  */
    { 3, 1718 },   /* 0x45 F4  */
    { 3, 1820 },   /* 0x46 F#4 */
    { 3, 1929 },   /* 0x47 G4  */
    { 3, 2043 },   /* 0x48 G#4 */
    { 4, 1082 },   /* 0x49 A4  */
    { 4, 1147 },   /* 0x4A A#4 */
    { 4, 1215 },   /* 0x4B B4  */
    { 4, 1287 },   /* 0x4C C5  */
    { 4, 1364 },   /* 0x4D C#5 */
    { 4, 1445 },   /* 0x4E D5  */
    { 4, 1531 },   /* 0x4F D#5 */
    { 4, 1622 },   /* 0x50 E5  */
    { 4, 1718 },   /* 0x51 F5  */
    { 4, 1820 },   /* 0x52 F#5 */
    { 4, 1929 },   /* 0x53 G5  */
    { 4, 2043 },   /* 0x54 G#5 */
    { 5, 1082 },   /* 0x55 A5  */
    { 5, 1147 },   /* 0x56 A#5 */
    { 5, 1215 },   /* 0x57 B5  */
    { 5, 1287 },   /* 0x58 C6  */
    { 5, 1364 },   /* 0x59 C#6 */
    { 5, 1445 },   /* 0x5A D6  */
    { 5, 1531 },   /* 0x5B D#6 */
    { 5, 1622 },   /* 0x5C E6  */
    { 5, 1718 },   /* 0x5D F6  */
    { 5, 1820 },   /* 0x5E F#6 */
    { 5, 1929 },   /* 0x5F G6  */
    { 5, 2043 },   /* 0x60 G#6 */
    { 6, 1082 },   /* 0x61 A6  */
    { 6, 1147 },   /* 0x62 A#6 */
    { 6, 1215 },   /* 0x63 B6  */
    { 6, 1287 },   /* 0x64 C7  */
    { 6, 1364 },   /* 0x65 C#7 */
    { 6, 1445 },   /* 0x66 D7  */
    { 6, 1531 },   /* 0x67 D#7 */
    { 6, 1622 },   /* 0x68 E7  */
    { 6, 1718 },   /* 0x69 F7  */
    { 6, 1820 },   /* 0x6A F#7 */
    { 6, 1929 },   /* 0x6B G7  */
    { 6, 2043 },   /* 0x6C G#7 */
    { 7, 1082 },   /* 0x6D A7  */
    { 7, 1147 },   /* 0x6E A#7 */
    { 7, 1215 },   /* 0x6F B7  */
    { 7, 1287 },   /* 0x70 C8  */
    { 7, 1364 },   /* 0x71 C#8 */
    { 7, 1445 },   /* 0x72 D8  */
    { 7, 1531 },   /* 0x73 D#8 */
    { 7, 1622 },   /* 0x74 E8  */
    { 7, 1718 },   /* 0x75 F8  */
    { 7, 1820 },   /* 0x76 F#8 */
    { 7, 1929 },   /* 0x77 G8  */
    { 7, 2043 },   /* 0x78 G#8 */
    { 7, 2047 },   /* 0x79 A8  */
    { 7, 2047 },   /* 0x7A A#8 */
    { 7, 2047 },   /* 0x7B B8  */
    { 7, 2047 },   /* 0x7C C9  */
    { 7, 2047 },   /* 0x7D C#9 */
    { 7, 2047 },   /* 0x7E D9  */
    { 7, 2047 }    /* 0x7F D#9 */
  } };

  constexpr bool
  is_note (std::uint8_t opcode) noexcept
  {
    return opcode >= kNoteFirst && opcode <= kNoteLast;
  }

  /* Returns nullptr when `opcode` is not a note. */
  constexpr const NoteInfo *
  note_info (std::uint8_t opcode) noexcept
  {
    if (!is_note (opcode))
      return nullptr;

    return &kNoteTable[opcode - kNoteFirst];
  }

  static_assert (kNoteCount == 112);
  static_assert (kNoteTable[0x49 - kNoteFirst].block == 4);
  static_assert (kNoteTable[0x49 - kNoteFirst].fnum == 1082);
}

#endif /* BYM_NOTES_HPP */
