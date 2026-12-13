// Deterministic capability fixtures. No screen, filesystem or GPU needed.
#include "Sources/segment_writer.h"
#include <cassert>
#include <vector>

int main() {
  using namespace daygo;
  using Codec = SegmentCodec;
  WriterPreference selection;
  std::vector<int> attempts;
  // Both failure to open and rejection of the first frame must leave the
  // default writer for the same format ahead of any lower format.
  auto software_hevc = [&](Codec codec, bool hardware) {
    attempts.push_back(static_cast<int>(codec) * 2 + !hardware);
    return codec == Codec::kHevc && !hardware;
  };
  assert(selection.open(software_hevc));
  assert((attempts == std::vector<int>{0, 1}));
  attempts.clear();
  assert(selection.open(software_hevc));
  assert((attempts == std::vector<int>{1}));

  selection = {};
  assert(selection.open([](Codec codec, bool hardware) {
    return codec == Codec::kH264 && hardware;
  }));
  assert(selection.codec == Codec::kH264 && selection.hardware);
  assert(!selection.reject(1)); // Never replace a writer with committed frames.
  assert(selection.codec == Codec::kH264 && selection.hardware);
  assert(selection.reject(0));
  assert(selection.codec == Codec::kH264 && !selection.hardware);

  selection = {};
  assert(selection.reject(0));
  assert(selection.codec == Codec::kHevc && !selection.hardware);
  attempts.clear();
  assert(!selection.open([&](Codec codec, bool hardware) {
    attempts.push_back(static_cast<int>(codec) * 2 + !hardware);
    return false;
  }));
  assert((attempts == std::vector<int>{1, 2, 3}));
  assert(selection.codec == Codec::kJpeg);
  assert(!selection.open([](Codec, bool) { assert(false); return true; }));
}
