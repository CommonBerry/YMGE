#include "bym/version.hpp"

#ifndef YMGE_VERSION
#define YMGE_VERSION "0.1.0"
#endif

namespace bym
{
  const char *
  version () noexcept
  {
    return YMGE_VERSION;
  }
}
