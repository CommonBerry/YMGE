#include <cstdint>
#include <cstdio>
#include <cstdlib>
#include <fstream>
#include <iterator>
#include <string>
#include <vector>

#include "bym/engine.hpp"
#include "bym/format.hpp"

namespace
{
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

  std::uint64_t rng_state = 0x9e3779b97f4a7c15ULL;

  std::uint64_t
  next_random ()
  {
    std::uint64_t x = rng_state;
    x ^= x << 13;
    x ^= x >> 7;
    x ^= x << 17;
    rng_state = x;
    return x;
  }

  /* Any file the loader accepts must be executable without crashing the VM. */
  void
  exercise (const std::vector<std::uint8_t> &bytes)
  {
    bym::FileView view;
    const bym::LoadResult result =
      bym::load (bytes.data (), bytes.size (), view);
    if (!result.ok)
      return;

    auto engine = bym::Engine::create (bytes.data (), bytes.size (), 48000);
    if (engine == nullptr)
      {
        std::fprintf (stderr, "FAIL: validated file rejected by create\n");
        std::abort ();
      }

    std::int16_t buffer[2 * 64] = {};
    engine->render (buffer, 32);
    engine->reset ();
    engine->render (buffer, 32);
  }
}

int
main ()
{
  const std::string root = YMGE_SOURCE_DIR;
  const std::vector<std::uint8_t> hello = read_file (
    root + "/compiler/internal/ymas/testdata/hello.bym");
  const std::vector<std::uint8_t> raw = read_file (
    root + "/compiler/internal/ymas/testdata/raw.bym");

  if (hello.empty () || raw.empty ())
    {
      std::fprintf (stderr, "FAIL: missing fixtures\n");
      return 1;
    }

  /* Random buffers. */
  for (int iteration = 0; iteration < 3000; ++iteration)
    {
      const std::size_t size =
        static_cast<std::size_t> (next_random () % 384);
      std::vector<std::uint8_t> bytes (size);
      for (std::uint8_t &byte : bytes)
        byte = static_cast<std::uint8_t> (next_random ());

      exercise (bytes);
    }

  /* Truncations and extensions of valid files. */
  for (const std::vector<std::uint8_t> *source : { &hello, &raw })
    {
      for (std::size_t size = 0; size < source->size (); ++size)
        {
          bym::FileView view;
          const bym::LoadResult result =
            bym::load (source->data (), size, view);
          if (result.ok)
            {
              std::fprintf (stderr, "FAIL: truncated file accepted at %zu\n",
                            size);
              return 1;
            }
        }

      std::vector<std::uint8_t> extended = *source;
      extended.push_back (0x00);
      bym::FileView view;
      if (bym::load (extended.data (), extended.size (), view).ok)
        {
          std::fprintf (stderr, "FAIL: extended file accepted\n");
          return 1;
        }
    }

  /* Random mutations of valid files that still validate must execute. */
  for (int iteration = 0; iteration < 4000; ++iteration)
    {
      std::vector<std::uint8_t> bytes =
        (iteration & 1) == 0 ? hello : raw;

      const unsigned mutations =
        static_cast<unsigned> (1 + next_random () % 6);
      for (unsigned i = 0; i < mutations; ++i)
        {
          const std::size_t index =
            static_cast<std::size_t> (next_random () % bytes.size ());
          bytes[index] = static_cast<std::uint8_t> (next_random ());
        }

      exercise (bytes);
    }

  std::printf ("bym fuzz: loader survived random and mutated inputs\n");
  return 0;
}
