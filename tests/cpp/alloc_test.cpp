#include <atomic>
#include <cstddef>
#include <cstdint>
#include <cstdio>
#include <cstdlib>
#include <fstream>
#include <iterator>
#include <new>
#include <string>
#include <vector>

#include "bym/engine.hpp"

namespace
{
  std::atomic<std::size_t> allocations { 0 };
  bool tracking = false;
}

/* Global allocation hooks: the only way to prove the hot path is allocation
 * free without an external allocator. Tracking is enabled only around the
 * calls under test. */
void *
operator new (std::size_t size)
{
  if (tracking)
    allocations.fetch_add (1, std::memory_order_relaxed);

  void *pointer = std::malloc (size == 0 ? 1 : size);
  if (pointer == nullptr)
    throw std::bad_alloc ();

  return pointer;
}

void *
operator new[] (std::size_t size)
{
  if (tracking)
    allocations.fetch_add (1, std::memory_order_relaxed);

  void *pointer = std::malloc (size == 0 ? 1 : size);
  if (pointer == nullptr)
    throw std::bad_alloc ();

  return pointer;
}

void
operator delete (void *pointer) noexcept
{
  std::free (pointer);
}

void
operator delete[] (void *pointer) noexcept
{
  std::free (pointer);
}

void
operator delete (void *pointer, std::size_t) noexcept
{
  std::free (pointer);
}

void
operator delete[] (void *pointer, std::size_t) noexcept
{
  std::free (pointer);
}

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

  int
  run (const std::vector<std::uint8_t> &bytes)
  {
    auto engine = bym::Engine::create (bytes.data (), bytes.size (), 48000);
    if (engine == nullptr)
      {
        std::fprintf (stderr, "FAIL: create returned null\n");
        return 1;
      }

    std::vector<std::int16_t> buffer (2 * 4096, 0);

    tracking = true;
    allocations.store (0, std::memory_order_relaxed);

    for (int block = 0; block < 32; ++block)
      engine->render (buffer.data (), 4096);

    const std::size_t count =
      allocations.load (std::memory_order_relaxed);
    tracking = false;

    if (count != 0)
      {
        std::fprintf (stderr, "FAIL: render allocated %zu time(s)\n", count);
        return 1;
      }

    /* reset/set_loop/finished are also part of the realtime contract. */
    tracking = true;
    allocations.store (0, std::memory_order_relaxed);
    engine->set_loop (false);
    engine->reset ();
    (void) engine->finished ();
    const std::size_t control_count =
      allocations.load (std::memory_order_relaxed);
    tracking = false;

    if (control_count != 0)
      {
        std::fprintf (stderr, "FAIL: control calls allocated %zu time(s)\n",
                      control_count);
        return 1;
      }

    return 0;
  }

  /* Long-running loop: a game may play one file for hours, so the hot path
   * must stay allocation-free well past the initial minutes. */
  int
  run_long (const std::vector<std::uint8_t> &bytes)
  {
    auto engine = bym::Engine::create (bytes.data (), bytes.size (), 48000);
    if (engine == nullptr)
      {
        std::fprintf (stderr, "FAIL: create returned null\n");
        return 1;
      }

    engine->set_loop (true);
    std::vector<std::int16_t> buffer (2 * 4096, 0);

    tracking = true;
    allocations.store (0, std::memory_order_relaxed);

    constexpr int kSeconds = 20;
    const int blocks = kSeconds * 48000 / 4096;
    for (int block = 0; block < blocks; ++block)
      engine->render (buffer.data (), 4096);

    const std::size_t count =
      allocations.load (std::memory_order_relaxed);
    tracking = false;

    if (count != 0)
      {
        std::fprintf (stderr,
                      "FAIL: %d s of loop allocated %zu time(s)\n",
                      kSeconds, count);
        return 1;
      }

    if (engine->finished ())
      {
        std::fprintf (stderr, "FAIL: looping file finished early\n");
        return 1;
      }

    return 0;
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

  int failures = 0;
  failures += run (hello);
  failures += run (raw);
  failures += run_long (raw);

  if (failures != 0)
    return 1;

  std::printf ("bym alloc: render is allocation free\n");
  return 0;
}
