#include <algorithm>
#include <cstdint>
#include <cstdio>
#include <cstdlib>
#include <cstring>
#include <filesystem>
#include <fstream>
#include <iterator>
#include <sstream>
#include <string>
#include <vector>

#include "bym/engine.hpp"

/* End-to-end PCM goldens (TODO T8.1).
 *
 * The Go test TestGoldenChain compiles every example song through .ymas and
 * asserts that the resulting .bym is byte-identical to the copy in
 * tests/golden. This test closes the chain: it renders each golden .bym with
 * the real runtime and compares the FNV-1a hash of the PCM with the manifest.
 *
 * Regenerate everything with scripts/update-goldens.sh. */

namespace
{
  int failures = 0;

#define CHECK(condition)                                                      \
  do                                                                          \
    {                                                                         \
      if (!(condition))                                                       \
        {                                                                     \
          std::fprintf (stderr, "FAIL %s:%d: %s\n", __FILE__, __LINE__,       \
                        #condition);                                          \
          ++failures;                                                         \
        }                                                                     \
    }                                                                         \
  while (0)

  constexpr std::uint32_t kDefaultRate = 48000;
  constexpr std::uint32_t kDefaultFrames = 3 * kDefaultRate;

  struct Entry
  {
    std::string name;
    std::uint32_t rate = kDefaultRate;
    std::uint32_t frames = kDefaultFrames;
    std::uint64_t hash = 0;
  };

  std::vector<std::uint8_t>
  read_file (const std::filesystem::path &path)
  {
    std::ifstream input (path, std::ios::binary);
    if (!input)
      return {};

    return std::vector<std::uint8_t> (
      std::istreambuf_iterator<char> (input),
      std::istreambuf_iterator<char> ());
  }

  /* FNV-1a over the samples as explicit little-endian 16-bit pairs, so the
   * value does not depend on host endianness. */
  std::uint64_t
  pcm_hash (const std::int16_t *samples, std::size_t count)
  {
    std::uint64_t hash = 1469598103934665603ULL;

    for (std::size_t i = 0; i < count; ++i)
      {
        const std::uint16_t value =
          static_cast<std::uint16_t> (samples[i]);
        hash ^= static_cast<std::uint8_t> (value & 0xFF);
        hash *= 1099511628211ULL;
        hash ^= static_cast<std::uint8_t> ((value >> 8) & 0xFF);
        hash *= 1099511628211ULL;
      }

    return hash;
  }

  bool
  render_hash (const std::vector<std::uint8_t> &bytes, std::uint32_t rate,
               std::uint32_t frames, std::uint64_t &hash)
  {
    auto engine = bym::Engine::create (bytes.data (), bytes.size (), rate);
    if (engine == nullptr)
      return false;

    std::vector<std::int16_t> buffer (2ULL * frames, 0);
    engine->render (buffer.data (), frames);
    hash = pcm_hash (buffer.data (), buffer.size ());
    return true;
  }

  std::vector<Entry>
  read_manifest (const std::filesystem::path &path)
  {
    std::vector<Entry> entries;
    std::ifstream input (path);
    if (!input)
      return entries;

    std::string line;
    while (std::getline (input, line))
      {
        if (line.empty () || line[0] == '#')
          continue;

        Entry entry;
        std::istringstream stream (line);
        std::string hash_text;
        if (!(stream >> entry.name >> entry.rate >> entry.frames >>
              hash_text))
          {
            std::fprintf (stderr, "bad manifest line: %s\n", line.c_str ());
            ++failures;
            continue;
          }

        char *end = nullptr;
        entry.hash = std::strtoull (hash_text.c_str (), &end, 0);
        if (end == hash_text.c_str () || *end != '\0')
          {
            std::fprintf (stderr, "bad hash in manifest: %s\n",
                          hash_text.c_str ());
            ++failures;
            continue;
          }

        entries.push_back (entry);
      }

    return entries;
  }

  std::vector<std::filesystem::path>
  list_goldens (const std::filesystem::path &dir)
  {
    std::vector<std::filesystem::path> paths;

    for (const auto &item : std::filesystem::directory_iterator (dir))
      {
        if (item.is_regular_file () && item.path ().extension () == ".bym")
          paths.push_back (item.path ());
      }

    std::sort (paths.begin (), paths.end ());
    return paths;
  }

  int
  update (const std::filesystem::path &dir)
  {
    const std::vector<std::filesystem::path> paths = list_goldens (dir);
    if (paths.empty ())
      {
        std::fprintf (stderr, "no .bym goldens in %s\n", dir.c_str ());
        return 1;
      }

    std::ofstream out (dir / "pcm.txt", std::ios::trunc);
    if (!out)
      {
        std::fprintf (stderr, "cannot write %s\n", (dir / "pcm.txt").c_str ());
        return 1;
      }

    out << "# .bym PCM goldens: name rate frames fnv1a64\n";
    out << "# regenerate with scripts/update-goldens.sh\n";

    for (const auto &path : paths)
      {
        const std::vector<std::uint8_t> bytes = read_file (path);
        std::uint64_t hash = 0;
        if (!render_hash (bytes, kDefaultRate, kDefaultFrames, hash))
          {
            std::fprintf (stderr, "cannot render %s\n", path.c_str ());
            return 1;
          }

        const std::string name = path.stem ().string ();
        out << name << ' ' << kDefaultRate << ' ' << kDefaultFrames << " 0x"
            << std::hex << std::uppercase << hash << std::dec << '\n';
        std::printf ("  %s 0x%016llX\n", name.c_str (),
                     static_cast<unsigned long long> (hash));
      }

    std::printf ("wrote %s\n", (dir / "pcm.txt").c_str ());
    return out.good () ? 0 : 1;
  }

  int
  verify (const std::filesystem::path &dir)
  {
    const std::vector<Entry> entries = read_manifest (dir / "pcm.txt");
    const std::vector<std::filesystem::path> paths = list_goldens (dir);

    CHECK (!entries.empty ());
    CHECK (!paths.empty ());
    if (entries.empty () || paths.empty ())
      return failures;

    for (const Entry &entry : entries)
      {
        const std::filesystem::path path = dir / (entry.name + ".bym");
        const std::vector<std::uint8_t> bytes = read_file (path);
        if (bytes.empty ())
          {
            std::fprintf (stderr, "FAIL: missing golden %s\n", path.c_str ());
            ++failures;
            continue;
          }

        std::uint64_t hash = 0;
        if (!render_hash (bytes, entry.rate, entry.frames, hash))
          {
            std::fprintf (stderr, "FAIL: cannot render %s\n", path.c_str ());
            ++failures;
            continue;
          }

        if (hash != entry.hash)
          {
            std::fprintf (stderr,
                          "FAIL: %s PCM changed: got 0x%016llX, "
                          "want 0x%016llX\n",
                          entry.name.c_str (),
                          static_cast<unsigned long long> (hash),
                          static_cast<unsigned long long> (entry.hash));
            ++failures;
          }
      }

    /* Every golden must have a manifest entry, otherwise it is not covered. */
    for (const auto &path : paths)
      {
        const std::string name = path.stem ().string ();
        const bool found = std::any_of (
          entries.begin (), entries.end (),
          [&name] (const Entry &entry) { return entry.name == name; });
        if (!found)
          {
            std::fprintf (stderr, "FAIL: %s has no PCM golden\n", name.c_str ());
            ++failures;
          }
      }

    return failures;
  }
}

int
main (int argc, char **argv)
{
  bool update_mode = false;
  std::filesystem::path dir = std::filesystem::path (YMGE_SOURCE_DIR) /
                              "tests" / "golden";

  for (int i = 1; i < argc; ++i)
    {
      const std::string arg = argv[i];
      if (arg == "--update")
        update_mode = true;
      else
        dir = arg;
    }

  const int result = update_mode ? update (dir) : verify (dir);
  if (result != 0)
    return 1;

  if (!update_mode)
    std::printf ("bym golden: PCM matches the %s manifest\n", dir.c_str ());
  return 0;
}
