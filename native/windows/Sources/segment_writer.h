#pragma once

#include <cstdint>

namespace daygo {

enum class SegmentCodec { kHevc = 0, kH264 = 1, kJpeg = 2 };

// The hardware flag permits (but does not force) Media Foundation to pick a
// hardware transform. Retry the same format with the original writer settings
// before giving up on it. The selected preference survives segment rollover.
struct WriterPreference {
  SegmentCodec codec = SegmentCodec::kHevc;
  bool hardware = true;

  bool reject(uint32_t committed) {
    if (committed || codec == SegmentCodec::kJpeg) return false;
    if (hardware) {
      hardware = false;
    } else {
      codec = codec == SegmentCodec::kHevc ? SegmentCodec::kH264 : SegmentCodec::kJpeg;
      hardware = codec != SegmentCodec::kJpeg;
    }
    return true;
  }

  template <class TryOpen>
  bool open(TryOpen try_open) {
    while (codec != SegmentCodec::kJpeg) {
      if (try_open(codec, hardware)) return true;
      reject(0);
    }
    return false;
  }
};

}  // namespace daygo
