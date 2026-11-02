#include <cstdio>
#include <cstring>

#include "bym/version.hpp"

int
main (int argc, char **argv)
{
  if (argc > 1 && std::strcmp (argv[1], "--version") == 0)
    {
      std::printf ("bymdump %s\n", bym::version ());
      return 0;
    }

  std::printf ("bymdump %s\n", bym::version ());
  std::printf ("Usage: bymdump FILE.bym\n");
  std::printf ("Disassembler .bym -> .ymas (planned for F7).\n");
  return 0;
}
